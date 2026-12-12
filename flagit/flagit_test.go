package flagit

import (
	"errors"
	"flag"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/neatplatform/craft/internal/ptr"
	"github.com/neatplatform/craft/internal/rflct"
)

func TestFlagValue(t *testing.T) {
	d := time.Second

	tests := []struct {
		name             string
		v                flagValue
		setVal           string
		expectedSetError string
	}{
		{
			name: "OK",
			v: flagValue{
				continueOnError: false,
				value:           reflect.ValueOf(&d).Elem(),
				sep:             ",",
			},
			setVal:           "1m",
			expectedSetError: "",
		},
		{
			name: "Error",
			v: flagValue{
				continueOnError: false,
				value:           reflect.ValueOf(&d).Elem(),
				sep:             ",",
			},
			setVal:           "invalid",
			expectedSetError: `time: invalid duration "invalid"`,
		},
		{
			name: "ContinueOnError",
			v: flagValue{
				continueOnError: true,
				value:           reflect.ValueOf(&d).Elem(),
				sep:             ",",
			},
			setVal:           "invalid",
			expectedSetError: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Empty(t, tc.v.String())

			err := tc.v.Set(tc.setVal)
			if tc.expectedSetError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedSetError)
			}
		})
	}
}

func TestRegister(t *testing.T) {
	fs := flag.NewFlagSet("app", flag.ContinueOnError)
	fs.String("string", "", "")

	url1, _ := url.Parse("service-1")
	url2, _ := url.Parse("service-2")

	re1 := regexp.MustCompilePOSIX("[:digit:]")
	re2 := regexp.MustCompilePOSIX("[:alpha:]")

	flags := &rflct.Flags{
		Value: rflct.Value{
			String:   "foo",
			Bool:     false,
			Float32:  3.1415,
			Float64:  3.14159265359,
			Int:      -9223372036854775808,
			Int8:     -128,
			Int16:    -32768,
			Int32:    -2147483648,
			Int64:    -9223372036854775808,
			Uint:     0,
			Uint8:    0,
			Uint16:   0,
			Uint32:   0,
			Uint64:   0,
			Byte:     0,
			Rune:     -2147483648,
			Duration: time.Second,
			URL:      *url1,
			Regexp:   *re1,
		},
		Pointer: rflct.Pointer{
			String:   ptr.String("foo"),
			Bool:     ptr.Bool(false),
			Float32:  ptr.Float32(3.1415),
			Float64:  ptr.Float64(3.14159265359),
			Int:      ptr.Int(-9223372036854775808),
			Int8:     ptr.Int8(-128),
			Int16:    ptr.Int16(-32768),
			Int32:    ptr.Int32(-2147483648),
			Int64:    ptr.Int64(-9223372036854775808),
			Uint:     ptr.Uint(0),
			Uint8:    ptr.Uint8(0),
			Uint16:   ptr.Uint16(0),
			Uint32:   ptr.Uint32(0),
			Uint64:   ptr.Uint64(0),
			Byte:     ptr.Byte(0),
			Rune:     ptr.Rune(-2147483648),
			Duration: ptr.Duration(time.Second),
			URL:      url1,
			Regexp:   re1,
		},
		Slice: rflct.Slice{
			String:   []string{"foo", "bar"},
			Bool:     []bool{false, true},
			Float32:  []float32{3.1415, 2.7182},
			Float64:  []float64{3.14159265359, 2.71828182845},
			Int:      []int{-9223372036854775808, 9223372036854775807},
			Int8:     []int8{-128, 127},
			Int16:    []int16{-32768, 32767},
			Int32:    []int32{-2147483648, 2147483647},
			Int64:    []int64{-9223372036854775808, 9223372036854775807},
			Uint:     []uint{0, 18446744073709551615},
			Uint8:    []uint8{0, 255},
			Uint16:   []uint16{0, 65535},
			Uint32:   []uint32{0, 4294967295},
			Uint64:   []uint64{0, 18446744073709551615},
			Byte:     []byte{0, 255},
			Rune:     []rune{-2147483648, 2147483647},
			Duration: []time.Duration{time.Second, time.Minute},
			URL:      []url.URL{*url1, *url2},
			Regexp:   []regexp.Regexp{*re1, *re2},
		},
	}

	tests := []struct {
		name               string
		args               []string
		fs                 *flag.FlagSet
		s                  any
		continueOnError    bool
		expectedError      error
		expectedParseError string
		expected           *rflct.Flags
	}{
		{
			name:               "NonStruct",
			args:               []string{},
			fs:                 new(flag.FlagSet),
			s:                  new(string),
			continueOnError:    false,
			expectedError:      errors.New("non-struct type: you should pass a pointer to a struct type"),
			expectedParseError: "",
			expected:           &rflct.Flags{},
		},
		{
			name:               "NonPointer",
			args:               []string{},
			fs:                 new(flag.FlagSet),
			s:                  rflct.Flags{},
			continueOnError:    false,
			expectedError:      errors.New("non-pointer type: you should pass a pointer to a struct type"),
			expectedParseError: "",
			expected:           &rflct.Flags{},
		},
		{
			name:               "FlagRegistered_StopOnError",
			args:               []string{},
			fs:                 fs,
			s:                  &rflct.Flags{},
			continueOnError:    false,
			expectedError:      errors.New("flag already registered: string"),
			expectedParseError: "",
			expected:           &rflct.Flags{},
		},
		{
			name:               "FlagRegistered_ContinueOnError",
			args:               []string{},
			fs:                 fs,
			s:                  &rflct.Flags{},
			continueOnError:    true,
			expectedError:      nil,
			expectedParseError: "",
			expected:           &rflct.Flags{},
		},
		{
			name:               "FromDefaults",
			args:               []string{},
			fs:                 new(flag.FlagSet),
			s:                  flags,
			continueOnError:    false,
			expectedError:      nil,
			expectedParseError: "",
			expected:           flags,
		},
		{
			name: "FromFlags",
			args: []string{
				"-string=foo",
				"-bool=false",
				"-float32=3.1415",
				"-float64=3.14159265359",
				"-int=-9223372036854775808",
				"-int8=-128",
				"-int16=-32768",
				"-int32=-2147483648",
				"-int64=-9223372036854775808",
				"-uint=0",
				"-uint8=0",
				"-uint16=0",
				"-uint32=0",
				"-uint64=0",
				"-byte=0",
				"-rune=-2147483648",
				"-duration=1s",
				"-url=service-1",
				"-regexp=[:digit:]",
				"-string-pointer=foo",
				"-bool-pointer=false",
				"-float32-pointer=3.1415",
				"-float64-pointer=3.14159265359",
				"-int-pointer=-9223372036854775808",
				"-int8-pointer=-128",
				"-int16-pointer=-32768",
				"-int32-pointer=-2147483648",
				"-int64-pointer=-9223372036854775808",
				"-uint-pointer=0",
				"-uint8-pointer=0",
				"-uint16-pointer=0",
				"-uint32-pointer=0",
				"-uint64-pointer=0",
				"-byte-pointer=0",
				"-rune-pointer=-2147483648",
				"-duration-pointer=1s",
				"-url-pointer=service-1",
				"-regexp-pointer=[:digit:]",
				"-string-slice=foo,bar",
				"-bool-slice=false,true",
				"-float32-slice=3.1415,2.7182",
				"-float64-slice=3.14159265359,2.71828182845",
				"-int-slice=-9223372036854775808,9223372036854775807",
				"-int8-slice=-128,127",
				"-int16-slice=-32768,32767",
				"-int32-slice=-2147483648,2147483647",
				"-int64-slice=-9223372036854775808,9223372036854775807",
				"-uint-slice=0,18446744073709551615",
				"-uint8-slice=0,255",
				"-uint16-slice=0,65535",
				"-uint32-slice=0,4294967295",
				"-uint64-slice=0,18446744073709551615",
				"-byte-slice=0,255",
				"-rune-slice=-2147483648,2147483647",
				"-duration-slice=1s,1m",
				"-url-slice=service-1,service-2",
				"-regexp-slice=[:digit:],[:alpha:]",
			},
			fs:                 new(flag.FlagSet),
			s:                  &rflct.Flags{},
			continueOnError:    false,
			expectedError:      nil,
			expectedParseError: "",
			expected:           flags,
		},
		{
			name:               "StopOnError",
			args:               []string{"-int=invalid"},
			fs:                 new(flag.FlagSet),
			s:                  &rflct.Flags{},
			continueOnError:    false,
			expectedError:      nil,
			expectedParseError: `invalid value "invalid" for flag -int: strconv.ParseInt: parsing "invalid": invalid syntax`,
			expected:           &rflct.Flags{},
		},
		{
			name: "ContinueOnError",
			args: []string{
				"-bool=invalid",
				"-float32=invalid",
				"-float64=invalid",
				"-int=invalid",
				"-int8=invalid",
				"-int16=invalid",
				"-int32=invalid",
				"-int64=invalid",
				"-uint=invalid",
				"-uint8=invalid",
				"-uint16=invalid",
				"-uint32=invalid",
				"-uint64=invalid",
				"-url=:",
				"-regexp=[:invalid:",
				"-duration=invalid",
				"-bool-pointer=invalid",
				"-float32-pointer=invalid",
				"-float64-pointer=invalid",
				"-int-pointer=invalid",
				"-int8-pointer=invalid",
				"-int16-pointer=invalid",
				"-int32-pointer=invalid",
				"-int64-pointer=invalid",
				"-uint-pointer=invalid",
				"-uint8-pointer=invalid",
				"-uint16-pointer=invalid",
				"-uint32-pointer=invalid",
				"-uint64-pointer=invalid",
				"-url-pointer=:",
				"-regexp-pointer=[:invalid:",
				"-duration-pointer=invalid",
				"-bool-slice=invalid",
				"-float32-slice=invalid",
				"-float64-slice=invalid",
				"-int-slice=invalid",
				"-int8-slice=invalid",
				"-int16-slice=invalid",
				"-int32-slice=invalid",
				"-int64-slice=invalid",
				"-uint-slice=invalid",
				"-uint8-slice=invalid",
				"-uint16-slice=invalid",
				"-uint32-slice=invalid",
				"-uint64-slice=invalid",
				"-url-slice=:",
				"-regexp-slice=[:invalid:",
				"-duration-slice=invalid",
			},
			fs:                 new(flag.FlagSet),
			s:                  &rflct.Flags{},
			continueOnError:    true,
			expectedError:      nil,
			expectedParseError: `invalid boolean value "invalid" for -bool: parse error`,
			expected:           &rflct.Flags{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Register(tc.fs, tc.s, tc.continueOnError)
			assert.Equal(t, tc.expectedError, err)

			if tc.expectedError == nil {
				err := tc.fs.Parse(tc.args)

				if tc.expectedParseError == "" {
					assert.NoError(t, err)
					assert.Equal(t, tc.expected, tc.s)
				} else {
					assert.Error(t, err)
					assert.EqualError(t, err, tc.expectedParseError)
				}
			}
		})
	}

	t.Run("StructPointer", func(t *testing.T) {
		s := &pointerSpec{
			Contact: &contact{
				Email:   "john@example.com",
				Address: &address{},
			},
		}

		args := []string{
			"-contact.email", "jane@example.com",
			"-contact.address.city", "Toronto",
		}

		expectedContact := &contact{
			Email: "jane@example.com",
			Address: &address{
				City: "Toronto",
			},
		}

		fs := flag.NewFlagSet("app", flag.ContinueOnError)

		err := Register(fs, s, false)
		assert.NoError(t, err)
		assert.NotNil(t, fs.Lookup("contact.email"))
		assert.NotNil(t, fs.Lookup("contact.address.city"))

		err = fs.Parse(args)
		assert.NoError(t, err)
		assert.Equal(t, expectedContact, s.Contact)
	})
}

func TestParse(t *testing.T) {
	url1, _ := url.Parse("service-1")
	url2, _ := url.Parse("service-2")

	re1 := regexp.MustCompilePOSIX("[:digit:]")
	re2 := regexp.MustCompilePOSIX("[:alpha:]")

	flags := &rflct.Flags{
		Value: rflct.Value{
			String:   "foo",
			Bool:     false,
			Int:      -9223372036854775808,
			Int8:     -128,
			Int16:    -32768,
			Int32:    -2147483648,
			Int64:    -9223372036854775808,
			Uint:     0,
			Uint8:    0,
			Uint16:   0,
			Uint32:   0,
			Uint64:   0,
			Float32:  3.1415,
			Float64:  3.14159265359,
			Byte:     0,
			Rune:     -2147483648,
			Duration: time.Second,
			URL:      *url1,
			Regexp:   *re1,
		},
		Pointer: rflct.Pointer{
			String:   ptr.String("foo"),
			Bool:     ptr.Bool(false),
			Int:      ptr.Int(-9223372036854775808),
			Int8:     ptr.Int8(-128),
			Int16:    ptr.Int16(-32768),
			Int32:    ptr.Int32(-2147483648),
			Int64:    ptr.Int64(-9223372036854775808),
			Uint:     ptr.Uint(0),
			Uint8:    ptr.Uint8(0),
			Uint16:   ptr.Uint16(0),
			Uint32:   ptr.Uint32(0),
			Uint64:   ptr.Uint64(0),
			Float32:  ptr.Float32(3.1415),
			Float64:  ptr.Float64(3.14159265359),
			Byte:     ptr.Byte(0),
			Rune:     ptr.Rune(-2147483648),
			Duration: ptr.Duration(time.Second),
			URL:      url1,
			Regexp:   re1,
		},
		Slice: rflct.Slice{
			String:   []string{"foo", "bar"},
			Bool:     []bool{false, true},
			Int:      []int{-9223372036854775808, 9223372036854775807},
			Int8:     []int8{-128, 127},
			Int16:    []int16{-32768, 32767},
			Int32:    []int32{-2147483648, 2147483647},
			Int64:    []int64{-9223372036854775808, 9223372036854775807},
			Uint:     []uint{0, 18446744073709551615},
			Uint8:    []uint8{0, 255},
			Uint16:   []uint16{0, 65535},
			Uint32:   []uint32{0, 4294967295},
			Uint64:   []uint64{0, 18446744073709551615},
			Float32:  []float32{3.1415, 2.7182},
			Float64:  []float64{3.14159265359, 2.71828182845},
			Byte:     []byte{0, 255},
			Rune:     []rune{-2147483648, 2147483647},
			Duration: []time.Duration{time.Second, time.Minute},
			URL:      []url.URL{*url1, *url2},
			Regexp:   []regexp.Regexp{*re1, *re2},
		},
	}

	tests := []struct {
		name            string
		args            []string
		s               any
		continueOnError bool
		expectedError   string
		expected        *rflct.Flags
	}{
		{
			name:            "NonStruct",
			args:            []string{"app"},
			s:               new(string),
			continueOnError: false,
			expectedError:   "non-struct type: you should pass a pointer to a struct type",
			expected:        &rflct.Flags{},
		},
		{
			name:            "NonPointer",
			args:            []string{"app"},
			s:               rflct.Flags{},
			continueOnError: false,
			expectedError:   "non-pointer type: you should pass a pointer to a struct type",
			expected:        &rflct.Flags{},
		},
		{
			name:            "FromDefaults",
			args:            []string{"app"},
			s:               flags,
			continueOnError: false,
			expectedError:   "",
			expected:        flags,
		},
		{
			name: "FromFlags",
			args: []string{
				"app",
				"-string=foo",
				"-bool=false",
				"-int=-9223372036854775808",
				"-int8=-128",
				"-int16=-32768",
				"-int32=-2147483648",
				"-int64=-9223372036854775808",
				"-uint=0",
				"-uint8=0",
				"-uint16=0",
				"-uint32=0",
				"-uint64=0",
				"-float32=3.1415",
				"-float64=3.14159265359",
				"-byte=0",
				"-rune=-2147483648",
				"-duration=1s",
				"-url=service-1",
				"-regexp=[:digit:]",
				"-string-pointer=foo",
				"-bool-pointer=false",
				"-int-pointer=-9223372036854775808",
				"-int8-pointer=-128",
				"-int16-pointer=-32768",
				"-int32-pointer=-2147483648",
				"-int64-pointer=-9223372036854775808",
				"-uint-pointer=0",
				"-uint8-pointer=0",
				"-uint16-pointer=0",
				"-uint32-pointer=0",
				"-uint64-pointer=0",
				"-float32-pointer=3.1415",
				"-float64-pointer=3.14159265359",
				"-byte-pointer=0",
				"-rune-pointer=-2147483648",
				"-duration-pointer=1s",
				"-url-pointer=service-1",
				"-regexp-pointer=[:digit:]",
				"-string-slice=foo,bar",
				"-bool-slice=false,true",
				"-int-slice=-9223372036854775808,9223372036854775807",
				"-int8-slice=-128,127",
				"-int16-slice=-32768,32767",
				"-int32-slice=-2147483648,2147483647",
				"-int64-slice=-9223372036854775808,9223372036854775807",
				"-uint-slice=0,18446744073709551615",
				"-uint8-slice=0,255",
				"-uint16-slice=0,65535",
				"-uint32-slice=0,4294967295",
				"-uint64-slice=0,18446744073709551615",
				"-float32-slice=3.1415,2.7182",
				"-float64-slice=3.14159265359,2.71828182845",
				"-byte-slice=0,255",
				"-rune-slice=-2147483648,2147483647",
				"-duration-slice=1s,1m",
				"-url-slice=service-1,service-2",
				"-regexp-slice=[:digit:],[:alpha:]",
			},
			s:               &rflct.Flags{},
			continueOnError: false,
			expectedError:   "",
			expected:        flags,
		},
		{
			name: "StopOnError",
			args: []string{
				"app",
				"-int=invalid",
			},
			s:               &rflct.Flags{},
			continueOnError: false,
			expectedError:   `strconv.ParseInt: parsing "invalid": invalid syntax`,
			expected:        &rflct.Flags{},
		},
		{
			name: "ContinueOnError",
			args: []string{
				"app",
				"-bool=invalid",
				"-int=invalid",
				"-int8=invalid",
				"-int16=invalid",
				"-int32=invalid",
				"-int64=invalid",
				"-uint=invalid",
				"-uint8=invalid",
				"-uint16=invalid",
				"-uint32=invalid",
				"-uint64=invalid",
				"-float32=invalid",
				"-float64=invalid",
				"-url=:",
				"-regexp=[:invalid:",
				"-duration=invalid",
				"-bool-pointer=invalid",
				"-int-pointer=invalid",
				"-int8-pointer=invalid",
				"-int16-pointer=invalid",
				"-int32-pointer=invalid",
				"-int64-pointer=invalid",
				"-uint-pointer=invalid",
				"-uint8-pointer=invalid",
				"-uint16-pointer=invalid",
				"-uint32-pointer=invalid",
				"-uint64-pointer=invalid",
				"-float32-pointer=invalid",
				"-float64-pointer=invalid",
				"-url-pointer=:",
				"-regexp-pointer=[:invalid:",
				"-duration-pointer=invalid",
				"-bool-slice=invalid",
				"-int-slice=invalid",
				"-int8-slice=invalid",
				"-int16-slice=invalid",
				"-int32-slice=invalid",
				"-int64-slice=invalid",
				"-uint-slice=invalid",
				"-uint8-slice=invalid",
				"-uint16-slice=invalid",
				"-uint32-slice=invalid",
				"-uint64-slice=invalid",
				"-float32-slice=invalid",
				"-float64-slice=invalid",
				"-url-slice=:",
				"-regexp-slice=[:invalid:",
				"-duration-slice=invalid",
			},
			s:               &rflct.Flags{},
			continueOnError: true,
			expectedError:   "",
			expected:        &rflct.Flags{},
		},
	}

	origArgs := os.Args
	defer func() {
		os.Args = origArgs
	}()

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			os.Args = tc.args

			err := Parse(tc.s, tc.continueOnError)

			if tc.expectedError == "" {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, tc.s)
			} else {
				assert.Error(t, err)
				assert.EqualError(t, err, tc.expectedError)
			}
		})
	}

	t.Run("StructPointer", func(t *testing.T) {
		s := &pointerSpec{
			Contact: &contact{
				Email:   "john@example.com",
				Address: &address{},
			},
		}

		os.Args = []string{
			"app",
			"-contact.email", "jane@example.com",
			"-contact.address.city", "Toronto",
		}

		expectedContact := &contact{
			Email: "jane@example.com",
			Address: &address{
				City: "Toronto",
			},
		}

		err := Parse(s, false)
		assert.NoError(t, err)
		assert.Equal(t, expectedContact, s.Contact)
	})
}

func TestIterateOnFields(t *testing.T) {
	type invalid struct {
		LogLevel string `flag:"log level"`
	}

	tests := []struct {
		name               string
		s                  any
		continueOnError    bool
		expectedError      error
		expectedFieldNames []string
		expectedFlagNames  []string
		expectedListSeps   []string
	}{
		{
			name:               "StopOnError",
			s:                  &invalid{},
			continueOnError:    false,
			expectedError:      errors.New("invalid flag name: log level"),
			expectedFieldNames: []string{},
			expectedFlagNames:  []string{},
			expectedListSeps:   []string{},
		},
		{
			name:               "StopOnError_StructPointer",
			s:                  &struct{ Ptr *invalid }{Ptr: &invalid{}},
			continueOnError:    false,
			expectedError:      errors.New("invalid flag name: log level"),
			expectedFieldNames: []string{},
			expectedFlagNames:  []string{},
			expectedListSeps:   []string{},
		},
		{
			name:               "ContinueOnError",
			s:                  &invalid{},
			continueOnError:    true,
			expectedError:      nil,
			expectedFieldNames: []string{},
			expectedFlagNames:  []string{},
			expectedListSeps:   []string{},
		},
		{
			name:            "OK",
			s:               &rflct.Flags{},
			continueOnError: false,
			expectedError:   nil,
			expectedFieldNames: []string{
				"String",
				"Bool",
				"Int", "Int8", "Int16", "Int32", "Int64",
				"Uint", "Uint8", "Uint16", "Uint32", "Uint64",
				"Float32", "Float64",
				"Byte", "Rune", "Duration",
				"URL", "Regexp",
				"String",
				"Bool",
				"Int", "Int8", "Int16", "Int32", "Int64",
				"Uint", "Uint8", "Uint16", "Uint32", "Uint64",
				"Float32", "Float64",
				"Byte", "Rune", "Duration",
				"URL", "Regexp",
				"String",
				"Bool",
				"Int", "Int8", "Int16", "Int32", "Int64",
				"Uint", "Uint8", "Uint16", "Uint32", "Uint64",
				"Float32", "Float64",
				"Byte", "Rune", "Duration",
				"URL", "Regexp",
			},
			expectedFlagNames: []string{
				"string",
				"bool",
				"int", "int8", "int16", "int32", "int64",
				"uint", "uint8", "uint16", "uint32", "uint64",
				"float32", "float64",
				"byte", "rune", "duration",
				"url", "regexp",
				"string-pointer",
				"bool-pointer",
				"int-pointer", "int8-pointer", "int16-pointer", "int32-pointer", "int64-pointer",
				"uint-pointer", "uint8-pointer", "uint16-pointer", "uint32-pointer", "uint64-pointer",
				"float32-pointer", "float64-pointer",
				"byte-pointer", "rune-pointer", "duration-pointer",
				"url-pointer", "regexp-pointer",
				"string-slice",
				"bool-slice",
				"int-slice", "int8-slice", "int16-slice", "int32-slice", "int64-slice",
				"uint-slice", "uint8-slice", "uint16-slice", "uint32-slice", "uint64-slice",
				"float32-slice", "float64-slice",
				"byte-slice", "rune-slice", "duration-slice",
				"url-slice", "regexp-slice",
			},
			expectedListSeps: []string{
				",",
				",",
				",", ",", ",", ",", ",",
				",", ",", ",", ",", ",",
				",", ",",
				",", ",", ",",
				",", ",",
				",",
				",",
				",", ",", ",", ",", ",",
				",", ",", ",", ",", ",",
				",", ",",
				",", ",", ",",
				",", ",",
				",",
				",",
				",", ",", ",", ",", ",",
				",", ",", ",", ",", ",",
				",", ",",
				",", ",", ",",
				",", ",",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fieldNames := []string{}
			flagNames := []string{}
			listSeps := []string{}

			vStruct, err := rflct.IsStructPtr(tc.s)
			assert.NoError(t, err)

			err = iterateOnFields("", vStruct, tc.continueOnError, func(f fieldInfo) error {
				fieldNames = append(fieldNames, f.name)
				flagNames = append(flagNames, f.flag)
				listSeps = append(listSeps, f.sep)
				return nil
			})

			assert.Equal(t, tc.expectedError, err)
			assert.Equal(t, tc.expectedFieldNames, fieldNames)
			assert.Equal(t, tc.expectedFlagNames, flagNames)
			assert.Equal(t, tc.expectedListSeps, listSeps)
		})
	}

	t.Run("Description", func(t *testing.T) {
		s := struct {
			NoDesc    string `flag:"no-desc"`
			EmptyDesc string `flag:"empty-desc,"`
			Desc      string `flag:"desc,the description"`
			Commas    string `flag:"commas,any, e.g. foo.example.com, bar.example.com"`
		}{}

		vStruct, err := rflct.IsStructPtr(&s)
		assert.NoError(t, err)

		flagNames := []string{}
		flagHelps := []string{}

		err = iterateOnFields("", vStruct, false, func(f fieldInfo) error {
			flagNames = append(flagNames, f.flag)
			flagHelps = append(flagHelps, f.help)
			return nil
		})

		assert.NoError(t, err)
		assert.Equal(t, []string{"no-desc", "empty-desc", "desc", "commas"}, flagNames)
		assert.Equal(t, []string{"", "", "the description", "any, e.g. foo.example.com, bar.example.com"}, flagHelps)
	})
}

func TestGetFlagValue(t *testing.T) {
	tests := []struct {
		args              []string
		flag              string
		expectedFlagValue string
	}{
		{[]string{"app=invalid"}, "invalid", ""},

		{[]string{"app", "-enabled"}, "enabled", "true"},
		{[]string{"app", "--enabled"}, "enabled", "true"},
		{[]string{"app", "-enabled=false"}, "enabled", "false"},
		{[]string{"app", "--enabled=false"}, "enabled", "false"},
		{[]string{"app", "-enabled", "false"}, "enabled", "false"},
		{[]string{"app", "--enabled", "false"}, "enabled", "false"},

		{[]string{"app", "-number=-10"}, "number", "-10"},
		{[]string{"app", "--number=-10"}, "number", "-10"},
		{[]string{"app", "-number", "-10"}, "number", "-10"},
		{[]string{"app", "--number", "-10"}, "number", "-10"},

		{[]string{"app", "-text=content"}, "text", "content"},
		{[]string{"app", "--text=content"}, "text", "content"},
		{[]string{"app", "-text", "content"}, "text", "content"},
		{[]string{"app", "--text", "content"}, "text", "content"},

		{[]string{"app", "-enabled", "-text=content"}, "enabled", "true"},
		{[]string{"app", "--enabled", "--text=content"}, "enabled", "true"},
		{[]string{"app", "-enabled", "-text", "content"}, "enabled", "true"},
		{[]string{"app", "--enabled", "--text", "content"}, "enabled", "true"},

		{[]string{"app", "-name-list=alice,bob"}, "name-list", "alice,bob"},
		{[]string{"app", "--name-list=alice,bob"}, "name-list", "alice,bob"},
		{[]string{"app", "-name-list", "alice,bob"}, "name-list", "alice,bob"},
		{[]string{"app", "--name-list", "alice,bob"}, "name-list", "alice,bob"},
	}

	origArgs := os.Args
	defer func() {
		os.Args = origArgs
	}()

	for _, tc := range tests {
		os.Args = tc.args
		flagValue := getFlagValue(tc.flag)

		assert.Equal(t, tc.expectedFlagValue, flagValue)
	}
}

func TestFormatValue(t *testing.T) {
	u, _ := url.Parse("https://example.com/path")
	re := regexp.MustCompilePOSIX("[:digit:]+")

	tests := []struct {
		name     string
		v        any
		expected string
	}{
		{"String", "foo", "foo"},
		{"Int", 42, "42"},
		{"Bool", true, "true"},
		{"Duration", time.Second, "1s"},
		{"URL", *u, "https://example.com/path"},
		{"Regexp", *re, "[:digit:]+"},
		{"StringPtr", ptr.String("foo"), "foo"},
		{"IntPtr", ptr.Int(42), "42"},
		{"DurationPtr", ptr.Duration(time.Second), "1s"},
		{"NilPtr", (*string)(nil), "<nil>"},
		{"URLPtr", u, "https://example.com/path"},
		{"RegexpPtr", re, "[:digit:]+"},
		{"StringSlice", []string{"a", "b"}, "[a b]"},
		{"NilSlice", []int(nil), "[]"},
		{"DurationSlice", []time.Duration{time.Second, time.Minute}, "[1s 1m0s]"},
		{"URLSlice", []url.URL{*u, *u}, "[https://example.com/path https://example.com/path]"},
		{"RegexpSlice", []regexp.Regexp{*re}, "[[:digit:]+]"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Non-addressable value
			assert.Equal(t, tc.expected, formatValue(reflect.ValueOf(tc.v)))

			// Addressable value
			p := reflect.New(reflect.TypeOf(tc.v))
			p.Elem().Set(reflect.ValueOf(tc.v))
			assert.Equal(t, tc.expected, formatValue(p.Elem()))
		})
	}
}

type (
	pointerSpec struct {
		Contact *contact `flag:"contact."`
	}

	contact struct {
		Email   string   `flag:"email"`
		Address *address `flag:"address."`
	}

	address struct {
		City string `flag:"city"`
	}
)
