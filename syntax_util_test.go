// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"github.com/thorsphere/lpcode" // Build Go source fragments.
	"github.com/thorsphere/tserr"  // Add context to test failures.
	"github.com/thorsphere/tsfio"  // Compare formatted source with golden files.
)

// evalCode formats c in place and compares it with the golden file for tc.
// It returns an error if formatting or comparison fails.
func evalCode(c *lpcode.Code, tc string) error {
	// Format once before comparing, letting Format reject a nil receiver.
	if err := c.Format(); err != nil {
		// Identify the case that could not be formatted.
		return tserr.Op(&tserr.OpArgs{Op: "format golden case", Fn: tc, Err: err})
	}
	// Compare the formatted result with the fixture.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: tc, Data: c.String()}); err != nil {
		// Identify the case that failed golden comparison.
		return tserr.Op(&tserr.OpArgs{Op: "compare golden case", Fn: tc, Err: err})
	}
	// Report a successful comparison.
	return nil
}

// testIfErr generates a code snippet that demonstrates the usage of the IfErr method in lpcode.
// It returns the generated code snippet as a pointer to lpcode.Code.
// The generated code snippet includes a struct declaration, variable specifications,
// a function declaration, an if statement for error handling, another if statement,
// a composite literal with keyed elements, and return statements.
func testIfErr() *lpcode.Code {
	// Retrieve a new code.
	return lpcode.NewCode().
		// type struct declaration with TypeStruct
		TypeStruct("foo").
		// variable specification with VarSpec
		VarSpec(&lpcode.VarSpecArgs{Ident: "A", Type: "int"}).
		VarSpec(&lpcode.VarSpecArgs{Ident: "B", Type: "string"}).BlockEnd().
		// function declaration with Func1
		Func1(&lpcode.Func1Args{Name: "Example", Var: "x", Type: "int", Return: "error"}).
		// if statement for error handling with IfErr
		IfErr(&lpcode.IfErrArgs{Method: "doSomething()", Operator: "!="}).Return().Ident("err").BlockEnd().
		// if statement with If
		If(&lpcode.IfArgs{ExprLeft: "x", Operator: ">", ExprRight: "10"}).
		// composite literal with CompositeLit
		CompositeLit("foo").
		// keyed element with KeyedElement
		KeyedElement(&lpcode.KeyedElementArgs{Key: "A", Elem: "1"}).
		KeyedElement(&lpcode.KeyedElementArgs{Key: `B`, Elem: `"hello"`}).
		// return statement with Return, an identifier with Ident, a block ending with BlockEnd and a function ending with FuncEnd
		BlockEnd().BlockEnd().Return().Ident("nil").FuncEnd()
}
