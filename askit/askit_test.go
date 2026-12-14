package askit

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/neatplatform/craft/internal/ptr"
	"github.com/neatplatform/craft/internal/rflct"
)

func TestAsk(t *testing.T) {
	url1, _ := url.Parse("service-1.example.com")
	url2, _ := url.Parse("service-2.example.com")

	re1 := regexp.MustCompilePOSIX("[:digit:]")
	re2 := regexp.MustCompilePOSIX("[:alpha:]")

	flags := &rflct.Flags{
		Value: rflct.Value{
			String:   "jane@example.com",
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
			Float32:  2.7182,
			Float64:  2.71828182845,
			Byte:     0,
			Rune:     -2147483648,
			Duration: time.Second,
			URL:      *url1,
			Regexp:   *re1,
		},
		Pointer: rflct.Pointer{
			String:   ptr.String("access_token"),
			Bool:     ptr.Bool(true),
			Int:      ptr.Int(9223372036854775807),
			Int8:     ptr.Int8(127),
			Int16:    ptr.Int16(32767),
			Int32:    ptr.Int32(2147483647),
			Int64:    ptr.Int64(9223372036854775807),
			Uint:     ptr.Uint(18446744073709551615),
			Uint8:    ptr.Uint8(255),
			Uint16:   ptr.Uint16(65535),
			Uint32:   ptr.Uint32(4294967295),
			Uint64:   ptr.Uint64(18446744073709551615),
			Float32:  ptr.Float32(3.1415),
			Float64:  ptr.Float64(3.14159265359),
			Byte:     ptr.Byte(255),
			Rune:     ptr.Rune(2147483647),
			Duration: ptr.Duration(time.Minute),
			URL:      url2,
			Regexp:   re2,
		},
		Slice: rflct.Slice{
			String:   []string{"jane@example.com", "john@example.com"},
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
			Float32:  []float32{2.7182, 3.1415},
			Float64:  []float64{2.71828182845, 3.14159265359},
			Byte:     []byte{0, 255},
			Rune:     []rune{-2147483648, 2147483647},
			Duration: []time.Duration{time.Second, time.Minute},
			URL:      []url.URL{*url1, *url2},
			Regexp:   []regexp.Regexp{*re1, *re2},
		},
	}

	tests := []struct {
		name          string
		ctx           context.Context
		s             any
		asker         Asker
		expectedError string
		expected      *rflct.Flags
	}{
		{
			name:          "NonStruct",
			ctx:           context.Background(),
			s:             new(string),
			asker:         nil,
			expectedError: "non-struct type: you should pass a pointer to a struct type",
		},
		{
			name:          "NonPointer",
			ctx:           context.Background(),
			s:             rflct.Flags{},
			asker:         nil,
			expectedError: "non-pointer type: you should pass a pointer to a struct type",
		},
		{
			name: "InvalidKind",
			ctx:  context.Background(),
			s: &struct {
				Name  string `ask:"any, your name"`
				Token string `ask:"secrte, access token"`
			}{},
			asker:         nil,
			expectedError: `unknown kind "secrte" in ask tag of Token`,
		},
		{
			name: "Success_WithOldValues",
			ctx:  context.Background(),
			s:    flags,
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "N"}, // Value.String
					{OutValue: "N"}, // Value.Bool
					{OutValue: "N"}, // Value.Int
					{OutValue: "N"}, // Value.Int8
					{OutValue: "N"}, // Value.Int16
					{OutValue: "N"}, // Value.Int32
					{OutValue: "N"}, // Value.Int64
					{OutValue: "N"}, // Value.Uint
					{OutValue: "N"}, // Value.Uint8
					{OutValue: "N"}, // Value.Uint16
					{OutValue: "N"}, // Value.Uint32
					{OutValue: "N"}, // Value.Uint64
					{OutValue: "N"}, // Value.Float32
					{OutValue: "N"}, // Value.Float64
					{OutValue: "N"}, // Value.Byte
					{OutValue: "N"}, // Value.Rune
					{OutValue: "N"}, // Value.Duration
					{OutValue: "N"}, // Value.URL
					{OutValue: "N"}, // Value.Regexp
					{OutValue: "N"}, // Pointer.String
					{OutValue: "N"}, // Pointer.Bool
					{OutValue: "N"}, // Pointer.Int
					{OutValue: "N"}, // Pointer.Int8
					{OutValue: "N"}, // Pointer.Int16
					{OutValue: "N"}, // Pointer.Int32
					{OutValue: "N"}, // Pointer.Int64
					{OutValue: "N"}, // Pointer.Uint
					{OutValue: "N"}, // Pointer.Uint8
					{OutValue: "N"}, // Pointer.Uint16
					{OutValue: "N"}, // Pointer.Uint32
					{OutValue: "N"}, // Pointer.Uint64
					{OutValue: "N"}, // Pointer.Float32
					{OutValue: "N"}, // Pointer.Float64
					{OutValue: "N"}, // Pointer.Byte
					{OutValue: "N"}, // Pointer.Rune
					{OutValue: "N"}, // Pointer.Duration
					{OutValue: "N"}, // Pointer.URL
					{OutValue: "N"}, // Pointer.Regexp
					{OutValue: "N"}, // Slice.String
					{OutValue: "N"}, // Slice.Bool
					{OutValue: "N"}, // Slice.Int
					{OutValue: "N"}, // Slice.Int8
					{OutValue: "N"}, // Slice.Int16
					{OutValue: "N"}, // Slice.Int32
					{OutValue: "N"}, // Slice.Int64
					{OutValue: "N"}, // Slice.Uint
					{OutValue: "N"}, // Slice.Uint8
					{OutValue: "N"}, // Slice.Uint16
					{OutValue: "N"}, // Slice.Uint32
					{OutValue: "N"}, // Slice.Uint64
					{OutValue: "N"}, // Slice.Float32
					{OutValue: "N"}, // Slice.Float64
					{OutValue: "N"}, // Slice.Byte
					{OutValue: "N"}, // Slice.Rune
					{OutValue: "N"}, // Slice.Duration
					{OutValue: "N"}, // Slice.URL
					{OutValue: "N"}, // Slice.Regexp
				},
				AskSecretCalls: []AskSecretCall{
					{OutValue: "access_token"}, // Pointer.String
				},
			},
			expected: flags,
		},
		{
			name: "Success_WithNewValues",
			ctx:  context.Background(),
			s:    &rflct.Flags{},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"}, {OutValue: "jane@example.com"}, // Value.String
					{OutValue: "Y"}, {OutValue: "false"}, // Value.Bool
					{OutValue: "Y"}, {OutValue: "-9223372036854775808"}, // Value.Int
					{OutValue: "Y"}, {OutValue: "-128"}, // Value.Int8
					{OutValue: "Y"}, {OutValue: "-32768"}, // Value.Int16
					{OutValue: "Y"}, {OutValue: "-2147483648"}, // Value.Int32
					{OutValue: "Y"}, {OutValue: "-9223372036854775808"}, // Value.Int64
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Uint
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Uint8
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Uint16
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Uint32
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Uint64
					{OutValue: "Y"}, {OutValue: "2.7182"}, // Value.Float32
					{OutValue: "Y"}, {OutValue: "2.71828182845"}, // Value.Float64
					{OutValue: "Y"}, {OutValue: "0"}, // Value.Byte
					{OutValue: "Y"}, {OutValue: "-2147483648"}, // Value.Rune
					{OutValue: "Y"}, {OutValue: "1s"}, // Value.Duration
					{OutValue: "Y"}, {OutValue: "service-1.example.com"}, // Value.URL
					{OutValue: "Y"}, {OutValue: "[:digit:]"}, // Value.Regexp
					{OutValue: "Y"},                     // Pointer.String
					{OutValue: "Y"}, {OutValue: "true"}, // Pointer.Bool
					{OutValue: "Y"}, {OutValue: "9223372036854775807"}, // Pointer.Int
					{OutValue: "Y"}, {OutValue: "127"}, // Pointer.Int8
					{OutValue: "Y"}, {OutValue: "32767"}, // Pointer.Int16
					{OutValue: "Y"}, {OutValue: "2147483647"}, // Pointer.Int32
					{OutValue: "Y"}, {OutValue: "9223372036854775807"}, // Pointer.Int64
					{OutValue: "Y"}, {OutValue: "18446744073709551615"}, // Pointer.Uint
					{OutValue: "Y"}, {OutValue: "255"}, // Pointer.Uint8
					{OutValue: "Y"}, {OutValue: "65535"}, // Pointer.Uint16
					{OutValue: "Y"}, {OutValue: "4294967295"}, // Pointer.Uint32
					{OutValue: "Y"}, {OutValue: "18446744073709551615"}, // Pointer.Uint64
					{OutValue: "Y"}, {OutValue: "3.1415"}, // Pointer.Float32
					{OutValue: "Y"}, {OutValue: "3.14159265359"}, // Pointer.Float64
					{OutValue: "Y"}, {OutValue: "255"}, // Pointer.Byte
					{OutValue: "Y"}, {OutValue: "2147483647"}, // Pointer.Rune
					{OutValue: "Y"}, {OutValue: "1m"}, // Pointer.Duration
					{OutValue: "Y"}, {OutValue: "service-2.example.com"}, // Pointer.URL
					{OutValue: "Y"}, {OutValue: "[:alpha:]"}, // Pointer.Regexp
					{OutValue: "Y"}, {OutValue: "jane@example.com,john@example.com"}, // Slice.String
					{OutValue: "Y"}, {OutValue: "false,true"}, // Slice.Bool
					{OutValue: "Y"}, {OutValue: "-9223372036854775808,9223372036854775807"}, // Slice.Int
					{OutValue: "Y"}, {OutValue: "-128,127"}, // Slice.Int8
					{OutValue: "Y"}, {OutValue: "-32768,32767"}, // Slice.Int16
					{OutValue: "Y"}, {OutValue: "-2147483648,2147483647"}, // Slice.Int32
					{OutValue: "Y"}, {OutValue: "-9223372036854775808,9223372036854775807"}, // Slice.Int64
					{OutValue: "Y"}, {OutValue: "0,18446744073709551615"}, // Slice.Uint
					{OutValue: "Y"}, {OutValue: "0,255"}, // Slice.Uint8
					{OutValue: "Y"}, {OutValue: "0,65535"}, // Slice.Uint16
					{OutValue: "Y"}, {OutValue: "0,4294967295"}, // Slice.Uint32
					{OutValue: "Y"}, {OutValue: "0,18446744073709551615"}, // Slice.Uint64
					{OutValue: "Y"}, {OutValue: "2.7182,3.1415"}, // Slice.Float32
					{OutValue: "Y"}, {OutValue: "2.71828182845,3.14159265359"}, // Slice.Float64
					{OutValue: "Y"}, {OutValue: "0,255"}, // Slice.Byte
					{OutValue: "Y"}, {OutValue: "-2147483648,2147483647"}, // Slice.Rune
					{OutValue: "Y"}, {OutValue: "1s,1m"}, // Slice.Duration
					{OutValue: "Y"}, {OutValue: "service-1.example.com,service-2.example.com"}, // Slice.URL
					{OutValue: "Y"}, {OutValue: "[:digit:],[:alpha:]"}, // Slice.Regexp
				},
				AskSecretCalls: []AskSecretCall{
					{OutValue: "access_token"}, // Pointer.String
				},
			},
			expected: flags,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Ask(tc.ctx, tc.s, tc.asker)

			if tc.expectedError == "" {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, tc.s)
			} else {
				assert.Error(t, err)
				assert.EqualError(t, err, tc.expectedError)
			}
		})
	}

	t.Run("ContextAlreadyDone", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		s := &struct {
			Name string `ask:"any"`
		}{
			Name: "Jane",
		}

		// SpyAsker panics if asked, so nothing is prompted.
		err := Ask(ctx, s, &SpyAsker{})

		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, "Jane", s.Name)
	})

	t.Run("ContextDoneWhileReading", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		s := &struct {
			Name  string `ask:"any"`
			Email string `ask:"any"`
		}{}

		// The context is canceled while the value of First is entered, so Last is never asked.
		asker := &SpyAsker{
			AskCalls: []AskCall{
				{OutValue: "y"},
				{Hook: cancel, OutValue: "Jane"},
			},
		}

		err := Ask(ctx, s, asker)

		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, "Jane", s.Name)
		assert.Empty(t, s.Email)
	})

	t.Run("NilStructPointer", func(t *testing.T) {
		s := &pointerInfo{}

		err := Ask(context.Background(), s, &SpyAsker{})

		assert.NoError(t, err)
		assert.Equal(t, &pointerInfo{}, s)
	})

	t.Run("NonNilStructPointer", func(t *testing.T) {
		s := &pointerInfo{
			Contact: &contact{
				Address: &address{},
			},
		}

		asker := &SpyAsker{
			AskCalls: []AskCall{
				{OutValue: "Y"}, {OutValue: "jane@example.com"},
				{OutValue: "Y"}, {OutValue: "Toronto"},
			},
		}

		expectedContact := &contact{
			Email: "jane@example.com",
			Address: &address{
				City: "Toronto",
			},
		}

		err := Ask(context.Background(), s, asker)

		assert.NoError(t, err)
		assert.Equal(t, expectedContact, s.Contact)
	})
}

func TestIterateOnFields(t *testing.T) {
	t.Run("HandleFails", func(t *testing.T) {
		v := reflect.ValueOf(&rflct.Flags{}).Elem()

		err := iterateOnFields("", v, func(f fieldSpec) error {
			if f.Name == "Value.String" {
				return errors.New("handle error")
			}
			return nil
		})

		assert.EqualError(t, err, "handle error")
	})

	t.Run("HandleFails_StructPointer", func(t *testing.T) {
		v := reflect.ValueOf(&pointerInfo{
			Contact: &contact{},
		}).Elem()

		err := iterateOnFields("", v, func(f fieldSpec) error {
			if f.Name == "Contact.Email" {
				return errors.New("handle error")
			}
			return nil
		})

		assert.EqualError(t, err, "handle error")
	})

	t.Run("InvalidKind", func(t *testing.T) {
		v := reflect.ValueOf(&struct {
			Token string `ask:"secrte, access token"`
		}{}).Elem()

		err := iterateOnFields("", v, func(fieldSpec) error { return nil })

		assert.EqualError(t, err, `unknown kind "secrte" in ask tag of Token`)
	})

	t.Run("NestedStruct", func(t *testing.T) {
		v := reflect.ValueOf(&struct {
			Contact struct {
				Email   string `ask:"email"`
				Address struct {
					City string `ask:"any"`
				}
			}
		}{}).Elem()

		var names []string
		err := iterateOnFields("", v, func(f fieldSpec) error {
			names = append(names, f.Name)
			return nil
		})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Contact.Email", "Contact.Address.City"}, names)
	})

	t.Run("NestedStructPointer", func(t *testing.T) {
		v := reflect.ValueOf(&pointerInfo{
			Contact: &contact{
				Address: &address{},
			},
		}).Elem()

		var names []string
		err := iterateOnFields("", v, func(f fieldSpec) error {
			names = append(names, f.Name)
			return nil
		})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Contact.Email", "Contact.Address.City"}, names)
	})

	t.Run("DescriptionWithCommas", func(t *testing.T) {
		v := reflect.ValueOf(&struct {
			Hosts []string `ask:"any, list of hosts, e.g. foo.example.com, bar.example.com"`
		}{}).Elem()

		var desc string
		err := iterateOnFields("", v, func(f fieldSpec) error {
			desc = f.Description
			return nil
		})

		assert.NoError(t, err)
		assert.Equal(t, "list of hosts, e.g. foo.example.com, bar.example.com", desc)
	})

	t.Run("Success", func(t *testing.T) {
		names := []string{}
		kinds := []Kind{}
		descriptions := []string{}
		listSeps := []string{}

		vStruct, err := rflct.IsStructPtr(&rflct.Flags{})
		assert.NoError(t, err)

		expectedNames := []string{
			"Value.String",
			"Value.Bool",
			"Value.Int", "Value.Int8", "Value.Int16", "Value.Int32", "Value.Int64",
			"Value.Uint", "Value.Uint8", "Value.Uint16", "Value.Uint32", "Value.Uint64",
			"Value.Float32", "Value.Float64",
			"Value.Byte", "Value.Rune", "Value.Duration",
			"Value.URL", "Value.Regexp",
			"Pointer.String",
			"Pointer.Bool",
			"Pointer.Int", "Pointer.Int8", "Pointer.Int16", "Pointer.Int32", "Pointer.Int64",
			"Pointer.Uint", "Pointer.Uint8", "Pointer.Uint16", "Pointer.Uint32", "Pointer.Uint64",
			"Pointer.Float32", "Pointer.Float64",
			"Pointer.Byte", "Pointer.Rune", "Pointer.Duration",
			"Pointer.URL", "Pointer.Regexp",
			"Slice.String",
			"Slice.Bool",
			"Slice.Int", "Slice.Int8", "Slice.Int16", "Slice.Int32", "Slice.Int64",
			"Slice.Uint", "Slice.Uint8", "Slice.Uint16", "Slice.Uint32", "Slice.Uint64",
			"Slice.Float32", "Slice.Float64",
			"Slice.Byte", "Slice.Rune", "Slice.Duration",
			"Slice.URL", "Slice.Regexp",
		}

		expectedKinds := []Kind{
			KindEmail,
			KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny,
			KindAny, KindAny, KindAny,
			KindAny, KindAny,
			KindSecret,
			KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny,
			KindAny, KindAny, KindAny,
			KindAny, KindAny,
			KindAny,
			KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny, KindAny, KindAny, KindAny,
			KindAny, KindAny,
			KindAny, KindAny, KindAny,
			KindAny, KindAny,
		}

		expectedDescriptions := []string{
			"",
			"bool value",
			"int value", "int8 value", "int16 value", "int32 value", "int64 value",
			"uint value", "uint8 value", "uint16 value", "uint32 value", "uint64 value",
			"float32 value", "float64 value",
			"byte value", "rune value", "duration value",
			"url value", "regexp value",
			"",
			"bool pointer",
			"int pointer", "int8 pointer", "int16 pointer", "int32 pointer", "int64 pointer",
			"uint pointer", "uint8 pointer", "uint16 pointer", "uint32 pointer", "uint64 pointer",
			"float32 pointer", "float64 pointer",
			"byte pointer", "rune pointer", "duration pointer",
			"url pointer", "regexp pointer",
			"string slice",
			"bool slice",
			"int slice", "int8 slice", "int16 slice", "int32 slice", "int64 slice",
			"uint slice", "uint8 slice", "uint16 slice", "uint32 slice", "uint64 slice",
			"float32 slice", "float64 slice",
			"byte slice", "rune slice", "duration slice",
			"url slice", "regexp slice",
		}

		expectedListSeps := []string{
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
		}

		err = iterateOnFields("", vStruct, func(f fieldSpec) error {
			names = append(names, f.Name)
			kinds = append(kinds, f.Kind)
			descriptions = append(descriptions, f.Description)
			listSeps = append(listSeps, f.Sep)
			return nil
		})

		assert.NoError(t, err)
		assert.Equal(t, expectedNames, names)
		assert.Equal(t, expectedKinds, kinds)
		assert.Equal(t, expectedDescriptions, descriptions)
		assert.Equal(t, expectedListSeps, listSeps)
	})
}

func TestIsKindSupported(t *testing.T) {
	tests := []struct {
		name         string
		kind         string
		expectedBool bool
	}{
		{
			name:         "Any",
			kind:         "any",
			expectedBool: true,
		},
		{
			name:         "Email",
			kind:         "email",
			expectedBool: true,
		},
		{
			name:         "Secret",
			kind:         "secret",
			expectedBool: true,
		},
		{
			name:         "Unsupported",
			kind:         "unsupported",
			expectedBool: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedBool, isKindSupported(tc.kind))
		})
	}
}

func TestAskForField(t *testing.T) {
	id := 69
	token := "secret"
	email := "jane@example.com"

	tests := []struct {
		name          string
		ctx           context.Context
		f             fieldSpec
		asker         Asker
		expectedError string
		expectedValue any
	}{
		{
			name: "Ask_ConfirmFails",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&id).Elem(),
				Name:        "ID",
				Kind:        KindAny,
				Description: "Your id",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutError: errors.New("io error")},
				},
			},
			expectedError: "io error",
		},
		{
			name: "Ask_ConfirmNo",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&id).Elem(),
				Name:        "ID",
				Kind:        KindAny,
				Description: "Your id",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "n"},
				},
			},
			expectedValue: nil,
		},
		{
			name: "Ask_InputFails",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&id).Elem(),
				Name:        "ID",
				Kind:        KindAny,
				Description: "Your id",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutError: errors.New("io error")},
				},
			},
			expectedError: "io error",
		},
		{
			name: "AskSecret_InputFails",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&token).Elem(),
				Name:        "Token",
				Kind:        KindSecret,
				Description: "Your access token",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
				},
				AskSecretCalls: []AskSecretCall{
					{OutError: errors.New("io error")},
				},
			},
			expectedError: "io error",
		},
		{
			name: "SetValueFails",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&id).Elem(),
				Name:        "ID",
				Kind:        KindAny,
				Description: "Your id",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutValue: "invalid_integer"},
				},
			},
			expectedError: `invalid value entered for ID: strconv.ParseInt: parsing "invalid_integer": invalid syntax`,
		},
		{
			name: "InvalidEmail",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&email).Elem(),
				Name:        "Email",
				Kind:        KindEmail,
				Description: "Your email address",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutValue: "invalid_email"},
				},
			},
			expectedError: "invalid email address entered for Email: mail: missing '@' or angle-addr",
			expectedValue: "jane@example.com",
		},
		{
			name: "InvalidEmail_DisplayName",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&email).Elem(),
				Name:        "Email",
				Kind:        KindEmail,
				Description: "Your email address",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutValue: "John <john@example.com>"},
				},
			},
			expectedError: "invalid email address entered for Email: enter the address only, without a name or angle brackets",
			expectedValue: "jane@example.com",
		},
		{
			name: "Success_Email",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&email).Elem(),
				Name:        "Email",
				Kind:        KindEmail,
				Description: "Your email address",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutValue: "jane@example.com"},
				},
			},
			expectedValue: "jane@example.com",
		},
		{
			name: "Success_ClearValue",
			ctx:  context.Background(),
			f: fieldSpec{
				Value:       reflect.ValueOf(&email).Elem(),
				Name:        "Email",
				Kind:        KindEmail,
				Description: "Your email address",
				Sep:         ",",
			},
			asker: &SpyAsker{
				AskCalls: []AskCall{
					{OutValue: "Y"},
					{OutValue: ""},
				},
			},
			expectedValue: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := askForField(tc.ctx, tc.f, tc.asker)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			if tc.expectedValue != nil {
				assert.Equal(t, tc.expectedValue, tc.f.Value.Interface())
			}
		})
	}
}

func TestTrimValue(t *testing.T) {
	tests := []struct {
		name     string
		val      string
		sep      string
		kind     reflect.Kind
		expected string
	}{
		{"Empty", "", ",", reflect.String, ""},
		{"OnlySpaces", " \t ", ",", reflect.String, ""},
		{"SurroundingSpaces", "  Jane Doe  ", ",", reflect.String, "Jane Doe"},
		{"NonSliceKeepsInnerSpaces", " a , b ", ",", reflect.String, "a , b"},
		{"SliceEmpty", "  ", ",", reflect.Slice, ""},
		{"SliceElements", " 8080 , 8443 ", ",", reflect.Slice, "8080,8443"},
		{"SliceCustomSep", "a.com ; b.com", ";", reflect.Slice, "a.com;b.com"},
		{"SliceSingleElement", " 8080 ", ",", reflect.Slice, "8080"},
		{"SliceEmptyElement", "a, ,b", ",", reflect.Slice, "a,,b"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, trimValue(tc.val, tc.sep, tc.kind))
		})
	}
}

func TestValidateEmail(t *testing.T) {
	const addressOnly = "enter the address only, without a name or angle brackets"

	tests := []struct {
		name          string
		val           string
		expectedError string
	}{
		{"Valid", "jane@example.com", ""},
		{"ValidWithSubdomainAndPlus", "jane+news@mail.example.com", ""},
		{"Empty", "", "mail: no address"},
		{"MissingAt", "jane", "mail: missing '@' or angle-addr"},
		{"MissingDomain", "jane@", "mail: missing '@' or angle-addr"},
		{"DisplayName", "Jane <jane@example.com>", addressOnly},
		{"AngleBrackets", "<jane@example.com>", addressOnly},
		{"Comment", "jane@example.com (Jane)", addressOnly},
		{"SurroundingSpaces", " jane@example.com ", addressOnly},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateEmail(tc.val)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}
		})
	}
}

func TestFormatValue(t *testing.T) {
	u, _ := url.Parse("https://example.com/path")
	re := regexp.MustCompilePOSIX("[:digit:]")

	tests := []struct {
		name     string
		value    any
		sep      string
		expected string
	}{
		{"String", "jane", ",", "jane"},
		{"Duration", time.Minute, ",", "1m0s"},
		{"URL", *u, ",", "https://example.com/path"},
		{"Regexp", *re, ",", "[:digit:]"},
		{"StringPointer", ptr.String("jane"), ",", "jane"},
		{"IntPointer", ptr.Int(69), ",", "69"},
		{"URLPointer", u, ",", "https://example.com/path"},
		{"NilPointer", (*int)(nil), ",", ""},
		{"IntSlice", []int{1, 2}, ";", "1;2"},
		{"URLSlice", []url.URL{*u, *u}, ",", "https://example.com/path,https://example.com/path"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := reflect.New(reflect.TypeOf(tc.value)).Elem()
			v.Set(reflect.ValueOf(tc.value))

			assert.Equal(t, tc.expected, formatValue(v, tc.sep))
		})
	}
}

type (
	pointerInfo struct {
		Contact *contact
	}

	contact struct {
		Email   string `ask:"email"`
		Address *address
	}

	address struct {
		City string `ask:"any"`
	}
)

type (
	AskCall struct {
		InContext context.Context
		InPrompt  string
		Hook      func()
		OutValue  string
		OutError  error
	}

	AskSecretCall struct {
		InContext context.Context
		InPrompt  string
		OutValue  string
		OutError  error
	}

	SpyAsker struct {
		AskIndex int
		AskCalls []AskCall

		AskSecretIndex int
		AskSecretCalls []AskSecretCall
	}
)

func (s *SpyAsker) Output(message string) {
	// no-op
}

func (s *SpyAsker) Ask(ctx context.Context, prompt string) (string, error) {
	if s.AskIndex >= len(s.AskCalls) {
		panic("Ask called more times than expected")
	}

	i := s.AskIndex
	s.AskIndex++

	s.AskCalls[i].InContext = ctx
	s.AskCalls[i].InPrompt = prompt

	if s.AskCalls[i].Hook != nil {
		s.AskCalls[i].Hook()
	}

	return s.AskCalls[i].OutValue, s.AskCalls[i].OutError
}

func (s *SpyAsker) AskSecret(ctx context.Context, prompt string) (string, error) {
	if s.AskSecretIndex >= len(s.AskSecretCalls) {
		panic("AskSecret called more times than expected")
	}

	i := s.AskSecretIndex
	s.AskSecretIndex++

	s.AskSecretCalls[i].InContext = ctx
	s.AskSecretCalls[i].InPrompt = prompt

	return s.AskSecretCalls[i].OutValue, s.AskSecretCalls[i].OutError
}
