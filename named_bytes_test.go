package mapstructure_test

import (
	"encoding/json"
	"reflect"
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

func TestWeakDecodeUnmarshaledRawMessages(t *testing.T) {
	t.Parallel()

	t.Run("object", func(t *testing.T) {
		var input map[string]json.RawMessage
		if err := json.Unmarshal([]byte(`{"text": "你好", "list": [1, true], "empty": null}`), &input); err != nil {
			t.Fatal(err)
		}

		var result map[string]string
		if err := mapstructure.WeakDecode(input, &result); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"text": `"你好"`, "list": "[1, true]", "empty": "null"}
		if !reflect.DeepEqual(result, want) {
			t.Fatalf("decoded %#v, want %#v", result, want)
		}
	})

	t.Run("array", func(t *testing.T) {
		var input []json.RawMessage
		if err := json.Unmarshal([]byte(`["你好", [1, true], null]`), &input); err != nil {
			t.Fatal(err)
		}

		var result []string
		if err := mapstructure.WeakDecode(input, &result); err != nil {
			t.Fatal(err)
		}
		want := []string{`"你好"`, "[1, true]", "null"}
		if !reflect.DeepEqual(result, want) {
			t.Fatalf("decoded %#v, want %#v", result, want)
		}
	})
}

func TestWeaklyTypedHookNamedBytesToString(t *testing.T) {
	t.Parallel()

	var input struct {
		Raw json.RawMessage
	}
	if err := json.Unmarshal([]byte(`{"Raw": [1, true]}`), &input); err != nil {
		t.Fatal(err)
	}

	type octet byte
	for _, tt := range []struct {
		name  string
		value any
		want  string
	}{
		{"raw message", input.Raw, "[1, true]"},
		{"named elements", []octet{'a', 'b'}, "ab"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var result string
			decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
				Result:     &result,
				DecodeHook: mapstructure.WeaklyTypedHook,
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := decoder.Decode(tt.value); err != nil {
				t.Fatal(err)
			}
			if result != tt.want {
				t.Fatalf("decoded %q, want %q", result, tt.want)
			}
		})
	}
}
