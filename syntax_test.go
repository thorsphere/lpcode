// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"strconv" // Convert the integer fixture to a source fragment.
	"testing" // Run unit tests.

	"github.com/thorsphere/lpcode" // Build and format Go source.
	"github.com/thorsphere/tserr"  // Report test mismatches.
)

// These fixtures provide reusable input fragments for builder tests.
var (
	testKey     string = "lothlorien" // test key
	testElem    string = "ithilien"   // test element
	testIdent   string = "fangorn"    // test identifier
	testExpr    string = "trollshaws" // test expression
	testCall    string = "brethil"    // test function call
	testStruct  string = "mirkwood"   // test struct
	testType    string = "int"        // test type
	testInt     int    = 9            // test integer
	testComment string = "Lorem ipsum dolor sit amet, " +
		"consectetur adipisici elit, " +
		"sed eiusmod tempor incidunt ut labore " +
		"et dolore magna aliqua. Ut enim ad minim veniam, " +
		"quis nostrud exercitation ullamco laboris nisi ut " +
		"aliquid ex ea commodi consequat. Quis aute iure " +
		"reprehenderit in voluptate velit esse cillum dolore " +
		"eu fugiat nulla pariatur. Excepteur sint obcaecat " +
		"cupiditat non proident, sunt in culpa qui officia " +
		"deserunt mollit anim id est laborum." // test comment
)

// BenchmarkCodeAppend measures repeated appends to a fresh builder.
func BenchmarkCodeAppend(b *testing.B) {
	// Report allocations for each complete build.
	b.ReportAllocs()
	// Build the source one fragment at a time.
	for b.Loop() {
		// Start with an empty builder for each iteration.
		c := lpcode.NewCode()
		// Append enough fragments to exercise buffer growth.
		for range 1000 {
			// Append a fixed fragment without formatting it.
			c.Ident("var value int\n")
		}
		// Check that the build retained all the fragments.
		if got := len(c.String()); got != 14000 {
			// Reject incomplete output.
			b.Fatalf("built %d bytes, want 14000", got)
		}
	}
}

// TestBuilderRawOutput checks that fluent methods preserve raw fragments and spacing.
func TestBuilderRawOutput(t *testing.T) {
	// Define exact fragments, including whitespace that Format might normalize.
	tests := []struct {
		name   string                          // The method or case being checked.
		append func(*lpcode.Code) *lpcode.Code // The fluent operation under test.
		want   string                          // The exact text the operation appends.
	}{
		{"LineComment", func(c *lpcode.Code) *lpcode.Code { return c.LineComment("100%\nraw") }, "// 100%\nraw\n"},
		{"Call", func(c *lpcode.Code) *lpcode.Code { return c.Call("pkg.Run") }, "pkg.Run("},
		{"ParamEnd", (*lpcode.Code).ParamEnd, ")"},
		{"ParamEndln", (*lpcode.Code).ParamEndln, ")\n"},
		{"List", (*lpcode.Code).List, ", "},
		{"Listln", (*lpcode.Code).Listln, ",\n"},
		{"BlockEnd", (*lpcode.Code).BlockEnd, "}\n"},
		{"FuncEnd", (*lpcode.Code).FuncEnd, "}\n\n"},
		{"Return", (*lpcode.Code).Return, "return "},
		{"Addr", (*lpcode.Code).Addr, "&"},
		{"Ident", func(c *lpcode.Code) *lpcode.Code { return c.Ident(" x\t") }, " x\t"},
		{"Func1", func(c *lpcode.Code) *lpcode.Code {
			// Check the signature with a result.
			return c.Func1(&lpcode.Func1Args{Name: "f", Var: "v", Type: "int", Return: "error"})
		}, "func f(v int) error {\n"},
		{"Func1 without result", func(c *lpcode.Code) *lpcode.Code {
			// Check the legacy spacing with an empty result fragment.
			return c.Func1(&lpcode.Func1Args{Name: "f", Var: "v", Type: "int"})
		}, "func f(v int)  {\n"},
		{"TypeStruct", func(c *lpcode.Code) *lpcode.Code { return c.TypeStruct("T") }, "type T struct {\n"},
		{"VarSpec", func(c *lpcode.Code) *lpcode.Code { return c.VarSpec(&lpcode.VarSpecArgs{Ident: "x", Type: "int"}) }, "x int\n"},
		{"SelField", func(c *lpcode.Code) *lpcode.Code { return c.SelField(&lpcode.SelArgs{Val: "v", Sel: "F"}) }, "v.F"},
		{"SelMethod", func(c *lpcode.Code) *lpcode.Code { return c.SelMethod(&lpcode.SelArgs{Val: "v", Sel: "M"}) }, "v.M("},
		{"If", func(c *lpcode.Code) *lpcode.Code {
			// Preserve the comparison operator verbatim.
			return c.If(&lpcode.IfArgs{ExprLeft: "x", Operator: "%", ExprRight: "y"})
		}, "if x % y {\n"},
		{"IfErr", func(c *lpcode.Code) *lpcode.Code {
			// Check the error initializer and comparison.
			return c.IfErr(&lpcode.IfErrArgs{Method: "f()", Operator: "!="})
		}, "if err := f(); err != nil {\n"},
		{"Assignment", func(c *lpcode.Code) *lpcode.Code {
			// Check that no statement terminator is appended.
			return c.Assignment(&lpcode.AssignmentArgs{ExprLeft: "x", ExprRight: "y"})
		}, "x = y"},
		{"CompositeLit", func(c *lpcode.Code) *lpcode.Code { return c.CompositeLit("T") }, "T{"},
		{"ShortVarDecl", func(c *lpcode.Code) *lpcode.Code {
			// Check that a newline terminates the declaration.
			return c.ShortVarDecl(&lpcode.ShortVarDeclArgs{Ident: "x", Expr: "y"})
		}, "x := y\n"},
		{"KeyedElement", func(c *lpcode.Code) *lpcode.Code {
			// Check the trailing comma and newline.
			return c.KeyedElement(&lpcode.KeyedElementArgs{Key: "X", Elem: "y"})
		}, "X: y,\n"},
	}
	// Exercise each operation on a zero-value builder with a prefix.
	for _, tc := range tests {
		// Run the case independently.
		t.Run(tc.name, func(t *testing.T) {
			// Start with a zero-value builder.
			var c lpcode.Code
			// Check that the zero value contains no text.
			if got := c.String(); got != "" {
				// Report unexpected initial text.
				t.Fatalf("zero-value String() = %q, want empty text", got)
			}
			// Prepend text so the case checks append rather than replacement.
			c.Ident("prefix:")
			// Require the same receiver for chaining.
			if got := tc.append(&c); got != &c {
				// Report the receiver identity mismatch.
				t.Fatalf("returned %p, want receiver %p", got, &c)
			}
			// Compare the text without formatting it.
			if got, want := c.String(), "prefix:"+tc.want; got != want {
				// Report exact spacing and line endings.
				t.Errorf("String() = %q, want %q", got, want)
			}
		})
	}
}

// TestTestVariables tests generated test variables by Testvariables. The test fails if
// the generated test variables do not match the contents of the golden file.
func TestTestVariables(t *testing.T) {
	// Configure Testvars to generate test variables of types string, error, int and float
	vars := []lpcode.TestVar{
		{T: "string", N: "strFoo", V: "\"foobar\""},
		{T: "error", N: "errFoo", V: "fmt.Errorf(\"an error occurred\")"},
		{T: "int64", N: "intFoo", V: "1234"},
		{T: "float64", N: "floatFoo", V: "5678"},
	}
	// Retrieve test variables with Testvariables
	c := lpcode.NewCode().TestVarDecl(vars)
	// Evaluate the retrieved source code
	if e := evalCode(c, "testvariables"); e != nil {
		// The test fails if the retrieved code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestKeyedElement tests retrieved source code using the short variable declaration by ShortVarDecl,
// a keyed element by KeyedElement and function ending by FuncEnd. The test fails if the retrieved
// source code does not match the contents of the golden file.
func TestKeyedElement(t *testing.T) {
	// Retrieve the short variable declaration with ShortVarDecl
	c := lpcode.NewCode().ShortVarDecl(&lpcode.ShortVarDeclArgs{Ident: testIdent, Expr: testExpr + "{"})
	// Retrieve the keyed element with KeyedElement and the function ending with FuncEnd
	c.KeyedElement(&lpcode.KeyedElementArgs{Key: testKey, Elem: testElem}).FuncEnd()
	// Evaluate the retrieved source code
	if e := evalCode(c, "keyedelement"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestTypeStruct tests retrieved source code using the type declaration for a struct type by TypeStruct,
// a variable specification by VarSpec and a block ending with BlockEnd. The test fails if the retrieved
// source code does not match the contents of the golden file.
func TestTypeStruct(t *testing.T) {
	// Retrieve the type declaration for a struct type with TypeStruct
	c := lpcode.NewCode().TypeStruct(testStruct)
	// Retrieve variable specifications with VarSpec and a block ending with BlockEnd
	c.VarSpec(&lpcode.VarSpecArgs{Ident: testIdent, Type: testType}).VarSpec(&lpcode.VarSpecArgs{Ident: testKey, Type: testType}).BlockEnd()
	// Evaluate the retrieved source code
	if e := evalCode(c, "typestruct"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestSel tests retrieved source code using the field selector with SelField, the method selector with SelMethod and
// a parameters ending with ParamEnd. The test fails if the retrieved source code does not match the contents of the golden file.
func TestSel(t *testing.T) {
	// Retrieve the field selector with SelField, the method selector with SelMethod and a parameters ending with ParamEnd
	c := lpcode.NewCode().SelMethod(&lpcode.SelArgs{Val: testKey, Sel: testCall}).SelField(&lpcode.SelArgs{Val: testIdent, Sel: testType}).ParamEnd()
	// Evaluate the retrieved source code
	if e := evalCode(c, "testsel"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestCall tests retrieved source code using a function call from Call, identifiers from Ident and an identifier list with List. The test fails if the
// retrieved source code does not match the contents of the golden file.
func TestCall(t *testing.T) {
	// Retrieve the function call from Call, identifiers from Ident and an identifier list with List
	c := lpcode.NewCode().Call(testCall).Ident(testIdent).List().Ident(testKey).ParamEndln()
	// Evaluate the retrieved source code
	if e := evalCode(c, "call"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestAssignment tests retrieved source code using an assignment from Assignment,
// identifiers from Ident and a short variable declaration with ShortVarDecl.
// The test fails if the retrieved source code does not match the contents of the golden file.
func TestAssignment(t *testing.T) {
	// Create a new identifier by appending "2" to the test identifier
	testIdent2 := testIdent + "2"
	// Retrieve the function declaration with Func1.
	c := lpcode.NewCode().Func1(&lpcode.Func1Args{Name: testCall, Var: testIdent, Type: testType, Return: ""})
	// Retrieve the short variable declaration with ShortVarDecl
	c.ShortVarDecl(&lpcode.ShortVarDeclArgs{Ident: testIdent2, Expr: strconv.Itoa(testInt)})
	// Retrieve the assignment with Assignment
	c.Assignment(&lpcode.AssignmentArgs{ExprLeft: testIdent, ExprRight: testIdent2}).FuncEnd()
	// Evaluate the retrieved source code
	if e := evalCode(c, "assignment"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestCall2 tests retrieved source code using a function call from Call, identifiers from Ident and an identifier list with a line ending with Listln.
// The test fails if the retrieved source code does not match the contents of the golden file.
func TestCall2(t *testing.T) {
	// Retrieve the function call from Call, identifiers from Ident and
	// an identifier list with a line ending with Listln
	c := lpcode.NewCode().Call(testCall).Ident(testIdent).Listln().Ident(testKey).Listln().ParamEndln()
	// Evaluate the retrieved source code
	if e := evalCode(c, "call2"); e != nil {
		// The test fails if the generated source code does not
		// match the contents of the golden file.
		t.Error(e)
	}
}

// TestFunc1 tests retrieved source code using a function declaration with Func1,
// a return statement with Return, an identifier with Ident and a function ending with FuncEnd.
// The test fails if the retrieved source code does not match the contents of the golden file.
func TestFunc1(t *testing.T) {
	// Retrieve the function declaration with Func1, a return statement with Return,
	// an identifier with Ident and a function ending with FuncEnd.
	c := lpcode.NewCode().Func1(&lpcode.Func1Args{
		Name:   testCall,
		Var:    testIdent,
		Type:   testType,
		Return: "*" + testType,
	}).Return().Addr().Ident(testIdent).FuncEnd()
	// Evaluate the retrieved source code
	if e := evalCode(c, "func1"); e != nil {
		// The test fails if the generated source code does not
		// match the contents of the golden file.
		t.Error(e)
	}
}

// TestIfErr tests retrieved source code using an type struct declaration with TypeStruct,
// a variable specification with VarSpec, a function declaration with Func1,
// a composite literal with CompositeLit, a keyed element with KeyedElement,
// a return statement with Return, an identifier with Ident,
// a block ending with BlockEnd, a function ending with FuncEnd,
// an if statement with If and an if statement for error handling with IfErr.
// The test fails if the retrieved source code does not match the contents of the golden file.
func TestIfErr(t *testing.T) {
	// Retrieve a new code.
	c := testIfErr()
	// Evaluate the retrieved source code
	if e := evalCode(c, "iferr"); e != nil {
		t.Error(e)
	}
}

// TestLineComment tests generated source code using a line comment by LineComment. The test fails
// if the generated source code does not match the contents of the golden file.
func TestLineComment(t *testing.T) {
	// Retrieve the line comment with LineComment
	c := lpcode.NewCode().LineComment(testComment)
	// Evaluate the retrieved source code
	if e := evalCode(c, "linecomment"); e != nil {
		// The test fails if the generated source code does not match the contents of the golden file
		t.Error(e)
	}
}

// TestTestVariablesEmpty tests Testvariables to return an empty string in case
// no test variables are configured. The test fails if the returned string is
// not empty.
func TestTestVariablesEmpty(t *testing.T) {
	// // Configure Testvars to generate no test variables
	vars := []lpcode.TestVar{}
	// Retrieve test variables with Testvariables
	c := lpcode.NewCode().TestVarDecl(vars)
	// The test fails in case the returned string is not empty
	if c.String() != "" {
		t.Error(tserr.Empty("code"))
	}
}

// TestFormatEmpty tests Format to return nil for an empty code.
// The test fails if Format returns an error.
func TestFormatEmpty(t *testing.T) {
	// Retrieve the return value of Format for an empty code
	if e := lpcode.NewCode().Format(); e != nil {
		// The test fails if Format returns an error
		t.Error(tserr.Op(&tserr.OpArgs{Op: "Format", Fn: "empty source code", Err: e}))
	}
}

// TestCodeAppendAfterFormat checks that formatting replaces source without changing prior snapshots.
func TestCodeAppendAfterFormat(t *testing.T) {
	// Define distinct raw and formatted text and a subsequent append.
	const (
		raw       = "package p\n\nvar   x=1\n" // The unformatted input.
		formatted = "package p\n\nvar x = 1\n" // The expected formatted output.
		suffix    = "var y = 2\n"              // The text appended after formatting.
	)
	// Use a zero-value builder and retain its original text.
	var c lpcode.Code
	// Append and capture the raw source.
	before := c.Ident(raw).String()
	// Format the source in place.
	if err := c.Format(); err != nil {
		// Stop if formatting did not succeed.
		t.Fatalf("Format() failed: %v", err)
	}
	// Capture the formatted text before appending again.
	after := c.String()
	// Append to the formatted source on the same receiver.
	c.Ident(suffix)
	// Verify that the original snapshot survived the format and append.
	if before != raw {
		// Report mutation of previously returned raw text.
		t.Errorf("raw snapshot = %q, want %q", before, raw)
	}
	// Verify that the formatted snapshot did not change after the append.
	if after != formatted {
		// Report unexpected formatted text.
		t.Errorf("formatted snapshot = %q, want %q", after, formatted)
	}
	// Verify that the append used the formatted source.
	if got, want := c.String(), formatted+suffix; got != want {
		// Report incorrect append output.
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// TestFormatNoCode checks that a syntax error leaves the original text intact.
func TestFormatNoCode(t *testing.T) {
	// Use an incomplete function declaration with deliberate whitespace.
	const raw = "package p\n\nfunc  incomplete(\n"
	// Store the unformatted fragment in the builder.
	c := lpcode.NewCode().Ident(raw)
	// Require a formatting error for invalid syntax.
	if err := c.Format(); err == nil {
		// Report the missing error.
		t.Error("Format() succeeded for invalid Go source")
	}
	// Check that failure preserved the exact original text.
	if got := c.String(); got != raw {
		// Report any modification, including whitespace changes.
		t.Errorf("String() after failed Format() = %q, want %q", got, raw)
	}
}
