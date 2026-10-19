package palette

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"iter"
	"slices"
	"strconv"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/internal/sanitize"
)

// stage is the argument stage: the hit being run, the parameters left to
// prompt for, in order, and the values collected
// (docs/decisions/0008-MADR-command-palette.md §6, A3 item 5).
type stage struct {
	hit    Hit
	params []command.Param
	i      int
	values map[string]any
}

// param is the parameter being prompted for.
func (s *stage) param() command.Param { return s.params[s.i] }

// prompted reports whether the stage prompts for p: a string, integer,
// number or boolean, or any with an enum.
func prompted(p command.Param) bool {
	switch {
	case len(p.Enum) > 0:
		return true
	case p.Type == "string", p.Type == "integer", p.Type == "number", p.Type == "boolean":
		return true
	}
	return false
}

// argsFor is the parameters to prompt for, Hidden ones left out, and
// whether the stage can collect them all: a parameter it does not prompt
// for, such as an array or an object, sends the hit to the program
// instead.
func argsFor(h Hit) ([]command.Param, bool) {
	var out []command.Param
	for _, p := range h.Params {
		if p.Hidden {
			continue
		}
		if !prompted(p) {
			return nil, false
		}
		out = append(out, p)
	}
	return out, true
}

// options is the values the parameter is chosen from: its enum's, or
// true and false for a boolean; none for one typed.
func options(p command.Param) []any {
	switch {
	case len(p.Enum) > 0:
		return p.Enum
	case p.Type == "boolean":
		return []any{true, false}
	}
	return nil
}

// optionText is how an option is shown and matched.
func optionText(v any) string {
	if s, ok := v.(string); ok {
		return sanitize.Line(s)
	}
	b, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return fmt.Sprint(v)
	}
	return sanitize.Line(string(b))
}

// beginStage starts the argument stage for h with params: the search
// ends, and the input prompts for the first.
func (p *Picker) beginStage(h Hit, params []command.Param) tea.Cmd {
	p.e.end()
	p.stage = &stage{hit: h, params: params, values: map[string]any{}}
	p.promptParam()
	return nil
}

// promptParam clears the input for the stage's parameter: its placeholder,
// or its name, and masked when it is a secret.
func (p *Picker) promptParam() {
	pr := p.stage.param()
	p.input.SetValue("")
	p.input.Placeholder = sanitize.Line(cmp.Or(pr.Placeholder, pr.Name))
	p.input.EchoMode = textinput.EchoNormal
	if pr.Secret {
		p.input.EchoMode = textinput.EchoPassword
	}
	p.sel, p.top, p.reason = 0, 0, ""
}

// stageOptions is the parameter's options the input matches, ranked, as
// hits, with the value each stands for.
func (p *Picker) stageOptions() ([]Hit, []any) {
	opts := options(p.stage.param())
	if len(opts) == 0 {
		return nil, nil
	}
	m := fuzzy.NewMatcher(p.input.Value())
	ranked := m.Rank(iter.Seq[int](func(yield func(int) bool) {
		for i := range opts {
			if !yield(i) {
				return
			}
		}
	}), func(i int) string { return optionText(opts[i]) }, len(opts))
	if p.input.Value() == "" {
		slices.SortFunc(ranked, func(a, b fuzzy.Ranked[int]) int { return a.Item - b.Item })
	}
	hits, values := make([]Hit, len(ranked)), make([]any, len(ranked))
	for k, r := range ranked {
		t := optionText(opts[r.Item])
		hits[k], values[k] = Hit{ID: t, Text: t, Score: r.Score}, opts[r.Item]
	}
	return hits, values
}

// stageAccept takes the parameter's value: the selected option, or the
// input parsed, its default when empty. A value refused shows why on the
// help line. After the last parameter, the hit runs with the collected
// object.
func (p *Picker) stageAccept() tea.Cmd {
	pr := p.stage.param()
	v, set, reason := p.stageValue(pr)
	if reason != "" {
		p.reason = reason
		return nil
	}
	if set {
		p.stage.values[pr.Name] = v
	}
	p.stage.i++
	if p.stage.i < len(p.stage.params) {
		p.promptParam()
		return nil
	}
	args, err := json.Marshal(p.stage.values, json.Deterministic(true))
	if err != nil {
		p.reason = "the arguments cannot be encoded"
		return nil
	}
	h := p.stage.hit
	return p.finish(h, jsontext.Value(args), true)
}

// stageValue is the value for pr, whether it is set, or why it is refused.
func (p *Picker) stageValue(pr command.Param) (any, bool, string) {
	if opts := options(pr); len(opts) > 0 {
		hits, values := p.stageOptions()
		if p.sel < len(hits) {
			return values[p.sel], true, ""
		}
		if p.input.Value() == "" && pr.HasDefault {
			return pr.Default, true, ""
		}
		if p.input.Value() == "" && !pr.Required {
			return nil, false, ""
		}
		return nil, false, pr.Name + ": choose one of the values listed"
	}
	text := p.input.Value()
	if text == "" {
		switch {
		case pr.HasDefault:
			return pr.Default, true, ""
		case pr.Required:
			return nil, false, pr.Name + " is required"
		}
		return nil, false, ""
	}
	switch pr.Type {
	case "integer":
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, false, pr.Name + " must be a whole number"
		}
		return n, true, bounds(pr, float64(n))
	case "number":
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, false, pr.Name + " must be a number"
		}
		return f, true, bounds(pr, f)
	}
	return text, true, ""
}

// bounds is why x is outside pr's Min and Max, or "".
func bounds(pr command.Param, x float64) string {
	switch {
	case pr.Min != nil && x < *pr.Min:
		return pr.Name + " must be at least " + strconv.FormatFloat(*pr.Min, 'g', -1, 64)
	case pr.Max != nil && x > *pr.Max:
		return pr.Name + " must be at most " + strconv.FormatFloat(*pr.Max, 'g', -1, 64)
	}
	return ""
}
