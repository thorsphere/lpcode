# Engineering & AI Collaboration Guidelines

These instructions apply throughout the repository. `lpcode` is developed with AI assistance and mandatory human review. Prioritize compatibility, filesystem safety, and regression coverage.

---

## Architecture and Scope

`github.com/thorsphere/lpcode` is a reusable library for programmatic Go source generation. It provides a fluent text builder and a template-backed file writer. It was designed primarily for the [`tserr/gen` code generator](https://github.com/thorsphere/tserr/tree/main/gen); keep generator-specific policy in consumers.

| Files | Responsibility |
| --- | --- |
| [`syntax.go`](syntax.go) | `Code`, the in-memory fluent builder, its syntax argument types, and formatting. |
| [`testvar.go`](testvar.go) | `TestVar`, test variable declaration generation, and lookup by type. This is library code, not a test file. |
| [`codefile.go`](codefile.go) | `Codefile`, output path construction, template lookup, and the file generation lifecycle. |
| `*_test.go`, [`testdata/`](testdata/), `testcf.header`, `testcf.footer` | Public API tests, golden output, and file lifecycle fixtures. |

Use the Go standard library and the existing `github.com/thorsphere/tserr` (errors) and `github.com/thorsphere/tsfio` (paths, file operations, and golden tests) dependencies. Do not add dependencies, executables, CLI entry points, or HTTP wiring. Deployment and integration belong in consumers.

## API Contracts

- **`Code`:** The zero value is an empty builder. Do not copy a `Code` after first use; pass it by pointer. Fluent methods append text in place and return the same receiver on success. Preserve raw output, including spacing and newlines, unless intentionally changing the contract. Inputs are source fragments, not escaped literals or AST nodes. `String` returns raw text (or `""` on a nil receiver). `Format` uses `go/format.Source`, returns errors without replacing the original text when formatting fails, and does not type-check or compile generated code.
- **Nil handling:** Fluent methods return nil on a nil receiver. Pointer-argument builders, including `VarSpec`, also return nil for a nil argument without changing the builder. Error-returning methods reject nil receivers, and `WriteCode` rejects a nil `*Code`. `Codefile.Filepath` and `Codefile.String` return `""` on nil receivers; `Codefile.String` also returns `""` on read failure.
- **Test variables:** `TestVarDecl` emits declarations in slice order. A nil slice returns nil; a non-nil empty slice leaves the builder unchanged. `FindTestVar` returns a copy of the first exact type match, rejects a nil slice, and returns a not-found error when there is no match.
- **`Codefile` lifecycle:** `NewCodefile` validates and joins the `tsfio.Directory` and `tsfio.Filename` through `tsfio.Path`; it does not create the output. Call `StartFile`, then `WriteCode` to append source, then `FinishFile`. `StartFile` creates or truncates the output before locating and appending the header. `FinishFile` appends the footer before formatting. Both templates are required: look for `<output path>.header` or `.footer` first, then `<filename>.header` or `.footer` relative to the working directory. Fall back only when the output-side template is absent, not when checking it fails.
- **Filesystem effects:** Generation is not transactional. A missing header can leave the destination empty, and a formatting error in `FinishFile` can leave the footer appended. `Codefile.Format` parses before rewriting, so a parse error in that method alone leaves the file unchanged. Do not treat path validation as a guarantee of directory containment or imply rollback or atomic writes. Document and test any change to overwrite, lookup, or failure behavior.
- **Errors:** Return errors to callers rather than logging or panicking. Check filesystem and cleanup errors. Use `tserr` constructors for validation and mismatches, and wrap operation failures with `tserr.Check` or `tserr.Op` as appropriate. Include the relevant path and operation; preserve the primary failure if cleanup also fails.

## Go Style

- **File header:** Every new `.go` file starts with the thorsphere `Required Notice:`
  copyright line and the `PolyForm-Noncommercial-1.0.0` SPDX license header. Use [`testcf.header`](testcf.header) as the reference and keep repository-owned header templates consistent with it.
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Comments:** Doc comment on every declaration — functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the user cancels, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `Model string // The model identifier for the request.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests and Verification

- Add table-driven unit tests for every new feature or package function. Prefer testing public contracts from `package lpcode_test`. Cover success and applicable failures: nil inputs, missing paths, wrong path types, invalid source, and what happens to existing content. Use `t.TempDir()` for new filesystem tests. When testing template lookup, use distinguishable contents to verify precedence and fallback; avoid changing the working directory in parallel tests. Target package coverage above 85%.
- Use `testdata/*.golden` for formatted output. The existing `tsfio.EvalGoldenFile` checks normalize line endings only; update fixtures deliberately and review their diffs rather than regenerating to silence a regression. Assert `Code.String()` before formatting when raw whitespace is part of the contract.
- For Go changes, use a toolchain that satisfies the version in [`go.mod`](go.mod). Format changed Go files with `gofmt` and check that `gofmt -l .` is silent. Run `go build ./...`, `go test ./...`, and `go vet ./...`; measure coverage with `go test -cover ./...`. For platform-specific changes, verify both Windows and non-Windows variants and distinguish a cross-build from tests run on that platform.

## Changes and Commits

- Keep exported signatures and observable behavior compatible unless a breaking change is explicitly intended. Update affected definitions, tests, fixtures, Go documentation, and [README examples](README.md) together.
- Use scoped Conventional Commits: `<type>(<scope>)[!]: <imperative description>`. Keep the header at most 72 bytes and wrap the body at 72 columns. Explain what changed and why, and add a `BREAKING CHANGE:` footer when consumers must adapt.

---

## Human Review and Contributions

All AI-generated code requires human review, hardening, and an optimization pass before submission. Summarize what changed, what was verified, and what remains unverified so reviewers can assess the change. This is an internal workflow: [CONTRIBUTING.md](CONTRIBUTING.md) governs external contributions, and [SECURITY.md](SECURITY.md) governs private vulnerability reporting.
