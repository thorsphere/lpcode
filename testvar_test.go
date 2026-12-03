// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"testing" // Run table-driven tests.

	"github.com/thorsphere/lpcode" // Exercise the public generation API.
)

// TestTestVarDeclRawOutput verifies the unformatted output and receiver behavior.
func TestTestVarDeclRawOutput(t *testing.T) {
	// Set the existing source that must survive every call.
	const prefix = "// existing\n"
	// Cover absent, empty, and populated slices.
	tests := []struct {
		name    string           // The subtest name.
		vars    []lpcode.TestVar // The declarations to append.
		want    string           // The source after the call.
		wantNil bool             // Whether the call returns nil.
	}{
		{name: "nil slice", want: prefix, wantNil: true},
		{name: "empty slice", vars: []lpcode.TestVar{}, want: prefix},
		{
			name: "ordered raw fragments",
			vars: []lpcode.TestVar{
				{T: "int", N: "z", V: "1  +  2"},
				{T: "int", N: "a", V: "3"},
			},
			want: prefix + "// test variables\nvar (\nz int = 1  +  2 // test variable of type int\na int = 3 // test variable of type int\n)\n\n",
		},
	}
	// Verify the return value and source independently for each case.
	for _, tt := range tests {
		// Isolate the builder for this case.
		t.Run(tt.name, func(t *testing.T) {
			// Seed the builder with existing source.
			code := lpcode.NewCode().LineComment("existing")
			// Default to expecting the same builder back.
			want := code
			// Expect nil for a nil slice.
			if tt.wantNil {
				// Keep code available to check that it was not modified.
				want = nil
			}
			// Compare the returned pointer with the expected pointer.
			if got := code.TestVarDecl(tt.vars); got != want {
				// Report a broken fluent or nil-return contract.
				t.Errorf("TestVarDecl returned %p, want %p", got, want)
			}
			// Compare the raw output, including spacing and newlines.
			if got := code.String(); got != tt.want {
				// Report the exact difference before formatting.
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFindTestVar verifies exact matching, first-match precedence, and copy semantics.
func TestFindTestVar(t *testing.T) {
	// Put a near match before two exact matches.
	vars := []lpcode.TestVar{
		{T: "int ", N: "near", V: "0"},
		{T: "int", N: "first", V: "1"},
		{T: "int", N: "second", V: "2"},
	}
	// Cover lookup success and each form of absent result.
	tests := []struct {
		name string           // The subtest name.
		kind string           // The exact type to find.
		vars []lpcode.TestVar // The slice to search.
		want *lpcode.TestVar  // The expected match, or nil on failure.
	}{
		{name: "first exact match", kind: "int", vars: vars, want: &vars[1]},
		{name: "case mismatch", kind: "Int", vars: vars},
		{name: "empty slice", kind: "int", vars: []lpcode.TestVar{}},
		{name: "nil slice", kind: "int"},
	}
	// Check the result and error for each input.
	for _, tt := range tests {
		// Run the lookup for this case.
		t.Run(tt.name, func(t *testing.T) {
			// Retrieve the matching entry, if any.
			got, err := lpcode.FindTestVar(tt.kind, tt.vars)
			// Check cases that should not produce a match.
			if tt.want == nil {
				// Require both a nil result and an error.
				if got != nil || err == nil {
					// Report an unexpected result or missing error.
					t.Errorf("FindTestVar(%q) = (%+v, %v), want (nil, error)", tt.kind, got, err)
				}
				// Skip the match checks for failed lookups.
				return
			}
			// Require a successful match before dereferencing it.
			if err != nil || got == nil || *got != *tt.want {
				// Report the wrong match or an unexpected error.
				t.Fatalf("FindTestVar(%q) = (%+v, %v), want (%+v, nil)", tt.kind, got, err, tt.want)
			}
			// Ensure the returned pointer does not alias the matching input element.
			if got == tt.want {
				// Report that callers could modify the slice through the result.
				t.Error("FindTestVar returned a pointer into the input slice, want a copy")
			}
		})
	}
}
