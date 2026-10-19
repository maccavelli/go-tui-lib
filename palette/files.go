package palette

import (
	"context"
	"io/fs"
	"math"
	"strconv"
	"sync/atomic"

	"github.com/maccavelli/go-tui-lib/fuzzy"
)

// Walker lists file paths, as FSWalker does over an fs.FS.
type Walker interface {
	// Walk yields each path until ctx is done or yield returns false.
	Walk(ctx context.Context, yield func(path string) bool) error
}

// WalkerFunc is a function used as a Walker.
type WalkerFunc func(ctx context.Context, yield func(path string) bool) error

// Walk calls f.
func (f WalkerFunc) Walk(ctx context.Context, yield func(path string) bool) error {
	return f(ctx, yield)
}

// PathFilter decides which paths a walk leaves out, such as ignored or
// generated files. A directory it skips is not entered.
type PathFilter interface {
	Skip(path string, d fs.DirEntry) bool
}

// PathFilterFunc is a function used as a PathFilter.
type PathFilterFunc func(path string, d fs.DirEntry) bool

// Skip calls f.
func (f PathFilterFunc) Skip(path string, d fs.DirEntry) bool { return f(path, d) }

// FSWalker walks fsys from its root, yielding the path of each regular file
// and leaving out what skip skips; a nil skip skips nothing. The program
// gives the fs.FS, such as os.DirFS(root), so the library opens nothing
// itself.
func FSWalker(fsys fs.FS, skip PathFilter) Walker {
	return WalkerFunc(func(ctx context.Context, yield func(string) bool) error {
		stop := false
		err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if path != "." && skip != nil && skip.Skip(path, d) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			if !yield(path) {
				stop = true
				return fs.SkipAll
			}
			return nil
		})
		if stop {
			return nil
		}
		return err
	})
}

// The file provider's defaults.
const (
	// DefaultIndexAbove is how many files a walk finds before the file
	// provider narrows each query with a fuzzy.Index instead of scoring
	// every path.
	DefaultIndexAbove = 5000
	// DefaultMaxFiles is how many files a walk keeps; the rest are not
	// searched.
	DefaultMaxFiles = 200_000
)

// FileOption configures Files.
type FileOption interface{ applyFiles(*filesConfig) }

// fileOptionFunc is a function used as a FileOption.
type fileOptionFunc func(*filesConfig)

func (f fileOptionFunc) applyFiles(c *filesConfig) { f(c) }

type filesConfig struct {
	indexAbove, maxFiles int
}

// WithIndexAbove sets how many files a walk finds before queries go
// through a fuzzy.Index. n below 0 is DefaultIndexAbove.
func WithIndexAbove(n int) FileOption {
	return fileOptionFunc(func(c *filesConfig) { c.indexAbove = n })
}

// WithMaxFiles sets how many files a walk keeps. n below 1 is
// DefaultMaxFiles.
func WithMaxFiles(n int) FileOption {
	return fileOptionFunc(func(c *filesConfig) { c.maxFiles = n })
}

// Files is a provider of the paths walk lists. It walks once in each
// opening of the palette, in Start, and keeps at most WithMaxFiles paths;
// above WithIndexAbove it builds a fuzzy.Index and scores only the
// candidates the index gives, and below it every path. Paths rank by
// fuzzy's grades, which favour a match of the last path element. When the
// walk stopped at the limit, every query ends with a disabled row saying
// so.
func Files(walk Walker, opts ...FileOption) Provider {
	c := filesConfig{indexAbove: DefaultIndexAbove, maxFiles: DefaultMaxFiles}
	for _, o := range opts {
		if o != nil {
			o.applyFiles(&c)
		}
	}
	if c.indexAbove < 0 {
		c.indexAbove = DefaultIndexAbove
	}
	if c.maxFiles < 1 {
		c.maxFiles = DefaultMaxFiles
	}
	return &filesProvider{walk: walk, cfg: c}
}

type filesProvider struct {
	walk Walker
	cfg  filesConfig
	set  atomic.Pointer[fileSet] // the last opening's walk
}

// fileSet is one walk's result.
type fileSet struct {
	paths   []string
	index   *fuzzy.Index // nil at or below indexAbove
	limited bool         // the walk stopped at maxFiles
}

// Name is "Files".
func (*filesProvider) Name() string { return "Files" }

// Start walks, off the loop, and indexes the paths when there are many.
func (f *filesProvider) Start(ctx context.Context) error {
	s := &fileSet{}
	err := f.walk.Walk(ctx, func(path string) bool {
		if len(s.paths) == f.cfg.maxFiles {
			s.limited = true
			return false
		}
		s.paths = append(s.paths, path)
		return true
	})
	if err != nil {
		return err
	}
	if len(s.paths) > f.cfg.indexAbove {
		s.index = fuzzy.NewIndex(s.paths)
	}
	f.set.Store(s)
	return nil
}

// Search ranks the paths, through the index when there is one.
func (f *filesProvider) Search(ctx context.Context, in Input, yield func(Hit) bool) error {
	s := f.set.Load()
	if s == nil {
		return nil
	}
	n, stopped := 0, false
	// visit scores path i, and reports whether to go on.
	visit := func(i int) bool {
		n++
		if n%256 == 0 && ctx.Err() != nil {
			return false
		}
		p := s.paths[i]
		if sc, ok := in.Matcher.Score(p); ok && !yield(Hit{ID: "file:" + p, Text: p, Score: sc}) {
			stopped = true
			return false
		}
		return true
	}
	if s.index != nil {
		for i := range s.index.Candidates(in.Matcher) {
			if !visit(i) {
				break
			}
		}
	} else {
		for i := range s.paths {
			if !visit(i) {
				break
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if stopped {
		return nil
	}
	if s.limited {
		yield(Hit{
			ID:       "files.limit",
			Text:     "Only the first " + strconv.Itoa(len(s.paths)) + " files are searched",
			Disabled: "the file limit was reached",
			Score:    fuzzy.Score{Grade: fuzzy.Subsequence, Value: math.MinInt},
		})
	}
	return nil
}
