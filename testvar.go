// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode

// Import packages
import (
	"strings" // Build the declaration block.

	"github.com/thorsphere/tserr" // Construct validation and lookup errors.
)

// TestVar describes a test variable declaration using raw Go source fragments.
type TestVar struct {
	T string // The variable type.
	N string // The variable name.
	V string // The initializer expression.
}

// TestVarDecl appends a var block to code in tv's slice order without validating
// the source fragments. It returns code unchanged for a non-nil empty slice,
// and returns nil if code or tv is nil.
func (code *Code) TestVarDecl(tv []TestVar) *Code {
	// Reject a nil receiver or slice.
	if code == nil || tv == nil {
		// Return nil without changing the builder.
		return nil
	}
	// Skip the block when the slice has no entries.
	if len(tv) == 0 {
		// Return the unchanged builder.
		return code
	}

	// Accumulate the complete block before appending it to code.
	var block strings.Builder
	// Write the block comment and opening line.
	block.WriteString("// test variables\nvar (\n")
	// Write the declarations in slice order.
	for _, v := range tv {
		// Write the name and its separator.
		block.WriteString(v.N)
		// Separate the name from the type.
		block.WriteByte(' ')
		// Write the declared type.
		block.WriteString(v.T)
		// Separate the type from the initializer.
		block.WriteString(" = ")
		// Write the initializer as supplied.
		block.WriteString(v.V)
		// Introduce the type comment.
		block.WriteString(" // test variable of type ")
		// Write the type in the comment.
		block.WriteString(v.T)
		// End the declaration line.
		block.WriteByte('\n')
	}
	// End the block with a blank line.
	block.WriteString(")\n\n")
	// Append the entire block to the existing source.
	code.c += block.String()
	// Return the receiver for fluent calls.
	return code
}

// FindTestVar returns a copy of the first entry in tv whose type exactly matches t.
// It returns nil and an error if tv is nil or no entry matches.
func FindTestVar(t string, tv []TestVar) (*TestVar, error) {
	// Reject a nil slice.
	if tv == nil {
		// Report invalid input separately from a missing match.
		return nil, tserr.NilPtr()
	}
	// Search in slice order.
	for _, v := range tv {
		// Compare the type as supplied, without normalization.
		if v.T == t {
			// Return the range copy rather than a pointer into the slice.
			return &v, nil
		}
	}
	// Report the missing type.
	return nil, tserr.NotExistent("test variable of type " + t)
}
