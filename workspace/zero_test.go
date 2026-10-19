package workspace

import (
	"reflect"
	"testing"

	"charm.land/bubbles/v2/textinput"
)

// TestModelZeroValue: a zero Model is the Model Wrap makes of the zero M,
// for a model with the methods Wrap looks for, too
// (docs/decisions/0019-MADR-go-library-api-practices.md D3).
func TestModelZeroValue(t *testing.T) {
	var zero Model[textinput.Model]
	if wrapped := *Wrap(textinput.Model{}); !reflect.DeepEqual(wrapped, zero) {
		t.Errorf("Wrap of the zero textinput.Model is not the zero Model:\n%+v", wrapped)
	}
}
