package palette

import (
	"cmp"
	"context"
	"math"
	"slices"
	"sync/atomic"
	"time"

	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/when"
)

// recentsBoost bounds what a hit's frecency adds to its score's value
// within its grade: fuzzy bounds its own boost the same way (RankContext:
// ±4, one consecutive-match bonus), so a recent hit wins a near-tie and
// never a clearly better match, nor a better grade.
const recentsBoost = 4

// Recents wraps inner so that what was used recently and often comes
// first: for an empty query it lists inner's hits that f has a score for,
// the highest first; for a typed one it adds to each hit's value, by its
// score, at most recentsBoost. It keys hits by ID, so a hit without one is
// neither listed nor boosted. It has inner's name, and passes on its
// capabilities: Open, Start, Stop, its prefix and its debounce.
//
// For an empty query it lists through inner's Discover, or, when inner has
// none, its Search with an empty query in the when context of the opening,
// which Open records.
func Recents(f *Frecency, inner Provider) Provider { return &recentsProvider{f: f, inner: inner} }

type recentsProvider struct {
	f     *Frecency
	inner Provider
	wc    atomic.Pointer[whenBox]
}

// whenBox holds a when.Context, which an interface value an atomic cannot.
type whenBox struct{ wc when.Context }

// Name is inner's.
func (r *recentsProvider) Name() string { return r.inner.Name() }

// Open records wc, and opens inner if it is an Opener.
func (r *recentsProvider) Open(wc when.Context) {
	r.wc.Store(&whenBox{wc: wc})
	if o, ok := r.inner.(Opener); ok {
		o.Open(wc)
	}
}

// Start starts inner if it is a Starter.
func (r *recentsProvider) Start(ctx context.Context) error {
	if s, ok := r.inner.(Starter); ok {
		return s.Start(ctx)
	}
	return nil
}

// Stop stops inner if it is a Stopper.
func (r *recentsProvider) Stop() {
	if s, ok := r.inner.(Stopper); ok {
		s.Stop()
	}
}

// Prefix is inner's, or none.
func (r *recentsProvider) Prefix() string {
	if p, ok := r.inner.(Prefixed); ok {
		return p.Prefix()
	}
	return ""
}

// Debounce is inner's, or none.
func (r *recentsProvider) Debounce() time.Duration {
	if d, ok := r.inner.(Debouncer); ok {
		return d.Debounce()
	}
	return 0
}

// boost is what id's frecency adds to a hit's value.
func (r *recentsProvider) boost(id string) int {
	if id == "" {
		return 0
	}
	return min(recentsBoost, int(math.Round(r.f.Score(id))))
}

// Search is inner's, each hit boosted by its frecency.
func (r *recentsProvider) Search(ctx context.Context, in Input, yield func(Hit) bool) error {
	return r.inner.Search(ctx, in, func(h Hit) bool {
		h.Score.Value += r.boost(h.ID)
		return yield(h)
	})
}

// Discover lists inner's hits with a score, the highest first.
func (r *recentsProvider) Discover(ctx context.Context, yield func(Hit) bool) error {
	type scored struct {
		h Hit
		s float64
	}
	var found []scored
	collect := func(h Hit) bool {
		if s := r.f.Score(h.ID); h.ID != "" && s > 0 {
			found = append(found, scored{h, s})
		}
		return true
	}
	var err error
	if d, ok := r.inner.(Discoverer); ok {
		err = d.Discover(ctx, collect)
	} else {
		var wc when.Context = when.Map{}
		if b := r.wc.Load(); b != nil && b.wc != nil {
			wc = b.wc
		}
		err = r.inner.Search(ctx, Input{Matcher: fuzzy.NewMatcher(""), WhenContext: wc}, collect)
	}
	if err != nil {
		return err
	}
	slices.SortStableFunc(found, func(a, b scored) int { return cmp.Compare(b.s, a.s) })
	for _, f := range found {
		if !yield(f.h) {
			return nil
		}
	}
	return nil
}
