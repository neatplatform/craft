// Package askit provides utilities for prompting and collecting user input in command-line applications.
//
// Annotate struct fields with the ask struct tag and pass a pointer to the struct to [Ask].
// Each tagged field is presented to the user, who can choose to enter a new value for it.
// Ask takes a [context.Context], and stops when it is done, even while waiting for the user's input.
//
// # The ask Tag
//
// The ask tag has the following format:
//
//	`ask:"<kind>, <description>"`
//
// The tag is read as follows:
//
//   - The kind is case-sensitive and must not have surrounding whitespace.
//     An unrecognized kind is treated as error.
//   - The description is optional and is separated from the kind by the first comma.
//     It may contain commas itself, and it is shown in the prompt to tell the user what to enter.
//   - Fields without an ask tag, or with an empty one, are skipped.
//     Unexported fields and fields of unsupported types are skipped too.
//
// The kind is one of the following values:
//
//   - any: Accepts any input. The value is parsed according to the field type.
//   - email: The input must be a valid email address as defined by RFC 5322.
//     Only the address itself is accepted; forms with a display name or angle brackets are rejected.
//     Use it with string fields only.
//   - secret: The input is not echoed when reading from a terminal,
//     and the current value of the field is shown masked as *******.
//
// # The sep Tag
//
// The sep tag sets the separator used for splitting the input into the elements of a slice field.
// It defaults to a comma and has no effect on non-slice fields.
// Spaces around each element are removed.
//
//	Hosts []string `ask:"any, list of hosts" sep:";"`
//
// # Nested Structs
//
// Nested struct fields do not need a tag. Their fields are walked recursively at any depth,
// and each one is shown to the user with the names of its parent structs joined by dots.
//
// Pointers to nested structs are walked the same way if they are not nil.
// Nil pointers are skipped, so allocate the struct beforehand for its fields to be asked.
package askit

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"reflect"
	"strings"

	"github.com/neatplatform/craft/internal/rflct"
)

const (
	askTag = "ask"
	sepTag = "sep"
)

// Kind determines the kind of an input.
// It is the first value of the ask struct tag.
type Kind string

const (
	// KindAny denotes any kind of input.
	// The input is parsed according to the field type with no extra validation.
	KindAny Kind = "any"

	// KindEmail denotes an email address input.
	// The input is validated with [net/mail.ParseAddress],
	// and must be the address only, without a display name or angle brackets.
	KindEmail Kind = "email"

	// KindSecret denotes a secret input (password, token, etc.).
	// The input is not echoed when reading from a terminal, and the current value is never printed.
	KindSecret Kind = "secret"
)

// Ask prompts the user for the fields of the struct that s points to and sets the values entered.
// Only fields with an ask struct tag are prompted for. See the package documentation for the tag format.
//
// For each field, the current value is shown if it is not the zero value,
// and the user is asked whether to enter a new one.
// Only an answer starting with Y or y is a yes;
// any other answer, including an empty one, keeps the current value.
//
// Spaces around an entered value, and around each element of a slice, are removed.
// Secrets are kept as entered. An empty value clears the field by setting it to its zero value.
//
// The tags are checked before the user is asked anything,
// so an invalid tag never leaves the struct partially filled in.
// A field is only changed once the value entered for it is valid.
//
// Ask stops when ctx is done  and returns ctx.Err().
// Fields already set keep their new values.
//
// Ask returns an error if s is not a pointer to a struct, if an ask tag has an unknown kind,
// if reading from asker fails, or if an entered value is invalid for its field.
// An error for an invalid value wraps the underlying error, which can be inspected with [errors.As].
func Ask(ctx context.Context, s any, asker Asker) error {
	v, err := rflct.IsStructPtr(s)
	if err != nil {
		return err
	}

	// Check all tags first.
	if err := iterateOnFields("", v, func(fieldSpec) error { return nil }); err != nil {
		return err
	}

	return iterateOnFields("", v, func(f fieldSpec) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return askForField(ctx, f, asker)
	})
}

type fieldSpec struct {
	Value       reflect.Value
	Name        string
	Kind        Kind
	Description string
	Sep         string
}

func iterateOnFields(prefix string, vStruct reflect.Value, handle func(fieldSpec) error) error {
	// Iterate over struct fields
	for i := 0; i < vStruct.NumField(); i++ {
		v := vStruct.Field(i)        // reflect.Value       --> vField.Kind(), vField.Type().Name(), vField.Type().Kind(), vField.Interface()
		t := v.Type()                // reflect.Type        --> t.Kind(), t.PkgPath(), t.Name(), t.NumField()
		f := vStruct.Type().Field(i) // reflect.StructField --> f.Name, f.Type.Name(), f.Type.Kind(), f.Tag.Get(tag)

		// The full name joins the names of the parent structs with dots.
		name := f.Name
		if prefix != "" {
			name = prefix + "." + name
		}

		// Recursively, iterate on nested structs.
		if rflct.IsNestedStruct(t) {
			if err := iterateOnFields(name, v, handle); err != nil {
				return err
			}
			continue
		}

		// Recursively, iterate on non-nil pointers to nested structs.
		if rflct.IsNestedStructPtr(t) {
			if !v.IsNil() {
				if err := iterateOnFields(name, v.Elem(), handle); err != nil {
					return err
				}
			}
			continue
		}

		// Skip unexported and unsupported fields
		if !v.CanSet() || !rflct.IsTypeSupported(t) {
			continue
		}

		// `ask:"..."`
		val := f.Tag.Get(askTag)
		if val == "" {
			continue
		}

		// The kind ends at the first comma; the rest is the description.
		kind, desc, _ := strings.Cut(val, ",")
		if !isKindSupported(kind) {
			return fmt.Errorf("unknown kind %q in ask tag of %s", kind, name)
		}

		// `sep:"..."`
		sep := f.Tag.Get(sepTag)
		if sep == "" {
			sep = ","
		}

		fi := fieldSpec{
			Value:       v,
			Name:        name,
			Kind:        Kind(kind),
			Description: strings.TrimSpace(desc),
			Sep:         sep,
		}

		if err := handle(fi); err != nil {
			return err
		}
	}

	return nil
}

func isKindSupported(kind string) bool {
	switch Kind(kind) {
	case KindAny, KindEmail, KindSecret:
		return true
	default:
		return false
	}
}

func askForField(ctx context.Context, f fieldSpec, asker Asker) error {
	asker.Output(f.Name)

	if !f.Value.IsZero() {
		if f.Kind == KindSecret {
			asker.Output("  • Current value: *******")
		} else {
			asker.Output(fmt.Sprintf("  • Current value: %s", formatValue(f.Value, f.Sep)))
		}
	}

	ans, err := asker.Ask(ctx, "  • Would you like to enter a value [y/N]?")
	if err != nil {
		return err
	}

	if ans == "" || strings.ToUpper(ans[:1]) != "Y" {
		return nil
	}

	// Create the user prompt
	var prompt string
	if f.Description == "" {
		prompt = "  • Enter a new value:"
	} else {
		prompt = fmt.Sprintf("  • Enter a new value (%s):", f.Description)
	}

	// Determine which ask function to use
	askFunc := asker.Ask
	if f.Kind == KindSecret {
		askFunc = asker.AskSecret
	}

	val, err := askFunc(ctx, prompt)
	if err != nil {
		return err
	}

	// Secrets are kept as entered, since spaces may be part of them.
	if f.Kind != KindSecret {
		val = trimValue(val, f.Sep, f.Value.Kind())
	}

	// An empty value clears the field.
	if val == "" {
		f.Value.Set(reflect.Zero(f.Value.Type()))
		return nil
	}

	// Validate before setting, so an invalid value never reaches the field.
	switch f.Kind {
	case KindEmail:
		if err := validateEmail(val); err != nil {
			return fmt.Errorf("invalid email address entered for %s: %w", f.Name, err)
		}
	}

	if _, err := rflct.SetValue(f.Value, f.Sep, val); err != nil {
		return fmt.Errorf("invalid value entered for %s: %w", f.Name, err)
	}

	return nil
}

// trimValue removes the spaces around an entered value.
// For a slice field, it also removes the spaces around each element.
func trimValue(val, sep string, kind reflect.Kind) string {
	val = strings.TrimSpace(val)

	if kind == reflect.Slice && val != "" {
		elems := strings.Split(val, sep)
		for i, e := range elems {
			elems[i] = strings.TrimSpace(e)
		}
		val = strings.Join(elems, sep)
	}

	return val
}

// validateEmail checks that val is an email address on its own.
func validateEmail(val string) error {
	addr, err := mail.ParseAddress(val)
	if err != nil {
		return err
	}

	// ParseAddress also accepts "Jane <jane@example.com>" and returns only the address.
	// Reject anything other than a bare address.
	if addr.Address != val {
		return errors.New("enter the address only, without a name or angle brackets")
	}

	return nil
}

// formatValue formats the value of a field the same way the user would enter it.
// Pointers are followed, and the elements of a slice are joined with sep.
func formatValue(v reflect.Value, sep string) string {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return ""
		}
		return formatValue(v.Elem(), sep)

	case reflect.Slice:
		vals := make([]string, v.Len())
		for i := range vals {
			vals[i] = formatValue(v.Index(i), sep)
		}
		return strings.Join(vals, sep)
	}

	// url.URL and regexp.Regexp implement fmt.Stringer only with a pointer receiver.
	if v.CanAddr() {
		if s, ok := v.Addr().Interface().(fmt.Stringer); ok {
			return s.String()
		}
	}

	return fmt.Sprint(v.Interface())
}
