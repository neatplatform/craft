// Package askit provides utilities for prompting and collecting user input in command-line applications.
//
// Annotate struct fields with the ask struct tag and pass a pointer to the struct to [Ask].
// Each tagged field is presented to the user, who can choose to enter a new value for it.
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
//     An unrecognized kind is treated as any.
//   - The description is optional and is separated from the kind by a comma.
//     It is shown in the prompt to tell the user what to enter.
//   - Fields without an ask tag, or with an empty one, are skipped.
//     Unexported fields and fields of unsupported types are skipped too.
//
// The kind is one of the following values:
//
//   - any: Accepts any input. The value is parsed according to the field type.
//   - email: The input must be a valid email address as defined by RFC 5322 (see [net/mail.ParseAddress]).
//     Use it with string fields only.
//   - secret: The input is not echoed when reading from a terminal,
//     and the current value of the field is shown masked as *******.
//
// # The sep Tag
//
// The sep tag sets the separator used for splitting the input into the elements of a slice field.
// It defaults to a comma and has no effect on non-slice fields.
//
//	Hosts []string `ask:"any, list of hosts" sep:";"`
//
// # Nested Structs
//
// Nested struct fields do not need a tag. Their fields are walked recursively,
// and each one is shown to the user with the name of its parent struct, such as Contact.Email.
package askit

import (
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
	// The input is validated with [net/mail.ParseAddress].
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
// Ask returns an error if s is not a pointer to a struct,
// if reading from asker fails, or if an entered value is invalid for its field.
func Ask(s any, asker Asker) error {
	v, err := rflct.IsStructPtr(s)
	if err != nil {
		return err
	}

	return iterateOnFields("", v, func(f fieldSpec) error {
		return askForField(f, asker)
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

		// Recursively, iterate on nested structs
		if rflct.IsNestedStruct(t) {
			newPrefix := prefix + f.Name
			if err := iterateOnFields(newPrefix, v, handle); err != nil {
				return err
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
		subs := strings.Split(val, ",")

		// `sep:"..."`
		sep := f.Tag.Get(sepTag)
		if sep == "" {
			sep = ","
		}

		name := f.Name
		if prefix != "" {
			name = prefix + "." + name
		}

		fi := fieldSpec{
			Value: v,
			Name:  name,
			Sep:   sep,
		}

		if isKindSupported(subs[0]) {
			fi.Kind = Kind(subs[0])
		}

		if len(subs) > 1 {
			fi.Description = strings.TrimSpace(subs[1])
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

func askForField(f fieldSpec, asker Asker) error {
	// Print in bold style
	asker.Output(fmt.Sprintf("\033[1m%s\033[0m", f.Name))

	if !f.Value.IsZero() {
		if f.Kind == KindSecret {
			asker.Output("  • Current value: *******")
		} else {
			asker.Output(fmt.Sprintf("  • Current value: %v", f.Value.Interface()))
		}
	}

	ans, err := asker.Ask("  • Would you like to enter a value [Y]?")
	if err != nil {
		return err
	}

	if ans == "" || strings.ToUpper(ans[:1]) != "Y" {
		return nil
	}

	// Create the user prompt
	var prompt string
	if f.Description == "" {
		prompt = "  Enter a new value:"
	} else {
		prompt = fmt.Sprintf("  • Enter a new value (%s):", f.Description)
	}

	// Determine which ask function to use
	askFunc := asker.Ask
	if f.Kind == KindSecret {
		askFunc = asker.AskSecret
	}

	val, err := askFunc(prompt)
	if err != nil {
		return err
	}

	if _, err := rflct.SetValue(f.Value, f.Sep, val); err != nil {
		return fmt.Errorf("invalid value entered for %s: %s", f.Name, err)
	}

	switch f.Kind {
	case KindEmail:
		if _, err := mail.ParseAddress(val); err != nil {
			return fmt.Errorf("invalid email address entered for %s: %s", f.Name, err)
		}
	}

	return nil
}
