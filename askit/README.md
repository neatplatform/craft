[![Go Doc][godoc-image]][godoc-url]

# askit

This package lets you declaratively prompt users for input using struct tags.
Annotate your Go struct fields with `ask` tags, then hand the struct to an `Asker`
which reads values from *stdin* and get back a fully populated struct.

## Quick Start

```go
package main

import (
  "context"
  "fmt"
  "os"

  "github.com/neatplatform/craft/askit"
)

func main() {
  asker := askit.NewTerminalAsker()

  info := struct {
    Name  string `ask:"any, your full name"`
    Email string `ask:"email, your email address"`
    Token string `ask:"secret, your access token"`
  }{
    Name: "Jane Doe",
  }

  if err := askit.Ask(context.Background(), &info, asker); err != nil {
    panic(err)
  }

  fmt.Printf("%+v\n", info)
}
```

## Struct Tags

### `ask`

The `ask` tag marks a field to be prompted for. It has the following format:

    ask:"<kind>, <description>"

The tag is read as follows:

  - The kind is **case-sensitive** and must not have surrounding whitespace.
    An unrecognized kind is treated as error.
  - The **description** is optional and is separated from the kind by the first comma.
    It may contain commas itself, and it is shown in the prompt to tell the user what to enter.
  - Fields without an `ask` tag, or with an empty one, are skipped.
    Unexported fields and fields of unsupported types are skipped too.

The **kind** is one of the following:

| Kind     | Description |
|----------|-------------|
| `any`    | Accepts any input. The value is parsed according to the field type. |
| `email`  | The input must be a valid email address. Forms with a display name or angle brackets are rejected. Use it with `string` fields only. |
| `secret` | The input is not echoed when reading from a terminal, and the current value is shown masked as `*******`. |

### `sep`

The `sep` tag sets the separator used for splitting the input into the elements of a slice field.
It defaults to a comma (`,`) and has no effect on non-slice fields.
Spaces around each element are removed.

```go
type Info struct {
  Ports []int    `ask:"any, list of ports"`          // input: 8080, 8443
  Hosts []string `ask:"any, list of hosts" sep:";"`  // input: foo.example.com;bar.example.com
}
```

## Entering Values

  - Spaces around an entered value, and around each element of a slice, are removed.
    Secrets are kept exactly as entered, since spaces may be part of them.
  - Entering an empty value clears the field by setting it to its zero value.

## Nested Structs

Nested struct fields do not need a tag.
Their fields are walked recursively at any depth,
and each one is shown with the names of its parent structs joined by dots.

```go
type Info struct {
  Contact struct {
    Email   string `ask:"email, your email address"` // shown as Contact.Email
    Address struct {
      City string `ask:"any, your city"` // shown as Contact.Address.City
    }
  }
}
```

Pointers to nested structs are walked the same way if they are not nil.
Nil pointers are skipped, so allocate the struct beforehand for its fields to be asked.

## Secret Input

Fields of kind `secret` are read with `AskSecret`, which hides what the user types.
It uses the standard library only, with no third-party packages.

  - **Linux, macOS, and the BSDs:** echo is turned off on the terminal while the user types.
    Input is still read one line at a time, and <kbd>Ctrl</kbd>+<kbd>C</kbd> still sends an interrupt.
  - **Windows:** echo is turned off on the console in the same way.
  - **Other platforms** (Solaris, AIX, Plan 9, WebAssembly): input cannot be hidden, so it is read in plain view.
  - **Piped or redirected input:** the input is not a terminal, so it is read as is.
    This lets scripts and other non-interactive callers fill in `secret` fields.

The terminal is always restored when the prompt ends,
including when reading fails or when the user presses <kbd>Ctrl</kbd>+<kbd>C</kbd>.
An interrupted prompt returns an error instead of exiting the program, so deferred cleanup in your code still runs.

## Cancellation

`Ask` takes a `context.Context` and stops as soon as it is done, even while waiting for the user to type.
It then returns the context error. Fields already entered keep their new values.

```go
// Give the user one minute to fill in the fields.
ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
defer cancel()

if err := askit.Ask(ctx, &info, asker); errors.Is(err, context.DeadlineExceeded) {
  fmt.Println("timed out")
}
```

A custom `Asker` receives the context in `Ask` and `AskSecret`, and should return `ctx.Err()` when it is done.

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


[godoc-url]: https://pkg.go.dev/github.com/neatplatform/craft/askit
[godoc-image]: https://pkg.go.dev/badge/github.com/neatplatform/craft/askit
