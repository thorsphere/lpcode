# lpcode

[![PkgGoDev](https://pkg.go.dev/badge/mod/github.com/thorsphere/lpcode)](https://pkg.go.dev/mod/github.com/thorsphere/lpcode)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/lpcode)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/lpcode)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/lpcode)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/lpcode/badge)](https://www.codefactor.io/repository/github/thorsphere/lpcode)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/lpcode)

`lpcode` is a Go library for generating Go source. Use [`Code`](https://pkg.go.dev/github.com/thorsphere/lpcode#Code) to build source in memory, or [`Codefile`](https://pkg.go.dev/github.com/thorsphere/lpcode#Codefile) to write it between header and footer templates. The library was designed for the [tserr/gen](https://github.com/thorsphere/tserr/tree/main/gen) code generator.

## Getting started

Use Go 1.27 or later. From your module, run `go get github.com/thorsphere/lpcode`.

### Build source in memory

`Code` methods append to the same builder, and the zero value is ready to use.
`String` returns the current text as-is. `Format` parses and formats the text
with `go/format.Source`, leaving it unchanged if formatting fails. Formatting
does not type-check or compile the generated code. Builder inputs are Go source
fragments; the library does not quote or escape them.

```go
package main

import (
	"fmt"
	"log"

	"github.com/thorsphere/lpcode"
)

func main() {
	c := lpcode.NewCode().
		Ident("package example\n\n").
		Func1(&lpcode.Func1Args{Name: "Double", Var: "n", Type: "int", Return: "int"}).
		Return().Ident("n * 2").FuncEnd()
	if err := c.Format(); err != nil {
		log.Fatal(err)
	}
	fmt.Print(c)
}
```

Output:

```go
package example

func Double(n int) int {
	return n * 2
}
```

### Write a file with templates

Call these methods in order, checking the error at each step:

1. `NewCodefile(dir, filename)` validates and joins the output path without creating the file. Validation does not guarantee that the output stays inside `dir`.
2. `StartFile()` creates or truncates the output, then appends the header. The header can contain the package declaration, imports, or a license notice.
3. `WriteCode(c)` appends the builder's source without formatting it. If the header already declares a package, omit the package declaration from `c`.
4. `FinishFile()` appends the footer, then formats the combined source.

Both templates are required. For `out/generated.go`, the library first tries
`out/generated.go.header` and `out/generated.go.footer`. For each template, it
falls back to `generated.go.header` or `generated.go.footer` in the working
directory only if the corresponding output-side template is absent, not if
checking or appending it fails.

Generation is not transactional: a missing header leaves the output empty, and
a parse error in `FinishFile` leaves the footer appended. A parse error in a
direct call to `Codefile.Format` leaves the file unchanged, but a write error
may leave it truncated or partially written.

### Generate test variable declarations

`TestVarDecl` appends a `var` block in slice order using the supplied source
fragments as-is. It returns `nil` for a nil receiver or slice and leaves the
builder unchanged for a non-nil empty slice. `FindTestVar` returns a copy of the
first entry whose type matches exactly, or an error if the slice is nil or no
entry matches.

### Migrating existing builders

Do not copy a `Code` value after first use (for example, `copy := *c`); pass
`*Code` instead. To create an independent builder, use
`lpcode.NewCode().Ident(c.String())`. `Code` values are no longer comparable;
compare `String()` results for text equality or pointers for identity.
`VarSpec(nil)` now returns `nil` without changing the builder instead of panicking.

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/lpcode) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Flpcode) — Dependency analysis

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
