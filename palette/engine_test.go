package palette

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/when"
)

// fake is a Provider whose Search is a function. It records each query it
// is asked.
type fake struct {
	name    string
	search  func(ctx context.Context, in Input, yield func(Hit) bool) error
	mu      sync.Mutex
	queries []string
}

func (f *fake) Name() string { return f.name }

func (f *fake) Search(ctx context.Context, in Input, yield func(Hit) bool) error {
	f.mu.Lock()
	f.queries = append(f.queries, in.Text)
	f.mu.Unlock()
	if f.search == nil {
		return nil
	}
	return f.search(ctx, in, yield)
}

// asked is the queries the fake was asked, in order.
func (f *fake) asked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.queries)
}

// words is a fake that yields each text the query matches, with its score.
func words(name string, texts ...string) *fake {
	return &fake{name: name, search: func(_ context.Context, in Input, yield func(Hit) bool) error {
		for _, t := range texts {
			if s, ok := in.Matcher.Score(t); ok && !yield(Hit{ID: name + ":" + t, Text: t, Score: s}) {
				return nil
			}
		}
		return nil
	}}
}

// blocking is a fake that blocks until its search is cancelled, and counts
// the cancellations.
func blocking(name string, cancelled *atomic.Int32) *fake {
	return &fake{name: name, search: func(ctx context.Context, _ Input, _ func(Hit) bool) error {
		<-ctx.Done()
		cancelled.Add(1)
		return ctx.Err()
	}}
}

type discovering struct {
	*fake
	list []string
}

func (d discovering) Discover(_ context.Context, yield func(Hit) bool) error {
	for _, t := range d.list {
		if !yield(Hit{ID: d.name + ":" + t, Text: t}) {
			return nil
		}
	}
	return nil
}

type prefixed struct {
	*fake
	prefix string
}

func (p prefixed) Prefix() string { return p.prefix }

type debounced struct {
	*fake
	d time.Duration
}

func (d debounced) Debounce() time.Duration { return d.d }

type lifecycle struct {
	*fake
	starts, stops atomic.Int32
	err           error
}

func (l *lifecycle) Start(context.Context) error { l.starts.Add(1); return l.err }
func (l *lifecycle) Stop()                       { l.stops.Add(1) }

// loop runs an engine as Bubble Tea would, inside a synctest bubble: each
// command in a goroutine of its own, each message to update on the test's
// goroutine.
type loop struct {
	t       *testing.T
	e       *engine
	msgs    chan tea.Msg
	batches []int // the hits in each current batch that reached update
}

func newLoop(t *testing.T, opts ...Option) *loop {
	return &loop{t: t, e: newEngine(opts...), msgs: make(chan tea.Msg, 4096)}
}

// do runs cmd in a goroutine of its own, and queues its message.
func (l *loop) do(cmd tea.Cmd) {
	if cmd != nil {
		go func() { l.msgs <- cmd() }()
	}
}

// settle delivers messages until every goroutine is blocked and none is
// queued. The bubble's clock does not move.
func (l *loop) settle() {
	for {
		synctest.Wait()
		select {
		case m := <-l.msgs:
			l.handle(m)
		default:
			return
		}
	}
}

func (l *loop) handle(m tea.Msg) {
	switch m := m.(type) {
	case nil:
	case tea.BatchMsg:
		for _, c := range m {
			l.do(c)
		}
	default:
		if h, ok := m.(hitsMsg); ok && l.e.cur != nil && h.s == l.e.cur {
			l.batches = append(l.batches, hitCount(h))
		}
		cmd, ok := l.e.update(m)
		if !ok {
			l.t.Fatalf("update did not take a %T", m)
		}
		if len(l.e.hits) > l.e.cfg.limit {
			l.t.Errorf("%d hits kept under a limit of %d", len(l.e.hits), l.e.cfg.limit)
		}
		l.do(cmd)
	}
}

// query types text, and settles.
func (l *loop) query(text string) {
	l.do(l.e.query(text))
	l.settle()
}

// after lets d pass on the bubble's clock, a millisecond at a time,
// settling after each.
func (l *loop) after(d time.Duration) {
	for range d / time.Millisecond {
		time.Sleep(time.Millisecond)
		l.settle()
	}
}

// finish lets time pass until every provider is done, for at most a
// minute.
func (l *loop) finish() {
	for range 60_000 {
		if !l.e.running() {
			return
		}
		l.after(time.Millisecond)
	}
	l.t.Fatal("the search did not finish within a minute")
}

func hitCount(m hitsMsg) int {
	n := 0
	for _, ev := range m.events {
		if !ev.done {
			n++
		}
	}
	return n
}

// texts are the results' texts, in order.
func texts(hs []Hit) []string {
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = h.Text
	}
	return out
}

// collect runs cmd and every command its batches hold, synchronously, and
// returns their messages.
func collect(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	m := cmd()
	b, ok := m.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{m}
	}
	var out []tea.Msg
	for _, c := range b {
		out = append(out, collect(c)...)
	}
	return out
}

// TestStaleBatchDropped: a batch of an earlier keystroke's search that
// reaches update after a new keystroke is dropped.
func TestStaleBatchDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		l.e.register(words("w", "alpha", "beta"), Availability{})
		l.e.begin(nil)
		old := collect(l.e.query("a"))
		l.query("b")
		l.finish()
		for _, m := range old {
			l.handle(m)
		}
		l.settle()
		if got := texts(l.e.results()); !slices.Equal(got, []string{"beta"}) {
			t.Errorf("after a stale batch the results are %q; want [beta]", got)
		}
		l.e.end()
	})
}

// TestTwoEngines: two pickers open at once, as a palette and a completion
// pop-up, are each given the other's batches, since the workspace gives
// every open overlay a message it does not know; each drops the other's
// (docs/decisions/0008-MADR-command-palette.md A6). Both count their
// searches from the first, so a generation number alone could not tell
// them apart.
func TestTwoEngines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := newLoop(t), newLoop(t)
		a.e.register(words("a0", "alpha"), Availability{})
		a.e.register(words("a1", "apple"), Availability{})
		b.e.register(words("b0", "beta"), Availability{})
		a.e.begin(nil)
		b.e.begin(nil)
		fromA := collect(a.e.query("a"))
		b.query("b")
		b.finish()
		for _, m := range fromA {
			b.handle(m)
		}
		b.settle()
		if got := texts(b.e.results()); !slices.Equal(got, []string{"beta"}) {
			t.Errorf("after the other picker's batch the results are %q; want [beta]", got)
		}
		a.e.end()
		b.e.end()
	})
}

// TestSlowProviderOldQuery: a slow provider that ignores its context shows
// no hit for a query the user has changed.
func TestSlowProviderOldQuery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		slow := &fake{name: "slow", search: func(_ context.Context, in Input, yield func(Hit) bool) error {
			time.Sleep(50 * time.Millisecond)
			yield(Hit{ID: in.Text, Text: in.Text})
			return nil
		}}
		l.e.register(slow, Availability{})
		l.e.begin(nil)
		l.query("old")
		l.after(10 * time.Millisecond)
		l.query("new")
		l.after(200 * time.Millisecond)
		if got := texts(l.e.results()); !slices.Equal(got, []string{"new"}) {
			t.Errorf("the results are %q; want [new]", got)
		}
		l.e.end()
	})
}

// TestKeystrokeCancels: the next keystroke cancels the previous search's
// context.
func TestKeystrokeCancels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var cancelled atomic.Int32
		l := newLoop(t)
		l.e.register(blocking("b", &cancelled), Availability{})
		l.e.begin(nil)
		l.query("a")
		l.query("ab")
		if n := cancelled.Load(); n != 1 {
			t.Errorf("after a second keystroke %d searches were cancelled; want 1", n)
		}
		l.e.end()
		synctest.Wait()
		if n := cancelled.Load(); n != 2 {
			t.Errorf("after closing %d searches were cancelled; want 2", n)
		}
	})
}

// TestBatchBounds: a batch holds at most 64 hits, and at most one frame's.
func TestBatchBounds(t *testing.T) {
	t.Run("fast", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := newLoop(t)
			many := &fake{name: "many", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
				for i := range 200 {
					if !yield(Hit{ID: string(rune('A' + i)), Text: "x"}) {
						return nil
					}
				}
				return nil
			}}
			l.e.register(many, Availability{})
			l.e.begin(nil)
			l.query("x")
			l.finish()
			total := 0
			for _, n := range l.batches {
				if n > maxBatch {
					t.Errorf("a batch of %d hits; want at most %d", n, maxBatch)
				}
				total += n
			}
			if total != 200 || len(l.e.results()) != 200 {
				t.Errorf("%d hits in batches, %d kept; want 200 each (batches %v)", total, len(l.e.results()), l.batches)
			}
			l.e.end()
		})
	})
	t.Run("slow", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := newLoop(t)
			drip := &fake{name: "drip", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
				for i := range 20 {
					time.Sleep(5 * time.Millisecond)
					if !yield(Hit{ID: string(rune('A' + i)), Text: "x"}) {
						return nil
					}
				}
				return nil
			}}
			l.e.register(drip, Availability{})
			l.e.begin(nil)
			l.query("x")
			l.finish()
			for _, n := range l.batches {
				if n > 4 {
					t.Errorf("a batch of %d hits, one every 5ms; want at most 4 in a %v frame (batches %v)", n, frame, l.batches)
				}
			}
			if len(l.e.results()) != 20 {
				t.Errorf("%d hits kept; want 20", len(l.e.results()))
			}
			l.e.end()
		})
	})
}

// TestFailuresContained: a provider that errors or panics is one failure
// naming it, its error goes to the logger only, and the others finish.
func TestFailuresContained(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log bytes.Buffer
		l := newLoop(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil))))
		l.e.register(words("good", "alpha", "apple"), Availability{})
		l.e.register(&fake{name: "erring", search: func(context.Context, Input, func(Hit) bool) error {
			return errors.New("disk on fire")
		}}, Availability{})
		l.e.register(&fake{name: "panicking", search: func(context.Context, Input, func(Hit) bool) error {
			panic("boom")
		}}, Availability{})
		l.e.begin(nil)
		l.query("a")
		l.finish()
		got := l.e.failures()
		slices.Sort(got)
		if !slices.Equal(got, []string{"erring", "panicking"}) {
			t.Errorf("the failures are %q; want [erring panicking]", got)
		}
		if r := texts(l.e.results()); !slices.Equal(r, []string{"alpha", "apple"}) {
			t.Errorf("the results are %q; want the good provider's [alpha apple]", r)
		}
		for _, h := range l.e.results() {
			if strings.Contains(h.Text+h.Help, "fire") || strings.Contains(h.Text+h.Help, "boom") {
				t.Errorf("a hit carries an error: %+v", h)
			}
		}
		for _, want := range []string{`provider=erring`, "disk on fire", `provider=panicking`, "boom", "level=ERROR"} {
			if !strings.Contains(log.String(), want) {
				t.Errorf("the log lacks %q:\n%s", want, log.String())
			}
		}
		l.e.end()
	})
}

// TestNoLeaks: a cancelled search, and a closed palette, leave no
// goroutine of the bubble blocked, or synctest.Test fails. The
// goroutineleak profile cannot see a goroutine in a bubble, so
// TestNoLeaksProfile takes it outside one
// (docs/decisions/0008-MADR-command-palette.md A5).
func TestNoLeaks(t *testing.T) {
	t.Run("cancelled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var cancelled atomic.Int32
			l := newLoop(t)
			l.e.register(blocking("b", &cancelled), Availability{})
			l.e.begin(nil)
			for _, q := range []string{"a", "ab", "abc"} {
				l.query(q)
			}
			l.e.end()
			l.settle()
		})
	})
	t.Run("closed", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := newLoop(t)
			// endless yields a hit each millisecond until it is stopped, so
			// the bubble's clock can move while it runs.
			endless := &fake{name: "endless", search: func(ctx context.Context, _ Input, yield func(Hit) bool) error {
				for i := 0; ; i++ {
					select {
					case <-time.After(time.Millisecond):
					case <-ctx.Done():
						return ctx.Err()
					}
					if !yield(Hit{ID: string(rune(i)), Text: "x"}) {
						return ctx.Err()
					}
				}
			}}
			l.e.register(endless, Availability{})
			l.e.register(debounced{words("later", "x"), time.Second}, Availability{})
			l.e.begin(nil)
			l.query("x")
			l.after(5 * time.Millisecond)
			l.e.end()
			l.settle()
		})
	})
}

// leaks is what the goroutineleak profile holds of this package: the
// profile's text when a goroutine of the palette is in it, else "".
func leaks(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := pprof.Lookup("goroutineleak").WriteTo(&b, 1); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "go-tui-lib/palette.") {
		return b.String()
	}
	return ""
}

// TestNoLeaksProfile: outside any bubble, on the real clock, a search the
// next keystroke cancels, and a palette that closes, leave no goroutine the
// goroutineleak profile reports (docs/decisions/0008-MADR-command-palette.md
// A5). A goroutine on its way out is not blocked, so the profile is read
// until it holds none, for at most two seconds.
func TestNoLeaksProfile(t *testing.T) {
	var cancelled atomic.Int32
	e := newEngine()
	e.register(blocking("blocking", &cancelled), Availability{})
	e.register(words("words", "abc", "abd"), Availability{})
	e.register(debounced{words("later", "abc"), time.Hour}, Availability{})
	e.begin(nil)
	msgs := make(chan tea.Msg, 1024)
	do := func(cmd tea.Cmd) {
		if cmd != nil {
			go func() { msgs <- cmd() }()
		}
	}
	do(e.query("a"))
	do(e.query("ab"))
	deadline := time.After(100 * time.Millisecond)
deliver:
	for {
		select {
		case m := <-msgs:
			switch m := m.(type) {
			case nil:
			case tea.BatchMsg:
				for _, c := range m {
					do(c)
				}
			default:
				cmd, _ := e.update(m)
				do(cmd)
			}
		case <-deadline:
			break deliver
		}
	}
	if n := cancelled.Load(); n != 1 || !e.running() {
		t.Fatalf("before closing: %d searches cancelled, running %v; want 1, and the second search still running", n, e.running())
	}
	e.end()
	var held string
	for start := time.Now(); time.Since(start) < 2*time.Second; time.Sleep(10 * time.Millisecond) {
		if held = leaks(t); held == "" {
			return
		}
	}
	t.Errorf("the goroutineleak profile holds the palette's goroutines:\n%s", held)
}

// TestAvailability: a provider is searched only where its When holds at
// open; one whose When does not parse is a failure in every opening.
func TestAvailability(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log bytes.Buffer
		l := newLoop(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil))))
		editor, all, bad := words("editor", "x"), words("all", "x"), words("bad", "x")
		l.e.register(editor, Availability{When: "editorFocus"})
		l.e.register(all, Availability{})
		l.e.register(bad, Availability{When: "(("})
		l.e.begin(when.Map{"editorFocus": when.BoolValue(false)})
		l.query("x")
		l.finish()
		if len(editor.asked()) != 0 || len(all.asked()) != 1 {
			t.Errorf("unfocused: editor asked %q, all %q; want none and one", editor.asked(), all.asked())
		}
		if f := l.e.failures(); !slices.Equal(f, []string{"bad"}) {
			t.Errorf("the failures are %q; want [bad]", f)
		}
		l.e.begin(when.Map{"editorFocus": when.BoolValue(true)})
		l.query("x")
		l.finish()
		if len(editor.asked()) != 1 || len(bad.asked()) != 0 {
			t.Errorf("focused: editor asked %q, bad %q; want one and none", editor.asked(), bad.asked())
		}
		if f := l.e.failures(); !slices.Equal(f, []string{"bad"}) {
			t.Errorf("reopened, the failures are %q; want [bad]", f)
		}
		if !strings.Contains(log.String(), "provider=bad") {
			t.Errorf("the log lacks the bad availability:\n%s", log.String())
		}
		l.e.end()
	})
}

// TestPrefixes: a prefix restricts the query to its providers, the longest
// prefix winning, and "?" lists the prefixes.
func TestPrefixes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		cmds := prefixed{words("Commands", "open file"), ">"}
		more := prefixed{words("More", "open more"), ">>"}
		plain := words("plain", "open plain")
		l.e.register(cmds, Availability{})
		l.e.register(more, Availability{})
		l.e.register(plain, Availability{})
		l.e.begin(nil)
		l.query(">  open")
		l.finish()
		if got := texts(l.e.results()); !slices.Equal(got, []string{"open file"}) {
			t.Errorf("> open: %q; want [open file]", got)
		}
		if q := cmds.asked(); !slices.Equal(q, []string{"open"}) || len(plain.asked()) != 0 || len(more.asked()) != 0 {
			t.Errorf("> open asked Commands %q, plain %q, More %q; want [open], none, none", q, plain.asked(), more.asked())
		}
		l.query(">>open")
		l.finish()
		if got := texts(l.e.results()); !slices.Equal(got, []string{"open more"}) {
			t.Errorf(">>open: %q; want [open more]", got)
		}
		l.query("open")
		l.finish()
		if got := texts(l.e.results()); len(got) != 3 {
			t.Errorf("open, with no prefix: %q; want every provider's", got)
		}
		l.query("?")
		got := l.e.results()
		if t2 := texts(got); !slices.Equal(t2, []string{">", ">>"}) || got[0].Help != "Commands" || got[1].Help != "More" {
			t.Errorf("?: %+v; want > Commands and >> More", got)
		}
		l.e.end()

		alone := newLoop(t)
		q := words("q", "a?b", "?")
		alone.e.register(q, Availability{})
		alone.e.begin(nil)
		alone.query("?")
		alone.finish()
		if len(q.asked()) != 1 {
			t.Errorf("with no prefix to list, ? asked %q; want it searched", q.asked())
		}
		alone.e.end()
	})
}

// TestDebounce: a debounced provider searches once typing pauses, and the
// next keystroke cancels the search it delays.
func TestDebounce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		f := words("files", "abc")
		l.e.register(debounced{f, 30 * time.Millisecond}, Availability{})
		l.e.begin(nil)
		l.query("a")
		l.after(20 * time.Millisecond)
		l.query("ab")
		l.after(29 * time.Millisecond)
		if q := f.asked(); len(q) != 0 {
			t.Errorf("29ms after the last keystroke the provider was asked %q; want nothing yet", q)
		}
		l.after(2 * time.Millisecond)
		l.finish()
		l.after(100 * time.Millisecond)
		if q := f.asked(); !slices.Equal(q, []string{"ab"}) {
			t.Errorf("the provider was asked %q; want [ab] once", q)
		}
		if got := texts(l.e.results()); !slices.Equal(got, []string{"abc"}) {
			t.Errorf("the results are %q; want [abc]", got)
		}
		l.e.end()
	})
}

// TestDeduplicate: two hits with one ID keep the better score, whichever
// came first.
func TestDeduplicate(t *testing.T) {
	worse := fuzzy.Score{Grade: fuzzy.Subsequence, Value: 90}
	best := fuzzy.Score{Grade: fuzzy.Prefix, Value: 1}
	for _, order := range [][]Hit{
		{{ID: "x", Text: "worse", Score: worse}, {ID: "x", Text: "better", Score: best}},
		{{ID: "x", Text: "better", Score: best}, {ID: "x", Text: "worse", Score: worse}},
	} {
		synctest.Test(t, func(t *testing.T) {
			l := newLoop(t)
			l.e.register(&fake{name: "twice", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
				for _, h := range order {
					yield(h)
				}
				return nil
			}}, Availability{})
			l.e.begin(nil)
			l.query("q")
			l.finish()
			if got := texts(l.e.results()); !slices.Equal(got, []string{"better"}) {
				t.Errorf("%s then %s: %q; want [better]", order[0].Text, order[1].Text, got)
			}
			l.e.end()
		})
	}
}

// TestTopK: the kept hits never exceed the limit, and are the best.
func TestTopK(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t, WithLimit(10))
		l.e.register(&fake{name: "hundred", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
			for i := range 100 {
				v := i * 37 % 100
				if !yield(Hit{ID: string(rune('0' + v)), Text: "x", Score: fuzzy.Score{Grade: fuzzy.Boundary, Value: v}}) {
					return nil
				}
			}
			return nil
		}}, Availability{})
		l.e.begin(nil)
		l.query("x")
		l.finish()
		var got []int
		for _, h := range l.e.results() {
			got = append(got, h.Score.Value)
		}
		if want := []int{99, 98, 97, 96, 95, 94, 93, 92, 91, 90}; !slices.Equal(got, want) {
			t.Errorf("the kept values are %v; want %v", got, want)
		}
		l.e.end()
	})
}

// TestDiscover: an empty query lists the Discoverers' hits in their order,
// and asks no other provider.
func TestDiscover(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		other := words("other", "zzz")
		l.e.register(discovering{words("recent", "x"), []string{"c", "a", "bb"}}, Availability{})
		l.e.register(other, Availability{})
		l.e.register(discovering{words("more", "x"), []string{"z", "y"}}, Availability{})
		l.e.begin(nil)
		l.query("")
		l.finish()
		if got := texts(l.e.results()); !slices.Equal(got, []string{"c", "a", "bb", "z", "y"}) {
			t.Errorf("the empty query lists %q; want [c a bb z y]", got)
		}
		if len(other.asked()) != 0 {
			t.Errorf("a provider that is no Discoverer was asked %q", other.asked())
		}
		l.e.end()
	})
}

// TestStartStop: a Starter starts once per opening, before its first
// search; a Stopper stops when the palette closes; a failed Start fails the
// provider.
func TestStartStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		p := &lifecycle{fake: words("life", "abc")}
		l.e.register(p, Availability{})
		for range 2 {
			l.e.begin(nil)
			for _, q := range []string{"a", "ab", "abc"} {
				l.query(q)
				l.finish()
			}
			l.e.end()
		}
		if s, e := p.starts.Load(), p.stops.Load(); s != 2 || e != 2 {
			t.Errorf("two openings started %d times and stopped %d; want 2 and 2", s, e)
		}
		failing := newLoop(t)
		f := &lifecycle{fake: words("fails", "abc"), err: errors.New("no index")}
		failing.e.register(f, Availability{})
		failing.e.begin(nil)
		failing.query("a")
		failing.finish()
		if got := failing.e.failures(); !slices.Equal(got, []string{"fails"}) || len(f.asked()) != 0 {
			t.Errorf("a failed Start: failures %q, asked %q; want [fails] and nothing", got, f.asked())
		}
		failing.e.end()
	})
}

// TestClean: a hit's text fields and a provider's name are one line of
// visible text; Group and ID default to the provider's.
func TestClean(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t)
		raw := "a\x1b[31mred\x1b[0m\nline"
		l.e.register(&fake{name: "na\x1b]0;x\x07me", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
			yield(Hit{Text: raw, Help: raw, Hint: raw, Disabled: raw})
			yield(Hit{Text: "same"})
			return nil
		}}, Availability{})
		l.e.register(&fake{name: "other", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
			yield(Hit{Text: "same", Group: "Files"})
			return nil
		}}, Availability{})
		l.e.begin(nil)
		l.query("x")
		l.finish()
		hs := l.e.results()
		if len(hs) != 3 {
			t.Fatalf("%d hits; want 3: two with one text from two providers stay apart", len(hs))
		}
		i := slices.IndexFunc(hs, func(h Hit) bool { return h.Help != "" })
		if i < 0 {
			t.Fatalf("no hit kept its help: %+v", hs)
		}
		h := hs[i]
		for what, s := range map[string]string{"Text": h.Text, "Help": h.Help, "Hint": h.Hint, "Disabled": h.Disabled} {
			if s != "ared line" {
				t.Errorf("%s is %q; want %q", what, s, "ared line")
			}
		}
		if h.Group != "name" {
			t.Errorf("the group is %q; want the clean provider name %q", h.Group, "name")
		}
		if !slices.ContainsFunc(hs, func(h Hit) bool { return h.Text == "same" && h.Group == "Files" }) {
			t.Errorf("a hit's own group was not kept: %+v", hs)
		}
		l.e.end()
	})
}

// TestGrouping: ByProvider orders the hits by provider, each by score.
func TestGrouping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLoop(t, WithGrouping(ByProvider))
		l.e.register(words("first", "xa", "x"), Availability{})
		l.e.register(words("second", "x", "xb"), Availability{})
		l.e.begin(nil)
		l.query("x")
		l.finish()
		var got []string
		for _, h := range l.e.results() {
			got = append(got, h.Group+":"+h.Text)
		}
		if want := []string{"first:x", "first:xa", "second:x", "second:xb"}; !slices.Equal(got, want) {
			t.Errorf("by provider: %q; want %q", got, want)
		}
		l.e.end()
	})
}
