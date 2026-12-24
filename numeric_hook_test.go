package mapstructure_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/go-viper/mapstructure/v2"
)

func TestWeaklyTypedHookNumericWidths(t *testing.T) {
	t.Parallel()
	for _, input := range []any{
		int(12), int8(12), int16(12), int32(12), int64(12),
		uint(12), uint8(12), uint16(12), uint32(12), uint64(12),
		float32(12), float64(12),
	} {
		t.Run(fmt.Sprintf("%T", input), func(t *testing.T) {
			var result string
			decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
				Result: &result, DecodeHook: mapstructure.WeaklyTypedHook,
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := decoder.Decode(input); err != nil {
				t.Fatal(err)
			}
			if result != "12" {
				t.Fatalf("decoded %q, want 12", result)
			}
		})
	}
}

func TestWeakFloatStringPrecision(t *testing.T) {
	t.Parallel()
	type ratio float32
	for _, tc := range []struct {
		input any
		want  string
	}{
		{float32(0.1), "0.1"},
		{ratio(-1.2), "-1.2"},
		{float64(1.0000000001), "1.0000000001"},
	} {
		t.Run(fmt.Sprintf("%T", tc.input), func(t *testing.T) {
			var result string
			if err := mapstructure.WeakDecode(tc.input, &result); err != nil {
				t.Fatal(err)
			}
			if result != tc.want {
				t.Errorf("WeakDecode returned %q, want %q", result, tc.want)
			}

			var hooked string
			decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
				Result: &hooked, DecodeHook: mapstructure.WeaklyTypedHook,
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := decoder.Decode(tc.input); err != nil {
				t.Fatal(err)
			}
			if hooked != tc.want {
				t.Errorf("WeaklyTypedHook returned %q, want %q", hooked, tc.want)
			}
		})
	}
}

func TestWeaklyTypedHookJSONNumber(t *testing.T) {
	var input map[string]any
	if err := json.Unmarshal([]byte(`{"Port":8080}`), &input); err != nil {
		t.Fatal(err)
	}
	var result struct{ Port string }
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result: &result, DecodeHook: mapstructure.WeaklyTypedHook,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(input); err != nil {
		t.Fatal(err)
	}
	if result.Port != "8080" {
		t.Fatalf("decoded port %q, want 8080", result.Port)
	}
}
