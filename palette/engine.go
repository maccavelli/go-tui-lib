package palette

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/when"
)

// The streaming bounds (docs/decisions/0008-MADR-command-palette.md §4).
const (
	// maxBatch is the most hits one message carries to the event loop.
	maxBatch = 64
	// frame is the longest a batch waits for more hits once it has one.
	frame = 16 * time.Millisecond
	// queue is the capacity of a search's channel.
	queue = 256
	// prefixList is the query that lists the prefixes.
	prefixList = "?"
)

// source is a registered provider and what is known of it at Register.
type source struct {
	p        Provider
	name     string // sanitised
	always   bool   // an empty When
	when     when.Expr
	bad      error // When does not parse
	prefix   string
	debounce time.Duration
}

// opening is one opening of the palette: the context its providers start
// and search under, which closing cancels, and what was decided at open.
// It keeps that context, which the context package advises against,
// because an opening spans many Update calls and Update takes no
// context: the palette creates it, and keeps its cancel beside it
// (docs/decisions/0019-MADR-go-library-api-practices.md D10).
type opening struct {
	ctx    context.Context
	cancel context.CancelFunc
	wc     when.Context
	avail  []int        // the available sources, in registration order
	broken []int        // sources whose When does not parse
	starts []startState // by source
}

// startState is a Starter's one Start in an opening.
type startState struct {
	once sync.Once
	err  error
}

// search is one keystroke's query, its context, which the next keystroke
// cancels, and the channel its providers send on. Its messages carry a
// pointer to it, so a picker takes only its own current search's: the
// workspace gives every open overlay every message it does not know
// (docs/decisions/0008-MADR-command-palette.md A6). It keeps its context
// for the reason opening keeps its own.
type search struct {
	ctx      context.Context
	cancel   context.CancelFunc
	ch       chan event
	in       Input
	empty    bool // the query is empty: Discoverers list
	prefixes bool // the query is "?", and the hits are the prefixes
	pending  int  // providers not yet done; read and written on the loop
}

// event is a hit, or a provider's end, sent from a provider's goroutine.
type event struct {
	src  int
	hit  Hit
	n    int // the hit's place in its provider's output
	done bool
	err  error
}

// hitsMsg carries one batch of a search's events to the event loop.
type hitsMsg struct {
	s      *search
	events []event
}

// startMsg starts a debounced provider's search, once its wait is over.
type startMsg struct {
	s   *search
	src int
}

// kept is a hit the engine keeps, with what orders it.
type kept struct {
	Hit
	src int
	n   int
}

// engine runs the providers and keeps the best hits. Every method runs on
// the event loop; only the providers and the commands it returns run off
// it.
type engine struct {
	cfg     config
	log     *slog.Logger // nil without WithLogger, or with a nil one
	sources []source
	open    *opening
	cur     *search
	hits    []kept
	ids     map[string]int // a hit's ID to its index in hits
	failed  []int          // failed sources, in the order they failed
}

func newEngine(opts ...Option) *engine {
	cfg := newConfig(opts)
	return &engine{cfg: cfg, log: cfg.logger, ids: map[string]int{}}
}

// register adds a provider. A When that does not parse leaves the provider
// unavailable, and failed in every opening.
func (e *engine) register(p Provider, a Availability) {
	s := source{p: p, name: sanitize.Line(p.Name()), always: a.When == ""}
	if !s.always {
		s.when, s.bad = when.Parse(a.When)
	}
	if pr, ok := p.(Prefixed); ok {
		s.prefix = pr.Prefix()
	}
	if d, ok := p.(Debouncer); ok {
		s.debounce = d.Debounce()
	}
	e.sources = append(e.sources, s)
}

// begin opens the palette in wc: it decides which providers are available.
// An open palette is closed first. Each available Opener is opened here,
// on the loop; one that panics is failed for the opening, and not
// searched.
func (e *engine) begin(wc when.Context) {
	e.end()
	if wc == nil {
		wc = when.Map{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	o := &opening{ctx: ctx, cancel: cancel, wc: wc, starts: make([]startState, len(e.sources))}
	for i, s := range e.sources {
		switch {
		case s.bad != nil:
			o.broken = append(o.broken, i)
			e.report(i, fmt.Errorf("palette: availability %w", s.bad))
		case s.always || s.when.Eval(wc):
			if err := open(s, wc); err != nil {
				o.broken = append(o.broken, i)
				e.report(i, err)
				continue
			}
			o.avail = append(o.avail, i)
		}
	}
	e.open = o
}

// open calls s's Open, if it is an Opener, and turns a panic into an error.
func open(s source, wc when.Context) error {
	op, ok := s.p.(Opener)
	if !ok {
		return nil
	}
	return guard(s.name, func() error {
		op.Open(wc)
		return nil
	})
}

// end closes the palette: every search of the opening is cancelled, and
// each available Stopper stopped.
func (e *engine) end() {
	o := e.open
	if o == nil {
		return
	}
	o.cancel()
	for _, i := range o.avail {
		if st, ok := e.sources[i].p.(Stopper); ok {
			st.Stop()
		}
	}
	e.open, e.cur = nil, nil
	e.reset()
}

// reset drops the kept hits and the failures.
func (e *engine) reset() {
	e.hits = e.hits[:0]
	clear(e.ids)
	e.failed = e.failed[:0]
}

// query starts a new search for text, cancelling the previous one, and
// returns the commands that bring its hits to Update.
func (e *engine) query(text string) tea.Cmd {
	if e.open == nil {
		e.begin(nil)
	}
	if e.cur != nil {
		e.cur.cancel()
	}
	e.reset()
	e.failed = append(e.failed, e.open.broken...)
	scope, rest, prefixed := e.scope(text)
	ctx, cancel := context.WithCancel(e.open.ctx)
	s := &search{
		ctx: ctx, cancel: cancel, ch: make(chan event, queue),
		in:    Input{Text: rest, Matcher: fuzzy.NewMatcher(rest), WhenContext: e.open.wc},
		empty: rest == "",
	}
	e.cur = s
	if !prefixed && text == prefixList && e.listPrefixes() {
		s.prefixes = true
		return nil
	}
	var cmds []tea.Cmd
	for _, i := range scope {
		if _, ok := e.sources[i].p.(Discoverer); s.empty && !ok {
			continue
		}
		s.pending++
		if d := e.sources[i].debounce; d > 0 {
			cmds = append(cmds, s.wait(i, d))
			continue
		}
		e.run(s, i)
	}
	if s.pending > 0 {
		cmds = append(cmds, s.drain(s.pending))
	}
	return tea.Batch(cmds...)
}

// scope is the sources a query searches, and the query they search for.
// A query that starts with an available provider's prefix, the longest
// that matches, searches only the providers with that prefix.
func (e *engine) scope(text string) (scope []int, rest string, prefixed bool) {
	best := ""
	for _, i := range e.open.avail {
		if p := e.sources[i].prefix; p != "" && len(p) > len(best) && strings.HasPrefix(text, p) {
			best = p
		}
	}
	if best == "" {
		return e.open.avail, text, false
	}
	for _, i := range e.open.avail {
		if e.sources[i].prefix == best {
			scope = append(scope, i)
		}
	}
	return scope, strings.TrimLeft(text[len(best):], " "), true
}

// listPrefixes keeps one hit for each available provider's prefix, the
// prefix with the provider's name as the help, in registration order. It
// reports whether there was one; without, "?" is searched as any query.
func (e *engine) listPrefixes() bool {
	for _, i := range e.open.avail {
		if p := e.sources[i].prefix; p != "" {
			e.hits = append(e.hits, kept{ID: "palette.prefix " + p, Text: p, Group: e.sources[i].name, Help: e.sources[i].name, src: i})
		}
	}
	for i, h := range e.hits {
		e.ids[h.ID] = i
	}
	return len(e.hits) > 0
}

// run starts source i's search for s in a goroutine of its own. It ends
// with one done event, unless s is cancelled first.
func (e *engine) run(s *search, i int) {
	src, st, octx := e.sources[i], &e.open.starts[i], e.open.ctx
	go func() {
		err := guard(src.name, func() error {
			if sp, ok := src.p.(Starter); ok {
				st.once.Do(func() { st.err = sp.Start(octx) })
				if st.err != nil {
					return st.err
				}
			}
			n := 0
			yield := func(h Hit) bool {
				if s.ctx.Err() != nil {
					return false
				}
				select {
				case s.ch <- event{src: i, hit: h, n: n}:
					n++
					return true
				case <-s.ctx.Done():
					return false
				}
			}
			if s.empty {
				if d, ok := src.p.(Discoverer); ok {
					return d.Discover(s.ctx, yield)
				}
				return nil
			}
			return src.p.Search(s.ctx, s.in, yield)
		})
		if s.ctx.Err() != nil {
			return
		}
		select {
		case s.ch <- event{src: i, done: true, err: err}:
		case <-s.ctx.Done():
		}
	}()
}

// guard runs f, and turns a panic into an error naming the provider.
func guard(name string, f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("palette: provider %q panicked: %v", name, r)
		}
	}()
	return f()
}

// wait is the command that starts source i's search for s once d has
// passed, unless s is cancelled first.
func (s *search) wait(i int, d time.Duration) tea.Cmd {
	return func() tea.Msg {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-t.C:
			return startMsg{s: s, src: i}
		case <-s.ctx.Done():
			return nil
		}
	}
}

// drain is the command that waits for s's next event, then takes what
// else arrives within one frame, up to maxBatch hits, or until the pending
// providers are all done. A cancelled search sends nothing.
func (s *search) drain(pending int) tea.Cmd {
	return func() tea.Msg {
		m := hitsMsg{s: s}
		hits, done := 0, 0
		take := func(ev event) {
			m.events = append(m.events, ev)
			if ev.done {
				done++
			} else {
				hits++
			}
		}
		select {
		case ev := <-s.ch:
			take(ev)
		case <-s.ctx.Done():
			return nil
		}
		t := time.NewTimer(frame)
		defer t.Stop()
		for hits < maxBatch && done < pending {
			select {
			case ev := <-s.ch:
				take(ev)
			case <-t.C:
				return m
			case <-s.ctx.Done():
				return nil
			}
		}
		return m
	}
}

// update takes the palette's messages, and reports whether msg was one. A
// message of any search but the current one, an earlier keystroke's or
// another picker's, is dropped.
func (e *engine) update(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case hitsMsg:
		if e.cur == nil || m.s != e.cur {
			return nil, true
		}
		e.merge(m.events)
		if e.cur.pending > 0 {
			return e.cur.drain(e.cur.pending), true
		}
		return nil, true
	case startMsg:
		if e.cur == nil || m.s != e.cur {
			return nil, true
		}
		e.run(e.cur, m.src)
		return nil, true
	}
	return nil, false
}

// merge adds a batch to the kept hits: a done event ends its provider, an
// error fails it, and a hit is cleaned, de-duplicated by ID, and kept if it
// is among the best cfg.limit.
func (e *engine) merge(events []event) {
	for _, ev := range events {
		if ev.done {
			e.cur.pending--
			if ev.err != nil {
				e.failed = append(e.failed, ev.src)
				e.report(ev.src, ev.err)
			}
			continue
		}
		k := kept{Hit: e.clean(ev.hit, ev.src), src: ev.src, n: ev.n}
		if j, ok := e.ids[k.ID]; ok {
			if better(k.Score, e.hits[j].Score) {
				e.hits[j] = k
			}
			continue
		}
		e.ids[k.ID] = len(e.hits)
		e.hits = append(e.hits, k)
	}
	slices.SortFunc(e.hits, e.order)
	if len(e.hits) > e.cfg.limit {
		for _, k := range e.hits[e.cfg.limit:] {
			delete(e.ids, k.ID)
		}
		e.hits = slices.Delete(e.hits, e.cfg.limit, len(e.hits))
	}
	for j, k := range e.hits {
		e.ids[k.ID] = j
	}
}

// clean sanitises a hit's text fields, and fills its ID and Group.
func (e *engine) clean(h Hit, src int) Hit {
	name := e.sources[src].name
	h.Text = sanitize.Line(h.Text)
	h.Group = sanitize.Line(h.Group)
	h.Help = sanitize.Line(h.Help)
	h.Hint = sanitize.Line(h.Hint)
	h.Disabled = sanitize.Line(h.Disabled)
	if h.Group == "" {
		h.Group = name
	}
	if h.ID == "" {
		h.ID = name + "\x00" + h.Text
	}
	return h
}

// better reports whether a is a better score than b.
func better(a, b fuzzy.Score) bool {
	if a.Grade != b.Grade {
		return a.Grade < b.Grade
	}
	return a.Value > b.Value
}

// order is the kept hits' order, which is total. For an empty query it is
// the providers' order, then each one's; otherwise the grade, the value,
// the shorter text, then the providers' order and each one's.
func (e *engine) order(a, b kept) int {
	if e.cur != nil && !e.cur.empty {
		if c := cmp.Compare(a.Score.Grade, b.Score.Grade); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Score.Value, a.Score.Value); c != 0 {
			return c
		}
		if c := cmp.Compare(len(a.Text), len(b.Text)); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(a.src, b.src); c != 0 {
		return c
	}
	return cmp.Compare(a.n, b.n)
}

// report sends source i's failure to the logger, if there is one.
func (e *engine) report(i int, err error) {
	if e.log == nil {
		return
	}
	e.log.LogAttrs(context.Background(), slog.LevelError, "palette: a provider failed",
		slog.String("provider", e.sources[i].name), slog.Any("error", err))
}

// results are the kept hits in the grouping's order.
func (e *engine) results() []Hit {
	ks := slices.Clone(e.hits)
	if e.cfg.grouping == ByProvider {
		slices.SortStableFunc(ks, func(a, b kept) int { return cmp.Compare(a.src, b.src) })
	}
	out := make([]Hit, len(ks))
	for i, k := range ks {
		out[i] = k.Hit
	}
	return out
}

// failures are the names of the providers that failed in this search, in
// the order they failed.
func (e *engine) failures() []string {
	out := make([]string, len(e.failed))
	for i, s := range e.failed {
		out[i] = e.sources[s].name
	}
	return out
}

// running reports whether a provider of this search is not yet done.
func (e *engine) running() bool { return e.cur != nil && e.cur.pending > 0 }

// listingPrefixes reports whether the kept hits are the prefixes "?"
// lists, whose Text is the prefix.
func (e *engine) listingPrefixes() bool { return e.cur != nil && e.cur.prefixes }

// matcher is the current search's compiled query, or nil.
func (e *engine) matcher() *fuzzy.Matcher {
	if e.cur == nil {
		return nil
	}
	return e.cur.in.Matcher
}
