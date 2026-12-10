[![Go Doc][godoc-image]][godoc-url]

# askit

This package lets you declaratively prompt users for input using struct tags.
Annotate your Go struct fields with `ask` tags, then hand the struct to an `Asker`
which reads values from *stdin* and get back a fully populated struct.

## Quick Start

```go
package main

import (
  "fmt"
  "os"

  "github.com/neatplatform/craft/askit"
)

func main() {
  asker := askit.NewAsker()

  info := struct {
    Name  string `ask:"any, your full name"`
    Email string `ask:"email, your email address"`
    Token string `ask:"secret, your access token"`
  }{
    Name: "Jane Doe",
  }

  err := askit.Ask(&info, asker)
  if err != nil {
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
    An unrecognized kind is treated as `any`.
  - The **description** is optional and is separated from the kind by a comma.
    It is shown in the prompt to tell the user what to enter.
  - Fields without an `ask` tag, or with an empty one, are skipped.
    Unexported fields and fields of unsupported types are skipped too.

The **kind** is one of the following:

| Kind     | Description |
|----------|-------------|
| `any`    | Accepts any input. The value is parsed according to the field type. |
| `email`  | The input must be a valid [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322) email address. Use it with `string` fields only. |
| `secret` | The input is not echoed when reading from a terminal, and the current value is shown masked as `*******`. |

### `sep`

The `sep` tag sets the separator used for splitting the input into the elements of a slice field.
It defaults to a comma (`,`) and has no effect on non-slice fields.

```go
type Info struct {
  Ports []int    `ask:"any, list of ports"`          // input: 8080,8443
  Hosts []string `ask:"any, list of hosts" sep:";"` // input: a.example.com;b.example.com
}
```

## Nested Structs

Nested struct fields do not need a tag.
Their fields are walked recursively, and each one is shown with the name of its parent struct, such as `Contact.Email`.

```go
type Info struct {
  Contact struct {
    Email string `ask:"email, your email address"`
  }
}
```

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
