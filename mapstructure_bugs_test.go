package mapstructure

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"
	"time"
)

// GH-1, GH-10, GH-96
func TestDecode_NilValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		in         any
		target     any
		out        any
		metaKeys   []string
		metaUnused []string
	}{
		{
			"all nil",
			&map[string]any{
				"vfoo":   nil,
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{},
		},
		{
			"partial nil",
			&map[string]any{
				"vfoo":   "baz",
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "baz", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{},
		},
		{
			"partial decode",
			&map[string]any{
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "foo", Vother: nil},
			[]string{"Vother"},
			[]string{},
		},
		{
			"unused values",
			&map[string]any{
				"vbar":   "bar",
				"vfoo":   nil,
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{"vbar"},
		},
		{
			"map interface all nil",
			&map[any]any{
				"vfoo":   nil,
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{},
		},
		{
			"map interface partial nil",
			&map[any]any{
				"vfoo":   "baz",
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "baz", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{},
		},
		{
			"map interface partial decode",
			&map[any]any{
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "foo", Vother: nil},
			[]string{"Vother"},
			[]string{},
		},
		{
			"map interface unused values",
			&map[any]any{
				"vbar":   "bar",
				"vfoo":   nil,
				"vother": nil,
			},
			&Map{Vfoo: "foo", Vother: map[string]string{"foo": "bar"}},
			&Map{Vfoo: "", Vother: nil},
			[]string{"Vfoo", "Vother"},
			[]string{"vbar"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			config := &DecoderConfig{
				Metadata:   new(Metadata),
				Result:     tc.target,
				ZeroFields: true,
			}

			decoder, err := NewDecoder(config)
			if err != nil {
				t.Fatalf("should not error: %s", err)
			}

			err = decoder.Decode(tc.in)
			if err != nil {
				t.Fatalf("should not error: %s", err)
			}

			if !reflect.DeepEqual(tc.out, tc.target) {
				t.Fatalf("%q: TestDecode_NilValue() expected: %#v, got: %#v", tc.name, tc.out, tc.target)
			}

			if !reflect.DeepEqual(tc.metaKeys, config.Metadata.Keys) {
				t.Fatalf("%q: Metadata.Keys mismatch expected: %#v, got: %#v", tc.name, tc.metaKeys, config.Metadata.Keys)
			}

			if !reflect.DeepEqual(tc.metaUnused, config.Metadata.Unused) {
				t.Fatalf("%q: Metadata.Unused mismatch expected: %#v, got: %#v", tc.name, tc.metaUnused, config.Metadata.Unused)
			}
		})
	}
}

// #48
func TestNestedTypePointerWithDefaults(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"vfoo": "foo",
		"vbar": map[string]any{
			"vstring": "foo",
			"vint":    42,
			"vbool":   true,
		},
	}

	result := NestedPointer{
		Vbar: &Basic{
			Vuint: 42,
		},
	}
	err := Decode(input, &result)
	if err != nil {
		t.Fatalf("got an err: %s", err.Error())
	}

	if result.Vfoo != "foo" {
		t.Errorf("vfoo value should be 'foo': %#v", result.Vfoo)
	}

	if result.Vbar.Vstring != "foo" {
		t.Errorf("vstring value should be 'foo': %#v", result.Vbar.Vstring)
	}

	if result.Vbar.Vint != 42 {
		t.Errorf("vint value should be 42: %#v", result.Vbar.Vint)
	}

	if result.Vbar.Vbool != true {
		t.Errorf("vbool value should be true: %#v", result.Vbar.Vbool)
	}

	if result.Vbar.Vextra != "" {
		t.Errorf("vextra value should be empty: %#v", result.Vbar.Vextra)
	}

	// this is the error
	if result.Vbar.Vuint != 42 {
		t.Errorf("vuint value should be 42: %#v", result.Vbar.Vuint)
	}
}

type NestedSlice struct {
	Vfoo   string
	Vbars  []Basic
	Vempty []Basic
}

// #48
func TestNestedTypeSliceWithDefaults(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"vfoo": "foo",
		"vbars": []map[string]any{
			{"vstring": "foo", "vint": 42, "vbool": true},
			{"vint": 42, "vbool": true},
		},
		"vempty": []map[string]any{
			{"vstring": "foo", "vint": 42, "vbool": true},
			{"vint": 42, "vbool": true},
		},
	}

	result := NestedSlice{
		Vbars: []Basic{
			{Vuint: 42},
			{Vstring: "foo"},
		},
	}
	err := Decode(input, &result)
	if err != nil {
		t.Fatalf("got an err: %s", err.Error())
	}

	if result.Vfoo != "foo" {
		t.Errorf("vfoo value should be 'foo': %#v", result.Vfoo)
	}

	if result.Vbars[0].Vstring != "foo" {
		t.Errorf("vstring value should be 'foo': %#v", result.Vbars[0].Vstring)
	}
	// this is the error
	if result.Vbars[0].Vuint != 42 {
		t.Errorf("vuint value should be 42: %#v", result.Vbars[0].Vuint)
	}
}

// #48 workaround
func TestNestedTypeWithDefaults(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"vfoo": "foo",
		"vbar": map[string]any{
			"vstring": "foo",
			"vint":    42,
			"vbool":   true,
		},
	}

	result := Nested{
		Vbar: Basic{
			Vuint: 42,
		},
	}
	err := Decode(input, &result)
	if err != nil {
		t.Fatalf("got an err: %s", err.Error())
	}

	if result.Vfoo != "foo" {
		t.Errorf("vfoo value should be 'foo': %#v", result.Vfoo)
	}

	if result.Vbar.Vstring != "foo" {
		t.Errorf("vstring value should be 'foo': %#v", result.Vbar.Vstring)
	}

	if result.Vbar.Vint != 42 {
		t.Errorf("vint value should be 42: %#v", result.Vbar.Vint)
	}

	if result.Vbar.Vbool != true {
		t.Errorf("vbool value should be true: %#v", result.Vbar.Vbool)
	}

	if result.Vbar.Vextra != "" {
		t.Errorf("vextra value should be empty: %#v", result.Vbar.Vextra)
	}

	// this is the error
	if result.Vbar.Vuint != 42 {
		t.Errorf("vuint value should be 42: %#v", result.Vbar.Vuint)
	}
}

// #67 panic() on extending slices (decodeSlice with disabled ZeroValues)
func TestDecodeSliceToEmptySliceWOZeroing(t *testing.T) {
	t.Parallel()

	type TestStruct struct {
		Vfoo []string
	}

	decode := func(m any, rawVal any) error {
		config := &DecoderConfig{
			Metadata:   nil,
			Result:     rawVal,
			ZeroFields: false,
		}

		decoder, err := NewDecoder(config)
		if err != nil {
			return err
		}

		return decoder.Decode(m)
	}

	{
		input := map[string]any{
			"vfoo": []string{"1"},
		}

		result := &TestStruct{}

		err := decode(input, &result)
		if err != nil {
			t.Fatalf("got an err: %s", err.Error())
		}
	}

	{
		input := map[string]any{
			"vfoo": []string{"1"},
		}

		result := &TestStruct{
			Vfoo: []string{},
		}

		err := decode(input, &result)
		if err != nil {
			t.Fatalf("got an err: %s", err.Error())
		}
	}

	{
		input := map[string]any{
			"vfoo": []string{"2", "3"},
		}

		result := &TestStruct{
			Vfoo: []string{"1"},
		}

		err := decode(input, &result)
		if err != nil {
			t.Fatalf("got an err: %s", err.Error())
		}
	}
}

// #70
func TestNextSquashMapstructure(t *testing.T) {
	data := &struct {
		Level1 struct {
			Level2 struct {
				Foo string
			} `mapstructure:",squash"`
		} `mapstructure:",squash"`
	}{}
	err := Decode(map[any]any{"foo": "baz"}, &data)
	if err != nil {
		t.Fatalf("should not error: %s", err)
	}
	if data.Level1.Level2.Foo != "baz" {
		t.Fatal("value should be baz")
	}
}

type ImplementsInterfacePointerReceiver struct {
	Name string
}

func (i *ImplementsInterfacePointerReceiver) DoStuff() {}

type ImplementsInterfaceValueReceiver string

func (i ImplementsInterfaceValueReceiver) DoStuff() {}

// GH-140 Type error when using DecodeHook to decode into interface
func TestDecode_DecodeHookInterface(t *testing.T) {
	t.Parallel()

	type Interface interface {
		DoStuff()
	}
	type DecodeIntoInterface struct {
		Test Interface
	}

	testData := map[string]string{"test": "test"}

	stringToPointerInterfaceDecodeHook := func(from, to reflect.Type, data any) (any, error) {
		if from.Kind() != reflect.String {
			return data, nil
		}

		if to != reflect.TypeOf((*Interface)(nil)).Elem() {
			return data, nil
		}
		// Ensure interface is satisfied
		var impl Interface = &ImplementsInterfacePointerReceiver{data.(string)}
		return impl, nil
	}

	stringToValueInterfaceDecodeHook := func(from, to reflect.Type, data any) (any, error) {
		if from.Kind() != reflect.String {
			return data, nil
		}

		if to != reflect.TypeOf((*Interface)(nil)).Elem() {
			return data, nil
		}
		// Ensure interface is satisfied
		var impl Interface = ImplementsInterfaceValueReceiver(data.(string))
		return impl, nil
	}

	{
		decodeInto := new(DecodeIntoInterface)

		decoder, _ := NewDecoder(&DecoderConfig{
			DecodeHook: stringToPointerInterfaceDecodeHook,
			Result:     decodeInto,
		})

		err := decoder.Decode(testData)
		if err != nil {
			t.Fatalf("Decode returned error: %s", err)
		}

		expected := &ImplementsInterfacePointerReceiver{"test"}
		if !reflect.DeepEqual(decodeInto.Test, expected) {
			t.Fatalf("expected: %#v (%T), got: %#v (%T)", decodeInto.Test, decodeInto.Test, expected, expected)
		}
	}

	{
		decodeInto := new(DecodeIntoInterface)

		decoder, _ := NewDecoder(&DecoderConfig{
			DecodeHook: stringToValueInterfaceDecodeHook,
			Result:     decodeInto,
		})

		err := decoder.Decode(testData)
		if err != nil {
			t.Fatalf("Decode returned error: %s", err)
		}

		expected := ImplementsInterfaceValueReceiver("test")
		if !reflect.DeepEqual(decodeInto.Test, expected) {
			t.Fatalf("expected: %#v (%T), got: %#v (%T)", decodeInto.Test, decodeInto.Test, expected, expected)
		}
	}
}

// #103 Check for data type before trying to access its composants prevent a panic error
// in decodeSlice
func TestDecodeBadDataTypeInSlice(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"Toto": "titi",
	}
	result := []struct {
		Toto string
	}{}

	if err := Decode(input, &result); err == nil {
		t.Error("An error was expected, got nil")
	}
}

// #202 Ensure that intermediate maps in the struct -> struct decode process are settable
// and not just the elements within them.
func TestDecodeIntermediateMapsSettable(t *testing.T) {
	type Timestamp struct {
		Seconds int64
		Nanos   int32
	}

	type TsWrapper struct {
		Timestamp *Timestamp
	}

	type TimeWrapper struct {
		Timestamp time.Time
	}

	input := TimeWrapper{
		Timestamp: time.Unix(123456789, 987654),
	}

	expected := TsWrapper{
		Timestamp: &Timestamp{
			Seconds: 123456789,
			Nanos:   987654,
		},
	}

	timePtrType := reflect.TypeOf((*time.Time)(nil))
	mapStrInfType := reflect.TypeOf((map[string]any)(nil))

	var actual TsWrapper
	decoder, err := NewDecoder(&DecoderConfig{
		Result: &actual,
		DecodeHook: func(from, to reflect.Type, data any) (any, error) {
			if from == timePtrType && to == mapStrInfType {
				ts := data.(*time.Time)
				nanos := ts.UnixNano()

				seconds := nanos / 1000000000
				nanos = nanos % 1000000000

				return &map[string]any{
					"Seconds": seconds,
					"Nanos":   int32(nanos),
				}, nil
			}
			return data, nil
		},
	})
	if err != nil {
		t.Fatalf("failed to create decoder: %v", err)
	}

	if err := decoder.Decode(&input); err != nil {
		t.Fatalf("failed to decode input: %v", err)
	}

	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("expected: %#[1]v (%[1]T), got: %#[2]v (%[2]T)", expected, actual)
	}
}

// GH-206: decodeInt throws an error for an empty string
func TestDecode_weakEmptyStringToInt(t *testing.T) {
	input := map[string]any{
		"StringToInt":   "",
		"StringToUint":  "",
		"StringToBool":  "",
		"StringToFloat": "",
	}

	expectedResultWeak := TypeConversionResult{
		StringToInt:   0,
		StringToUint:  0,
		StringToBool:  false,
		StringToFloat: 0,
	}

	// Test weak type conversion
	var resultWeak TypeConversionResult
	err := WeakDecode(input, &resultWeak)
	if err != nil {
		t.Fatalf("got an err: %s", err)
	}

	if !reflect.DeepEqual(resultWeak, expectedResultWeak) {
		t.Errorf("expected \n%#v, got: \n%#v", expectedResultWeak, resultWeak)
	}
}

// GH-228: Squash cause *time.Time set to zero
func TestMapSquash(t *testing.T) {
	type AA struct {
		T *time.Time
	}
	type A struct {
		AA
	}

	v := time.Now()
	in := &AA{
		T: &v,
	}
	out := &A{}
	d, err := NewDecoder(&DecoderConfig{
		Squash: true,
		Result: out,
	})
	if err != nil {
		t.Fatalf("err: %s", err)
	}
	if err := d.Decode(in); err != nil {
		t.Fatalf("err: %s", err)
	}

	// these failed
	if !v.Equal(*out.T) {
		t.Fatal("expected equal")
	}
	if out.T.IsZero() {
		t.Fatal("expected false")
	}
}

// GH-238: Empty key name when decoding map from struct with only omitempty flag
func TestMapOmitEmptyWithEmptyFieldnameInTag(t *testing.T) {
	type Struct struct {
		Username string `mapstructure:",omitempty"`
		Age      int    `mapstructure:",omitempty"`
	}

	s := Struct{
		Username: "Joe",
	}
	var m map[string]any

	if err := Decode(s, &m); err != nil {
		t.Fatal(err)
	}

	if len(m) != 1 {
		t.Fatalf("fail: %#v", m)
	}
	if m["Username"] != "Joe" {
		t.Fatalf("fail: %#v", m)
	}
}

// GH-340: Decoding array of slices causes panic
type HasNonComparableType struct {
	NonComparableType [2][]byte
}

func TestDecode_nonComparableType(t *testing.T) {
	decodeTo := &HasNonComparableType{}
	expected := [2][]byte{{1, 2}, {3, 4, 5}}
	if err := Decode(map[string]any{"NonComparableType": expected}, &decodeTo); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expected, decodeTo.NonComparableType) {
		t.Fatalf("fail: %#v", decodeTo.NonComparableType)
	}
}

// GH-347: Decoding maps with multiple indirection results in an error
func TestDecodeToMapWithMultipleIndirection(t *testing.T) {
	t.Run("Struct", func(t *testing.T) {
		type Struct struct {
			Foo string `mapstructure:"foo"`
		}

		v := Struct{
			Foo: "bar",
		}

		i := &v
		ii := &i
		iii := &ii

		var actual map[string]any

		if err := Decode(iii, &actual); err != nil {
			t.Fatal(err)
		}

		expected := map[string]any{
			"foo": "bar",
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("expected: %#v, got: %#v", expected, actual)
		}
	})

	t.Run("Map", func(t *testing.T) {
		v := map[string]any{
			"foo": "bar",
		}

		i := &v
		ii := &i
		iii := &ii

		var actual map[string]any

		if err := Decode(iii, &actual); err != nil {
			t.Fatal(err)
		}

		expected := map[string]any{
			"foo": "bar",
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("expected: %#v, got: %#v", expected, actual)
		}
	})

	t.Run("Array", func(t *testing.T) {
		v := [1]map[string]any{
			{
				"foo": "bar",
			},
		}

		i := &v
		ii := &i
		iii := &ii

		var actual map[string]any

		if err := WeakDecode(iii, &actual); err != nil {
			t.Fatal(err)
		}

		expected := map[string]any{
			"foo": "bar",
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("expected: %#v, got: %#v", expected, actual)
		}
	})

	t.Run("Slice", func(t *testing.T) {
		v := []map[string]any{
			{
				"foo": "bar",
			},
		}

		i := &v
		ii := &i
		iii := &ii

		var actual map[string]any

		if err := WeakDecode(iii, &actual); err != nil {
			t.Fatal(err)
		}

		expected := map[string]any{
			"foo": "bar",
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("expected: %#v, got: %#v", expected, actual)
		}
	})
}

// GH-229: numeric inputs that do not fit the destination field must be
// rejected instead of silently wrapping or saturating.
func TestDecode_NumericOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  any
		target any
	}{
		{"int 300 into int8", 300, &struct{ V int8 }{}},
		{"uint64 300 into uint8", uint64(300), &struct{ V uint8 }{}},
		{"uint64 MaxUint64 into int", uint64(math.MaxUint64), &struct{ V int }{}},
		{"float64 70000.5 into int16", 70000.5, &struct{ V int16 }{}},
		{"float64 1e30 into int", 1e30, &struct{ V int }{}},
		{"float64 1e300 into float32", 1e300, &struct{ V float32 }{}},
		{"json.Number 300 into int8", json.Number("300"), &struct{ V int8 }{}},
		{"int8 -1 into uint8", int8(-1), &struct{ V uint8 }{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Decode(map[string]any{"v": tt.input}, tt.target)
			if err == nil {
				t.Fatalf("expected an overflow error, got nil")
			}

			// Field errors are collected into an aggregate error that implements
			// Unwrap() []error. Take the aggregate explicitly and inspect its
			// single child: errors.As only descends into Unwrap() []error from
			// Go 1.20 on, while go.mod and CI still support Go 1.18 and 1.19.
			var joinedErr interface{ Unwrap() []error }
			if !errors.As(err, &joinedErr) {
				t.Fatalf("expected an aggregate error, got %T: %v", err, err)
			}

			errs := joinedErr.Unwrap()
			if len(errs) != 1 {
				t.Fatalf("expected exactly one field error, got %d: %v", len(errs), err)
			}

			var parseErr *ParseError
			if !errors.As(errs[0], &parseErr) {
				t.Fatalf("expected a ParseError, got %T: %v", errs[0], errs[0])
			}

			// The error must still point at the offending field.
			var decodeErr *DecodeError
			if !errors.As(errs[0], &decodeErr) {
				t.Fatalf("expected a DecodeError, got %T: %v", errs[0], errs[0])
			}
			if decodeErr.Name() != "V" {
				t.Fatalf("expected field name %q, got %q", "V", decodeErr.Name())
			}
		})
	}
}

// GH-229: values that do fit must keep decoding as before.
func TestDecode_NumericOverflowFits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    any
		target   any
		expected any
	}{
		{"int 127 into int8", 127, &struct{ V int8 }{}, int8(127)},
		{"int -128 into int8", -128, &struct{ V int8 }{}, int8(-128)},
		{"uint64 255 into uint8", uint64(255), &struct{ V uint8 }{}, uint8(255)},
		{"int64 MaxInt64 into int64", int64(math.MaxInt64), &struct{ V int64 }{}, int64(math.MaxInt64)},
		{"float64 1e38 into float32", 1e38, &struct{ V float32 }{}, float32(1e38)},
		{"float64 123.0 into int", 123.0, &struct{ V int }{}, 123},
		{"json.Number 127 into int8", json.Number("127"), &struct{ V int8 }{}, int8(127)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Decode(map[string]any{"v": tt.input}, tt.target); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got := reflect.ValueOf(tt.target).Elem().Field(0).Interface()
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("expected: %#v, got: %#v", tt.expected, got)
			}
		})
	}
}

// GH-229: WeaklyTypedInput documents that negative numbers are converted to
// overflowed uint values, so that conversion must keep working.
func TestDecode_WeakNegativeToUintStillWraps(t *testing.T) {
	t.Parallel()

	var out struct{ V uint64 }

	if err := WeakDecode(map[string]any{"v": -1}, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.V != math.MaxUint64 {
		t.Fatalf("expected: %#v, got: %#v", uint64(math.MaxUint64), out.V)
	}
}

// float32Alias is a named float32 type; decoding must treat it like a float32.
type float32Alias float32

// GH-230: a finite float64 that rounds to a finite float32 must not be
// reported as an overflow. 3.4028235e+38 is the shortest float32 form of
// math.MaxFloat32; parsed as a float64 it is slightly above math.MaxFloat32
// and still rounds down to it, so a float32 that is written out and read back
// has to keep decoding.
func TestDecode_Float32RoundsToMaxFloat32(t *testing.T) {
	t.Parallel()

	maxText := strconv.FormatFloat(math.MaxFloat32, 'g', -1, 32)
	f64, err := strconv.ParseFloat(maxText, 64)
	if err != nil {
		t.Fatalf("cannot parse %q: %v", maxText, err)
	}

	// Guard the premise of this test: the float64 value is above the float32
	// bound, so only rounding keeps it in range.
	if f64 <= float64(math.MaxFloat32) {
		t.Fatalf("%q is not above math.MaxFloat32 as a float64: %v", maxText, f64)
	}

	var jsonMap map[string]any
	if err := json.Unmarshal([]byte(`{"V":`+maxText+`}`), &jsonMap); err != nil {
		t.Fatalf("cannot unmarshal %q: %v", maxText, err)
	}
	if _, ok := jsonMap["V"].(float64); !ok {
		t.Fatalf("expected the json map value to be a float64, got %T", jsonMap["V"])
	}

	// Parsing this integer as float64 rounds it up to the float32 overflow
	// midpoint, even though it is one less than the midpoint.
	const belowMidpoint = "340282356779733661637539395458142568447"

	tests := []struct {
		name  string
		input any
		want  float32
	}{
		{"float64 max float32 text", f64, math.MaxFloat32},
		{"float64 negative max float32 text", -f64, -math.MaxFloat32},
		{"json map value", jsonMap["V"], math.MaxFloat32},
		{"json.Number max float32 text", json.Number(maxText), math.MaxFloat32},
		{"json.Number negative max float32 text", json.Number("-" + maxText), -math.MaxFloat32},
		{"json.Number just inside positive midpoint", json.Number(belowMidpoint), math.MaxFloat32},
		{"json.Number just inside negative midpoint", json.Number("-" + belowMidpoint), -math.MaxFloat32},
		{"float64 next after max float32", math.Nextafter(float64(math.MaxFloat32), math.Inf(1)), math.MaxFloat32},
		{"float64 that rounds to zero", 1e-50, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := struct{ V float32 }{V: 7}

			if err := Decode(map[string]any{"V": tt.input}, &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got, want := math.Float32bits(out.V), math.Float32bits(tt.want); got != want {
				t.Fatalf("expected bits %#08x (%v), got %#08x (%v)", want, tt.want, got, out.V)
			}
		})
	}

	t.Run("named float32 field", func(t *testing.T) {
		var out struct{ V float32Alias }

		if err := Decode(map[string]any{"V": f64}, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got := float32(out.V); got != math.MaxFloat32 {
			t.Fatalf("expected %v, got %v", float32(math.MaxFloat32), got)
		}
	})

	t.Run("float64 field", func(t *testing.T) {
		var out struct{ V float64 }

		if err := Decode(map[string]any{"V": 1e300}, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if out.V != 1e300 {
			t.Fatalf("expected %v, got %v", 1e300, out.V)
		}
	})
}

// GH-230: a finite value that does reach infinity as a float32 is still an
// overflow, on both the float input and the json.Number input.
func TestDecode_Float32TrueOverflowStillFails(t *testing.T) {
	t.Parallel()

	const midpoint = "340282356779733661637539395458142568448"

	tests := []struct {
		name  string
		input any
	}{
		{"float64 1e300", 1e300},
		{"float64 -1e300", -1e300},
		{"json.Number 1e300", json.Number("1e300")},
		{"json.Number at positive midpoint", json.Number(midpoint)},
		{"json.Number at negative midpoint", json.Number("-" + midpoint)},
		{"float64 immediately above the rounding boundary", float64(math.MaxFloat32) + math.Ldexp(1, 104)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := struct{ V float32 }{V: 7}

			err := Decode(map[string]any{"V": tt.input}, &out)
			if err == nil {
				t.Fatalf("expected an overflow error, got nil (V=%v)", out.V)
			}
			if out.V != 7 {
				t.Fatalf("expected V to remain 7, got %v", out.V)
			}

			// Same Go 1.18/1.19 compatible access as TestDecode_NumericOverflow:
			// errors.As only descends into Unwrap() []error from Go 1.20 on.
			var joinedErr interface{ Unwrap() []error }
			if !errors.As(err, &joinedErr) {
				t.Fatalf("expected an aggregate error, got %T: %v", err, err)
			}

			errs := joinedErr.Unwrap()
			if len(errs) != 1 {
				t.Fatalf("expected exactly one field error, got %d: %v", len(errs), err)
			}

			var parseErr *ParseError
			if !errors.As(errs[0], &parseErr) {
				t.Fatalf("expected a ParseError, got %T: %v", errs[0], errs[0])
			}

			var decodeErr *DecodeError
			if !errors.As(errs[0], &decodeErr) {
				t.Fatalf("expected a DecodeError, got %T: %v", errs[0], errs[0])
			}
			if decodeErr.Name() != "V" {
				t.Fatalf("expected field name %q, got %q", "V", decodeErr.Name())
			}
		})
	}
}

// GH-230: non-finite inputs are not overflows. They keep decoding unchanged;
// the overflow checks only apply to finite values.
func TestDecode_Float32NonFiniteUnchanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input float64
		check func(float32) bool
	}{
		{"positive infinity", math.Inf(1), func(f float32) bool { return math.IsInf(float64(f), 1) }},
		{"negative infinity", math.Inf(-1), func(f float32) bool { return math.IsInf(float64(f), -1) }},
		{"not a number", math.NaN(), func(f float32) bool { return math.IsNaN(float64(f)) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out struct{ V float32 }

			if err := Decode(map[string]any{"V": tt.input}, &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.check(out.V) {
				t.Fatalf("expected %v to be preserved, got %v", tt.input, out.V)
			}
		})
	}
}
