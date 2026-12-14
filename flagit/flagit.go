// Package flagit provides utilities for setting struct fields from command-line flags.
//
// Annotate struct fields with the flag struct tag and pass a pointer to the struct to [Parse] or [Register].
// [Parse] reads the flags directly from [os.Args]. [Register] defines the flags on a [flag.FlagSet],
// so they are parsed along with any other flags when [flag.FlagSet.Parse] is called.
//
// # The flag Tag
//
// The flag tag has the following format:
//
//	`flag:"<name>,<description>"`
//
// The tag is read as follows:
//
//   - The name is the flag name without leading dashes.
//     It must start with a letter, end with a letter or a digit,
//     and contain only letters, digits, hyphens, and dots.
//   - The description is optional and is separated from the name by the first comma.
//     Everything after that comma, including any further commas, is the description.
//     It is shown in the usage message of flags defined by [Register].
//   - Fields without a flag tag, or with an empty one, are skipped.
//     Unexported fields and fields of unsupported types are skipped too.
//
// # The sep Tag
//
// The sep tag sets the separator used for splitting a flag value into the elements of a slice field.
// It defaults to a comma and has no effect on non-slice fields.
//
//	Hosts []string `flag:"hosts" sep:";"`
//
// # Nested Structs
//
// Nested struct fields do not need a tag, and their fields are walked recursively.
// A flag tag on a nested struct field is a prefix, added as is to the names of all flags inside it.
// Prefixes of nested structs at different depths are joined together.
//
//	Config struct {
//		Timeout time.Duration `flag:"timeout"` // flag name: config.timeout
//	} `flag:"config."`
//
// Pointers to nested structs are walked the same way if they are not nil.
// Nil pointers are skipped, so allocate the struct beforehand for its flags to be defined or set.
//
// # Supported Types
//
// Fields can be of type string, bool, any integer or floating-point type,
// [net/url.URL], [time.Duration], or [regexp.Regexp], or a pointer to or a slice of any of them.
// Regular expressions use POSIX Basic Regular Expression syntax.
package flagit

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"

	"github.com/neatplatform/craft/internal/rflct"
)

const (
	flagTag = "flag"
	sepTag  = "sep"
)

var (
	stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	flagNameRE   = regexp.MustCompile(`^[A-Za-z]([0-9A-Za-z-.]*[0-9A-Za-z])?$`)
	flagArgRE    = regexp.MustCompile("^-{1,2}[A-Za-z]([0-9A-Za-z-.]*[0-9A-Za-z])?")
)

// flagValue implements the flag.Value interface.
type flagValue struct {
	continueOnError bool
	value           reflect.Value
	sep             string
}

// String is called for getting and printing the default value.
// Default value is already included in the usage string.
func (v flagValue) String() string {
	return ""
}

func (v flagValue) Set(val string) error {
	if _, err := rflct.SetValue(v.value, v.sep, val); err != nil {
		if v.continueOnError {
			return nil
		}
		return err
	}

	return nil
}

// Register defines a flag on fs for each field of the struct that s points to.
// Only fields with a flag struct tag are defined. See the package documentation for the tag format.
//
// The current values of the fields are the default values of the flags.
// When [flag.FlagSet.Parse] is called, the flag values are parsed according to the field types.
// The usage message of each flag shows its description, type, default, and other applicable information.
//
// Register returns an error if s is not a pointer to a struct,
// if a flag name is invalid, or if a flag with the same name is already defined on fs.
//
// If continueOnError is true, Register skips such fields instead of returning an error.
func Register(fs *flag.FlagSet, s any, continueOnError bool) error {
	v, err := rflct.IsStructPtr(s)
	if err != nil {
		return err
	}

	return iterateOnFields("", v, continueOnError, func(f fieldInfo) error {
		if fs.Lookup(f.flag) != nil {
			if continueOnError {
				return nil
			}
			return fmt.Errorf("flag already registered: %s", f.flag)
		}

		// Create usage string
		var usage string

		if f.help != "" {
			usage = f.help + "\n"
		}

		usage += fmt.Sprintf("%-15s %s\n%-15s %s",
			"data type:", f.value.Type(),
			"default value:", formatValue(f.value),
		)

		if f.value.Kind() == reflect.Slice {
			usage += fmt.Sprintf("\n%-15s %s", "separator:", f.sep)
		}

		// Register the flag
		switch f.value.Kind() {
		case reflect.Bool:
			// f.value.CanAddr() expected to be true
			// f.value.Addr().Interface().(*bool) expected to be ok
			ptr := f.value.Addr().Interface().(*bool)
			fs.BoolVar(ptr, f.flag, f.value.Bool(), usage)
		default:
			fv := &flagValue{continueOnError, f.value, f.sep}
			fs.Var(fv, f.flag, usage)
		}

		return nil
	})
}

// Parse sets the fields of the struct that s points to from the command-line arguments in [os.Args].
// Only fields with a flag struct tag are set. See the package documentation for the tag format.
//
// Parse does not use the standard flag package.
// A flag can have one or two dashes, with its value after an equals sign or in the next argument:
//
//	-name=value  --name=value  -name value  --name value
//
// A flag with no value, such as -verbose, is read as true.
// The next argument is read as the value of a flag unless it starts with a dash and a letter.
// Unknown flags are ignored, and fields whose flags are missing are left unchanged.
//
// Parse returns an error if s is not a pointer to a struct,
// if a flag name is invalid, or if a value cannot be parsed for its field.
//
// If continueOnError is true, Parse skips such fields instead of returning an error.
func Parse(s any, continueOnError bool) error {
	v, err := rflct.IsStructPtr(s)
	if err != nil {
		return err
	}

	return iterateOnFields("", v, continueOnError, func(f fieldInfo) error {
		if val := getFlagValue(f.flag); val != "" {
			if _, err := rflct.SetValue(f.value, f.sep, val); err != nil {
				if continueOnError {
					return nil
				}
				return err
			}
		}

		return nil
	})
}

type fieldInfo struct {
	value reflect.Value
	name  string
	flag  string
	help  string
	sep   string
}

func iterateOnFields(prefix string, vStruct reflect.Value, continueOnError bool, handle func(fieldInfo) error) error {
	// Iterate over struct fields
	for i := 0; i < vStruct.NumField(); i++ {
		v := vStruct.Field(i)        // reflect.Value       --> vField.Kind(), vField.Type().Name(), vField.Type().Kind(), vField.Interface()
		t := v.Type()                // reflect.Type        --> t.Kind(), t.PkgPath(), t.Name(), t.NumField()
		f := vStruct.Type().Field(i) // reflect.StructField --> f.Name, f.Type.Name(), f.Type.Kind(), f.Tag.Get(tag)

		// Recursively, iterate on nested structs.
		// Nested structs do not need to have the `flag` tag and can be not settable.
		if rflct.IsNestedStruct(t) {
			newPrefix := prefix + f.Tag.Get(flagTag)
			if err := iterateOnFields(newPrefix, v, continueOnError, handle); err != nil {
				return err
			}
			continue
		}

		// Recursively, iterate on non-nil pointers to nested structs.
		if rflct.IsNestedStructPtr(t) {
			if !v.IsNil() {
				newPrefix := prefix + f.Tag.Get(flagTag)
				if err := iterateOnFields(newPrefix, v.Elem(), continueOnError, handle); err != nil {
					return err
				}
			}
			continue
		}

		// Skip unexported and unsupported fields
		if !v.CanSet() || !rflct.IsTypeSupported(t) {
			continue
		}

		// `flag:"..."`
		val := f.Tag.Get(flagTag)
		if val == "" {
			continue
		}

		// Only the first comma separates the name from the description.
		flagName, flagHelp, _ := strings.Cut(val, ",")

		// Apply prefix
		flagName = prefix + flagName

		// Sanitize the flag name
		if !flagNameRE.MatchString(flagName) {
			if continueOnError {
				continue
			}
			return fmt.Errorf("invalid flag name: %s", flagName)
		}

		// `sep:"..."`
		sep := f.Tag.Get(sepTag)
		if sep == "" {
			sep = ","
		}

		fi := fieldInfo{
			value: v,
			name:  f.Name,
			flag:  flagName,
			help:  flagHelp,
			sep:   sep,
		}

		if err := handle(fi); err != nil {
			return err
		}
	}

	return nil
}

func getFlagValue(flag string) string {
	flagRegex := regexp.MustCompile("-{1,2}" + flag)

	for i, arg := range os.Args {
		if flagRegex.MatchString(arg) {
			if s := strings.Index(arg, "="); s > 0 {
				return arg[s+1:]
			}

			if i+1 < len(os.Args) {
				if val := os.Args[i+1]; !flagArgRE.MatchString(val) {
					return val
				}
			}

			// For boolean flags
			return "true"
		}
	}

	return ""
}

// formatValue returns a human-readable representation of v.
func formatValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return "<nil>"
		}
		return formatValue(v.Elem())

	case reflect.Slice:
		elems := make([]string, v.Len())
		for i := range elems {
			elems[i] = formatValue(v.Index(i))
		}
		return "[" + strings.Join(elems, " ") + "]"
	}

	// Use String() if the value type implements fmt.Stringer.
	if v.Type().Implements(stringerType) {
		return v.Interface().(fmt.Stringer).String()
	}

	// Use String() if only the pointer type implements fmt.Stringer.
	if reflect.PointerTo(v.Type()).Implements(stringerType) {
		var p reflect.Value
		if v.CanAddr() {
			p = v.Addr()
		} else {
			p = reflect.New(v.Type())
			p.Elem().Set(v)
		}
		return p.Interface().(fmt.Stringer).String()
	}

	return fmt.Sprint(v.Interface())
}
