[![Go Doc][godoc-image]][godoc-url]

# flagit

This package lets you declaratively read command-line flags into Go structs using struct tags.
Annotate your Go struct fields with `flag` tags, then call `Parse` or `Register`
and get back a fully populated struct, including nested structs, pointers, and slices.

## Quick Start

```go
package main

import (
  "fmt"
  "net/url"
  "time"

  "github.com/neatplatform/craft/flagit"
)

// Spec is a struct for mapping its fields to command-line flags.
type Spec struct {
  // Flag fields
  Verbose bool `flag:"verbose"`

  // Nested fields
  Options struct {
    Port     uint16 `flag:"port"`
    LogLevel string `flag:"log-level"`
  }

  // Nested fields with prefix
  Config struct {
    Timeout   time.Duration `flag:"timeout"`
    Endpoints []url.URL     `flag:"endpoints"`
  } `flag:"config-"`
}

func main() {
  spec := new(Spec)
  if err := flagit.Parse(spec, false); err != nil {
    panic(err)
  }

  fmt.Printf("%+v\n", spec)
}
```

```
$ go run main.go \
    -verbose \
    -port 8080 \
    -log-level=debug \
    -config-timeout 30s \
    -config-endpoints http://foo.example.com,http://bar.example.com
```

## Parse vs. Register

There are two ways to read the flags:

  - `Parse` reads the flags directly from `os.Args`, without the standard `flag` package.
    Unknown flags are ignored, so it works alongside other ways of reading arguments.
  - `Register` defines the flags on a `flag.FlagSet`, so they are parsed when `fs.Parse` is called.
    You get the standard `-help` output, with the description, data type, and default value of each flag.

```go
flags := new(Flags)

fs := flag.NewFlagSet("app", flag.ContinueOnError)
if err := flagit.Register(fs, flags, false); err != nil {
  panic(err)
}

if err := fs.Parse(os.Args[1:]); err != nil {
  panic(err)
}
```

  - The current values of the struct fields are used as the defaults of the flags.
  - If `continueOnError` is `true`, fields with invalid flag names or values are skipped.
  - `Parse` accepts `-flag` or `--flag`, with the value after `=` or as the next argument.
  - `Register` follows the syntax of the standard [`flag`](https://pkg.go.dev/flag) package.

## Struct Tags

### `flag`

The `flag` tag marks a field to be read from a command-line flag. It has the following format:

    flag:"<name>,<description>"

The tag is read as follows:

  - The **name** is the flag name without leading dashes.
    It must start with a letter, end with a letter or a digit,
    and contain only letters, digits, hyphens (`-`), and dots (`.`).
  - The **description** is optional and is separated from the name by the first comma.
    Everything after that comma, including any further commas, is the description.
    It is shown in the usage message of flags defined by `Register`.
  - Fields without a `flag` tag, or with an empty one, are skipped.
    Unexported fields and fields of unsupported types are skipped too.

### `sep`

The `sep` tag sets the separator used for splitting a flag value into the elements of a slice field.
It defaults to a comma (`,`) and has no effect on non-slice fields.

```go
type Spec struct {
  Ports []int    `flag:"ports"`          // -ports 8080,8443
  Hosts []string `flag:"hosts" sep:";"`  // -hosts "foo.example.com;bar.example.com"
}
```

## Nested Structs

Nested struct fields do not need a tag, and their fields are walked recursively.

A `flag` tag on a nested struct field is a **prefix**, added as is to the names of all flags inside it.
Prefixes of nested structs at different depths are joined together.

```go
type Spec struct {
  Config struct {
    Timeout time.Duration `flag:"timeout"` // -config-timeout

    DB struct {
      Host string `flag:"host"` // -config-db.host
    } `flag:"db."`
  } `flag:"config-"`
}
```

Pointers to nested structs are walked the same way if they are not nil.
Nil pointers are skipped, so allocate the struct beforehand for its flags to be defined or set.

## Supported Types

  - `string`, `*string`, `[]string`
  - `bool`, `*bool`, `[]bool`
  - `int`, `int8`, `int16`, `int32`, `int64`
  - `*int`, `*int8`, `*int16`, `*int32`, `*int64`
  - `[]int`, `[]int8`, `[]int16`, `[]int32`, `[]int64`
  - `uint`, `uint8`, `uint16`, `uint32`, `uint64`
  - `*uint`, `*uint8`, `*uint16`, `*uint32`, `*uint64`
  - `[]uint`, `[]uint8`, `[]uint16`, `[]uint32`, `[]uint64`
  - `float32`, `float64`
  - `*float32`, `*float64`
  - `[]float32`, `[]float64`
  - `byte`, `*byte`, `[]byte`
  - `rune`, `*rune`, `[]rune`
  - `url.URL`, `*url.URL`, `[]url.URL`
  - `time.Duration`, `*time.Duration`, `[]time.Duration`
  - `regexp.Regexp`, `*regexp.Regexp`, `[]regexp.Regexp`

Nested structs are supported at any depth.

Regular expressions use [POSIX Basic Regular Expression](https://en.wikibooks.org/wiki/Regular_Expressions/POSIX_Basic_Regular_Expressions) syntax.


[godoc-url]: https://pkg.go.dev/github.com/neatplatform/craft/flagit
[godoc-image]: https://pkg.go.dev/badge/github.com/neatplatform/craft/flagit
