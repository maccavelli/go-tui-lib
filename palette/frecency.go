package palette

import (
	"bytes"
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"sync"
	"time"
)

// The recents' defaults and limits
// (docs/decisions/0008-MADR-command-palette.md §6, A3 item 10).
const (
	// DefaultHalfLife is how long a use takes to count half as much.
	DefaultHalfLife = 7 * 24 * time.Hour
	// DefaultMaxEntries is how many IDs Frecency keeps, the best first.
	DefaultMaxEntries = 500
	// MaxRecentsBytes is the most ReadFrom reads.
	MaxRecentsBytes = 1 << 20
	// MaxRecentsID is the longest ID, in bytes, Frecency records or reads.
	MaxRecentsID = 1024
	// recentsVersion is the version WriteTo writes and ReadFrom reads.
	recentsVersion = 1
)

// ErrRecentsVersion is returned, wrapped with the version, for recents of a
// version this package does not know, as layout.ErrStateVersion is.
var ErrRecentsVersion = errors.New("palette: unknown recents version")

// Frecency is how recently and how often each hit was used: each use adds
// 1 to a score that halves every half-life. A score is kept with the time
// it was last brought up to date, and decayed when it is read, so no timer
// runs. It keeps the best WithMaxEntries IDs, and IDs only: never what a
// hit ran with.
//
// A Frecency is safe for concurrent use: the picker records on the event
// loop while a Recents provider reads it from its own goroutine.
//
// The zero value is an empty Frecency with the default half-life and
// maximum, ready to use.
type Frecency struct {
	mu       sync.Mutex
	halfLife time.Duration
	max      int
	entries  map[string]frecent
}

// frecent is one ID's score as of at.
type frecent struct {
	score float64
	at    time.Time
}

// FrecencyOption configures NewFrecency.
type FrecencyOption interface{ applyFrecency(*Frecency) }

// frecencyOptionFunc is a function used as a FrecencyOption.
type frecencyOptionFunc func(*Frecency)

func (f frecencyOptionFunc) applyFrecency(r *Frecency) { f(r) }

// WithHalfLife sets how long a use takes to count half as much. d of zero
// or less is DefaultHalfLife.
func WithHalfLife(d time.Duration) FrecencyOption {
	return frecencyOptionFunc(func(r *Frecency) { r.halfLife = d })
}

// WithMaxEntries sets how many IDs are kept; the lowest scores go first. n
// below 1 is DefaultMaxEntries.
func WithMaxEntries(n int) FrecencyOption {
	return frecencyOptionFunc(func(r *Frecency) { r.max = n })
}

// NewFrecency is an empty Frecency.
func NewFrecency(opts ...FrecencyOption) *Frecency {
	f := &Frecency{halfLife: DefaultHalfLife, max: DefaultMaxEntries, entries: map[string]frecent{}}
	for _, o := range opts {
		if o != nil {
			o.applyFrecency(f)
		}
	}
	if f.halfLife <= 0 {
		f.halfLife = DefaultHalfLife
	}
	if f.max < 1 {
		f.max = DefaultMaxEntries
	}
	return f
}

// decayed is e's score at now.
func (f *Frecency) decayed(e frecent, now time.Time) float64 {
	dt := now.Sub(e.at)
	if dt <= 0 {
		return e.score
	}
	return e.score * math.Exp2(-float64(dt)/float64(cmp.Or(f.halfLife, DefaultHalfLife)))
}

// Record adds one use of id, now. An empty ID, or one longer than
// MaxRecentsID bytes, is not recorded.
func (f *Frecency) Record(id string) {
	if id == "" || len(id) > MaxRecentsID {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	if f.entries == nil {
		f.entries = map[string]frecent{}
	}
	f.entries[id] = frecent{score: f.decayed(f.entries[id], now) + 1, at: now}
	f.evict(now)
}

// Score is id's score now: 0 for an ID never recorded.
func (f *Frecency) Score(id string) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.entries[id]
	if !ok {
		return 0
	}
	return f.decayed(e, time.Now())
}

// evict drops the lowest scores at now until at most max are left: the
// lowest, then the oldest, then the greatest ID first, so the choice is
// total.
func (f *Frecency) evict(now time.Time) {
	limit := cmp.Or(f.max, DefaultMaxEntries)
	if len(f.entries) <= limit {
		return
	}
	ids := slices.SortedFunc(maps.Keys(f.entries), func(a, b string) int {
		ea, eb := f.entries[a], f.entries[b]
		if c := cmp.Compare(f.decayed(eb, now), f.decayed(ea, now)); c != 0 {
			return c
		}
		if c := eb.at.Compare(ea.at); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	for _, id := range ids[limit:] {
		delete(f.entries, id)
	}
}

// recentsFile is the format WriteTo writes:
// {"version":1,"entries":[{"id":…,"score":…,"at":…}]}.
type recentsFile struct {
	Version int           `json:"version"`
	Entries []recentEntry `json:"entries"`
}

type recentEntry struct {
	ID    string    `json:"id"`
	Score float64   `json:"score"`
	At    time.Time `json:"at"`
}

// WriteTo writes the scores as versioned JSON, by ID, and returns the bytes
// written. Its error is the JSON encoder's, or w's.
func (f *Frecency) WriteTo(w io.Writer) (int64, error) {
	f.mu.Lock()
	file := recentsFile{Version: recentsVersion, Entries: make([]recentEntry, 0, len(f.entries))}
	for _, id := range slices.Sorted(maps.Keys(f.entries)) {
		e := f.entries[id]
		file.Entries = append(file.Entries, recentEntry{ID: id, Score: e.score, At: e.at})
	}
	f.mu.Unlock()
	b, err := json.Marshal(file, json.Deterministic(true))
	if err != nil {
		return 0, err
	}
	n, err := w.Write(b)
	return int64(n), err
}

// ReadFrom replaces the scores with those r holds, as WriteTo wrote them,
// and returns the bytes read. It reads at most MaxRecentsBytes, and refuses
// more, an unknown member, a version other than 1 (wrapping
// ErrRecentsVersion), an empty or duplicate ID, an ID longer than
// MaxRecentsID bytes, and a score that is negative or not finite. On an
// error the scores are left as they were. Of more than WithMaxEntries
// entries, the best are kept.
func (f *Frecency) ReadFrom(r io.Reader) (int64, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxRecentsBytes+1))
	n := int64(len(b))
	if err != nil {
		return n, err
	}
	if len(b) > MaxRecentsBytes {
		return n, fmt.Errorf("palette: recents over %d bytes", MaxRecentsBytes)
	}
	var file recentsFile
	if err := json.UnmarshalRead(bytes.NewReader(b), &file, json.RejectUnknownMembers(true)); err != nil {
		return n, fmt.Errorf("palette: recents: %w", err)
	}
	if file.Version != recentsVersion {
		return n, fmt.Errorf("%w: %d", ErrRecentsVersion, file.Version)
	}
	entries := make(map[string]frecent, len(file.Entries))
	for _, e := range file.Entries {
		switch _, dup := entries[e.ID]; {
		case e.ID == "" || len(e.ID) > MaxRecentsID:
			return n, fmt.Errorf("palette: recents: an ID of %d bytes", len(e.ID))
		case dup:
			return n, fmt.Errorf("palette: recents: %q twice", e.ID)
		case e.Score < 0 || math.IsInf(e.Score, 0) || math.IsNaN(e.Score):
			return n, fmt.Errorf("palette: recents: %q has the score %v", e.ID, e.Score)
		}
		entries[e.ID] = frecent{score: e.Score, at: e.At}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries = entries
	f.evict(time.Now())
	return n, nil
}
