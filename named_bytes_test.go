package mapstructure_test

import (
	"encoding/json"
	"testing"

	"github.com/go-viper/mapstructure/v2"
)

func TestWeakDecodeNamedBytesToString(t *testing.T) {
	t.Parallel()
	type payload []byte
	type octet byte
	for _, tt := range []struct {
		name  string
		value any
	}{
		{"bytes", []byte("abc")},
		{"array", [3]byte{'a', 'b', 'c'}},
		{"named slice", payload("abc")},
		{"JSON raw message", json.RawMessage("abc")},
		{"named elements slice", []octet{'a', 'b', 'c'}},
		{"named elements array", [3]octet{'a', 'b', 'c'}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("WeakDecode panicked: %v", p)
				}
			}()
			var result struct{ Payload string }
			if err := mapstructure.WeakDecode(map[string]any{"Payload": tt.value}, &result); err != nil {
				t.Fatal(err)
			}
			if result.Payload != "abc" {
				t.Fatalf("decoded %q, want abc", result.Payload)
			}
		})
	}
}
