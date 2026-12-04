// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"errors"        // Import errors to inspect filesystem error causes.
	"go/scanner"    // Import scanner to identify Go syntax errors.
	"os"            // Import os to inspect and create test paths.
	"path/filepath" // Import filepath to construct native paths.
	"strings"       // Import strings to check template markers.
	"testing"       // Import testing for public API tests.

	"github.com/thorsphere/lpcode" // Import lpcode for the public Codefile API.
	"github.com/thorsphere/tsfio"  // Import tsfio for typed paths and golden checks.
)

// testCodefileName is the basename of the repository's templates and golden file.
const testCodefileName = "testcf"

// TestNewCodefile checks path validation and verifies that construction does not create output.
func TestNewCodefile(t *testing.T) {
	// Set up valid and invalid inputs in an isolated directory.
	dir := t.TempDir()
	// Create a regular file to use as an invalid directory.
	file := filepath.Join(dir, "regular")
	// Populate the file so its type is known.
	writeCodefileFixture(t, file, "existing")
	// Create a directory to use as an invalid output file.
	if err := os.Mkdir(filepath.Join(dir, "not-a-file"), 0700); err != nil {
		t.Fatal(err)
	}
	// Check successful construction and validation failures.
	for _, tc := range []struct {
		name    string          // The subtest name.
		dir     tsfio.Directory // The directory passed to NewCodefile.
		file    tsfio.Filename  // The filename passed to NewCodefile.
		wantErr bool            // Whether construction should fail.
	}{
		{"valid", tsfio.Directory(dir), "generated.go", false},
		{"empty directory", "", "generated.go", true},
		{"empty filename", tsfio.Directory(dir), "", true},
		{"file as directory", tsfio.Directory(file), "generated.go", true},
		{"directory as output", tsfio.Directory(dir), "not-a-file", true},
	} {
		// Run each path case independently.
		t.Run(tc.name, func(t *testing.T) {
			// Construct the Codefile without starting generation.
			cf, err := lpcode.NewCodefile(tc.dir, tc.file)
			// Invalid inputs must return an error and no Codefile.
			if tc.wantErr {
				// Fail if either result violates the contract.
				if err == nil || cf != nil {
					t.Fatalf("NewCodefile = (%v, %v), want nil Codefile and an error", cf, err)
				}
				// Do not inspect the path of a failed construction.
				return
			}
			// Require successful construction with a usable result.
			if err != nil || cf == nil {
				t.Fatalf("NewCodefile = (%v, %v), want a Codefile and no error", cf, err)
			}
			// Compare the returned path with the platform's joined path.
			if want := filepath.Join(dir, string(tc.file)); string(cf.Filepath()) != want {
				t.Fatalf("Filepath() = %q, want %q", cf.Filepath(), want)
			}
			// Verify construction did not create the output.
			if _, err := os.Stat(string(cf.Filepath())); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("stat after NewCodefile: got %v, want a missing file", err)
			}
		})
	}
}

// TestCodefileLifecycle verifies fallback, output-side precedence, and replacement of old contents.
func TestCodefileLifecycle(t *testing.T) {
	// Use markers that differ from the repository's fallback templates.
	const (
		localHeader = "// output-side header\n\npackage lpcode_test\n\n" // A valid header with an identifying comment.
		localFooter = "\n// output-side footer\n"                        // An identifying footer comment.
	)
	// Run a full generation with and without output-side templates.
	for _, tc := range []struct {
		name  string // The subtest name.
		local bool   // Whether to install templates beside the output.
	}{
		{"working directory fallback", false},
		{"output-side precedence", true},
	} {
		// Run each template selection scenario in a clean output directory.
		t.Run(tc.name, func(t *testing.T) {
			// Match the repository fixtures for working-directory fallback.
			cf := newTestCodefile(t, testCodefileName)
			// Resolve the path for seeding the output and any local templates.
			path := string(cf.Filepath())
			// Seed the output to prove StartFile truncates it.
			writeCodefileFixture(t, path, "stale content\n")
			// Install distinguishable output-side templates when requested.
			if tc.local {
				// Put the header beside the output.
				writeCodefileFixture(t, path+".header", localHeader)
				// Put the footer beside the output.
				writeCodefileFixture(t, path+".footer", localFooter)
			}
			// Start generation with the selected header.
			if err := cf.StartFile(); err != nil {
				t.Fatal(err)
			}
			// Check the raw header before appending or formatting.
			if tc.local {
				// Require exactly the local header, with no stale contents.
				assertCodefileContents(t, cf, localHeader)
			}
			// Append the same generated snippet for both template sources.
			if err := cf.WriteCode(testIfErr()); err != nil {
				t.Fatal(err)
			}
			// Append the selected footer and format the full source.
			if err := cf.FinishFile(); err != nil {
				t.Fatal(err)
			}
			// Read the generated source through the public API.
			got := cf.String()
			// Verify the independently identifiable templates took precedence.
			if tc.local {
				// Require the local header at the start and the local footer at the end.
				if !strings.HasPrefix(got, localHeader) || !strings.HasSuffix(got, localFooter) {
					t.Fatalf("expected output-side header and footer, got:\n%s", got)
				}
				// Only the repository templates match the golden file.
				return
			}
			// Compare the working-directory fallback output against the golden fixture.
			if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: testCodefileName, Data: got}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestCodefileTemplateFailures verifies that lookup failures do not fall back and that lifecycle side effects are preserved.
func TestCodefileTemplateFailures(t *testing.T) {
	// Use a valid fallback to distinguish an absent template from an unusable one.
	const (
		original = "package fixture\n" // The output before the operation fails.
		fallback = "// fallback\n"     // A usable working-directory template.
	)
	// Exercise missing templates, a bad type, and a filesystem lookup failure.
	for _, tc := range []struct {
		name   string                       // The subtest name.
		suffix string                       // The suffix for the failing template.
		setup  string                       // The type of output-side fixture to install.
		run    func(*lpcode.Codefile) error // The lifecycle operation to invoke.
		want   string                       // The output contents after the error.
	}{
		{"missing header", ".header", "", (*lpcode.Codefile).StartFile, ""},
		{"missing footer", ".footer", "", (*lpcode.Codefile).FinishFile, original},
		{"header is a directory", ".header", "directory", (*lpcode.Codefile).StartFile, ""},
		{"footer lookup fails", ".footer", "symlink loop", (*lpcode.Codefile).FinishFile, original},
	} {
		// Isolate relative fallback lookup without modifying the repository fixtures.
		t.Run(tc.name, func(t *testing.T) {
			// Change directories only in this nonparallel subtest.
			t.Chdir(t.TempDir())
			// Create the output in a separate directory from the fallback.
			cf := newTestCodefile(t, "fixture.go")
			// Seed the destination to observe whether the failure changes it.
			writeCodefileFixture(t, string(cf.Filepath()), original)
			// Compute the output-side template path.
			primary := string(cf.Filepath()) + tc.suffix
			// For an unusable primary, supply a valid fallback that must not be used.
			if tc.setup != "" {
				// Install the fallback in the working directory.
				writeCodefileFixture(t, "fixture.go"+tc.suffix, fallback)
			}
			// Prepare the requested output-side failure.
			switch tc.setup {
			case "directory":
				// The template exists but is not a regular file.
				if err := os.Mkdir(primary, 0700); err != nil {
					t.Fatal(err)
				}
			case "symlink loop":
				// A self-referential link makes Stat fail without requiring permissions tricks.
				if err := os.Symlink(filepath.Base(primary), primary); err != nil {
					t.Skipf("cannot create test symlink: %v", err)
				}
			}
			// Invoke the failing lifecycle operation.
			err := tc.run(cf)
			// Require the error to identify the candidate that caused the failure.
			if err == nil || !strings.Contains(err.Error(), filepath.Base(primary)) {
				t.Fatalf("operation error = %v, want template %q in the error", err, primary)
			}
			// Ensure a failed stat retains the primary path and the underlying error.
			if tc.setup == "symlink loop" {
				// Inspect the cause through the structured error wrappers.
				var pathErr *os.PathError
				// Require the primary path without assuming a platform-specific syscall name.
				if !errors.As(err, &pathErr) || pathErr.Path != primary {
					t.Fatalf("operation error = %v, want a filesystem error for %q", err, primary)
				}
			}
			// Verify the exact on-disk state after failure.
			assertCodefileContents(t, cf, tc.want)
		})
	}
}

// TestCodefileParseFailure checks what remains on disk when formatting fails.
func TestCodefileParseFailure(t *testing.T) {
	// Keep the invalid source and the footer distinct so both states are observable.
	const (
		invalid = "package fixture\nfunc broken(\n" // Source that go/format cannot parse.
		footer  = "// appended footer\n"            // The footer that FinishFile appends before parsing.
	)
	// Compare standalone formatting with the full finish operation.
	for _, tc := range []struct {
		name string                       // The subtest name.
		run  func(*lpcode.Codefile) error // The operation to invoke.
		want string                       // The output contents after the parse error.
	}{
		{"format preserves source", (*lpcode.Codefile).Format, invalid},
		{"finish leaves footer appended", (*lpcode.Codefile).FinishFile, invalid + footer},
	} {
		// Run each parse failure with a fresh output and footer.
		t.Run(tc.name, func(t *testing.T) {
			// Prepare the invalid source and the output-side footer.
			cf := newTestCodefile(t, "fixture.go")
			// Write the invalid source.
			writeCodefileFixture(t, string(cf.Filepath()), invalid)
			// Provide a valid footer so lookup does not mask the parse error.
			writeCodefileFixture(t, string(cf.Filepath())+".footer", footer)
			// Inspect the underlying parser diagnostics.
			var parseErr scanner.ErrorList
			// Require the operation to return a syntax error.
			if err := tc.run(cf); !errors.As(err, &parseErr) {
				t.Fatalf("operation error = %v, want a syntax error", err)
			}
			// Check which bytes the failing operation left on disk.
			assertCodefileContents(t, cf, tc.want)
		})
	}
}

// TestCodefileNilReceiver checks every nil-receiver contract.
func TestCodefileNilReceiver(t *testing.T) {
	// Use the nil pointer as the receiver for every public method.
	var cf *lpcode.Codefile
	// A nil receiver has no path.
	if got := cf.Filepath(); got != "" {
		t.Errorf("Filepath() = %q, want empty string", got)
	}
	// A nil receiver has no content.
	if got := cf.String(); got != "" {
		t.Errorf("String() = %q, want empty string", got)
	}
	// Check the error-returning methods individually.
	for _, tc := range []struct {
		name string       // The method name.
		run  func() error // The operation on the nil receiver.
	}{
		{"StartFile", cf.StartFile},
		{"WriteCode", func() error {
			// Isolate the nil receiver by passing a valid builder.
			return cf.WriteCode(lpcode.NewCode())
		}},
		{"FinishFile", cf.FinishFile},
		{"Format", cf.Format},
	} {
		// Every mutating operation must reject a nil receiver.
		if err := tc.run(); err == nil {
			t.Errorf("%s succeeded on a nil Codefile", tc.name)
		}
	}
}

// TestCodefileWriteCode checks append behavior and that a nil builder cannot modify output.
func TestCodefileWriteCode(t *testing.T) {
	// Prepare an output that does not exist yet.
	cf := newTestCodefile(t, "fixture.go")
	// A read failure must be reported as an empty string.
	if got := cf.String(); got != "" {
		t.Fatalf("String() for missing output = %q, want empty string", got)
	}
	// Build an unformatted body to check that WriteCode does not format it.
	code := lpcode.NewCode().Ident("package  fixture\n")
	// The first write creates the file without a call to StartFile.
	if err := cf.WriteCode(code); err != nil {
		t.Fatal(err)
	}
	// Append another fragment without replacing the first.
	if err := cf.WriteCode(lpcode.NewCode().Ident("\nvar   n=1\n")); err != nil {
		t.Fatal(err)
	}
	// A nil builder must fail without changing the existing contents.
	if err := cf.WriteCode(nil); err == nil {
		t.Fatal("WriteCode succeeded with a nil builder")
	}
	// Check both fragments and their original spacing.
	assertCodefileContents(t, cf, "package  fixture\n\nvar   n=1\n")
}
