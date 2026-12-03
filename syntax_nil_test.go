// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"testing" // Run unit tests.

	"github.com/thorsphere/lpcode" // Exercise the public builder API.
	"github.com/thorsphere/tserr"  // Report nil-contract mismatches.
)

// TestTestVariablesNil tests Testvariables to return nil in case
// *Code is nil. The test fails if Testvariables does not return nil.
func TestTestVariablesNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if Testvariables does not return nil.
	if n := c.TestVarDecl([]lpcode.TestVar{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "TestVarDecl"}))
	}
}

// TestShortVarDeclNil tests ShortVarDecl to return nil in case
// *Code is nil. The test fails if ShortVarDecl does not return nil.
func TestShortVarDeclNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if ShortVarDecl does not return nil.
	if n := c.ShortVarDecl(&lpcode.ShortVarDeclArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ShortVarDecl"}))
	}
}

// TestIdentNil tests Ident to return nil in case
// *Code is nil. The test fails if Ident does not return nil.
func TestIdentNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if Ident does not return nil.
	if n := c.Ident(""); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Ident"}))
	}
}

// TestListNil tests List to return nil in case
// *Code is nil. The test fails if List does not return nil.
func TestListNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if List does not return nil.
	if n := c.List(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "List"}))
	}
}

// TestListlnNil tests Listln to return nil in case
// *Code is nil. The test fails if Listln does not return nil.
func TestListlnNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if Listln does not return nil.
	if n := c.Listln(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Listln"}))
	}
}

// TestParamEndlnNil tests ParamEndln to return nil in case
// *Code is nil. The test fails if ParamEndln does not return nil.
func TestParamEndlnNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if ParamEndln does not return nil.
	if n := c.ParamEndln(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParamEndln"}))
	}
}

// TestCallNil tests Call to return nil in case
// *Code is nil. The test fails if Call does not return nil.
func TestCallNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if Call does not return nil.
	if n := c.Call(""); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Call"}))
	}
}

// TestLineCommentNil tests LineComment to return nil in case
// *Code is nil. The test fails if LineComment does not return nil.
func TestLineCommentNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if LineComment does not return nil.
	if n := c.LineComment(""); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "LineComment"}))
	}
}

// TestTypeStructNil tests TypeStruct to return nil in case
// *Code is nil. The test fails if TypeStruct does not return nil.
func TestTypeStructNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if TypeStruct does not return nil.
	if n := c.TypeStruct(""); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "TypeStruct"}))
	}
}

// TestStringNil tests String to return an empty string in case
// *Code is nil. The test fails if String does not return an empty string.
func TestStringNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if String does not return an empty string.
	if n := c.String(); n != "" {
		t.Error(tserr.NotEqual(&tserr.NotEqualArgs{X: n, Y: ""}))
	}
}

// TestParamEndNil tests ParamEnd to return nil in case
// *Code is nil. The test fails if ParamEnd does not return nil.
func TestParamEndNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if ParamEnd does not return nil.
	if n := c.ParamEnd(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParamEnd"}))
	}
}

// TestFuncEndNil tests FuncEnd to return nil in case
// *Code is nil. The test fails if FuncEnd does not return nil.
func TestFuncEndNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if FuncEnd does not return nil.
	if n := c.FuncEnd(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "FuncEnd"}))
	}
}

// TestBlockEndNil tests BlockEnd to return nil in case
// *Code is nil. The test fails if BlockEnd does not return nil.
func TestBlockEndNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if BlockEnd does not return nil.
	if n := c.BlockEnd(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "BlockEnd"}))
	}
}

// TestKeyedElementNil tests KeyedElement to return nil in case
// *Code is nil. The test fails if KeyedElement does not return nil.
func TestKeyedElementNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if KeyedElement does not return nil.
	if n := c.KeyedElement(&lpcode.KeyedElementArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "KeyedElement"}))
	}
}

// TestVarSpecNil checks that VarSpec rejects nil inputs without changing the source.
func TestVarSpecNil(t *testing.T) {
	// Use existing source to detect accidental writes in the nil-argument case.
	const raw = "existing source\n"
	// Define nil receiver and argument combinations.
	tests := []struct {
		name string              // The nil input being checked.
		code *lpcode.Code        // The builder to call.
		args *lpcode.VarSpecArgs // The variable specification to pass.
		want string              // The source expected to remain unchanged.
	}{
		{"nil receiver", nil, &lpcode.VarSpecArgs{}, ""},
		{"nil argument", lpcode.NewCode().Ident(raw), nil, raw},
		{"both nil", nil, nil, ""},
	}
	// Check each input combination independently.
	for _, tc := range tests {
		// Run the nil-input case.
		t.Run(tc.name, func(t *testing.T) {
			// Require VarSpec to return nil rather than panic.
			if got := tc.code.VarSpec(tc.args); got != nil {
				// Report any non-nil result.
				t.Errorf("VarSpec() returned %p, want nil", got)
			}
			// Ensure the call did not write anything.
			if got := tc.code.String(); got != tc.want {
				// Report unexpected source changes.
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestSelFieldNil tests SelField to return nil in case
// *Code is nil. The test fails if SelField does not return nil.
func TestSelFieldNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// The test fails if SelField does not return nil.
	if n := c.SelField(&lpcode.SelArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SelField"}))
	}
}

// TestSelMethodNil checks that SelMethod returns nil on a nil receiver.
func TestSelMethodNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// Require a nil result from SelMethod.
	if n := c.SelMethod(&lpcode.SelArgs{}); n != nil {
		// Report a non-nil result.
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SelMethod"}))
	}
}

// TestTestVariablesNil2 tests Testvariables to return nil in case
// t is nil. The test fails if Testvariables does not return nil.
func TestTestVariablesNil2(t *testing.T) {
	// The test fails if Testvariables does not return nil.
	if n := lpcode.NewCode().TestVarDecl(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "TestVarDecl"}))
	}
}

// TestShortVarDeclNil2 checks that ShortVarDecl returns nil for a nil argument.
func TestShortVarDeclNil2(t *testing.T) {
	// The test fails if ShortVarDecl does not return nil.
	if n := lpcode.NewCode().ShortVarDecl(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ShortVarDecl"}))
	}
}

// TestSelFieldNil2 checks that SelField returns nil for a nil argument.
func TestSelFieldNil2(t *testing.T) {
	// The test fails if SelField does not return nil.
	if n := lpcode.NewCode().SelField(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SelField"}))
	}
}

// TestSelMethodNil2 checks that SelMethod returns nil for a nil argument.
func TestSelMethodNil2(t *testing.T) {
	// The test fails if SelMethod does not return nil.
	if n := lpcode.NewCode().SelMethod(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SelMethod"}))
	}
}

// TestKeyedElementNil2 tests KeyedElement to return nil in case
// a is nil. The test fails if KeyedElement does not return nil.
func TestKeyedElementNil2(t *testing.T) {
	// The test fails if KeyedElement does not return nil.
	if n := lpcode.NewCode().KeyedElement(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "KeyedElement"}))
	}
}

// TestFunc1Nil checks that Func1 returns nil for a nil argument.
func TestFunc1Nil(t *testing.T) {
	// The test fails if Func1 does not return nil.
	if n := lpcode.NewCode().Func1(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Func1"}))
	}
}

// TestFunc1Nil2 tests Func1 to return nil in case
// *Code is nil. The test fails if Func1 does not return nil.
func TestFunc1Nil2(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if Func1 does not return nil.
	if n := c.Func1(&lpcode.Func1Args{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Func1"}))
	}
}

// TestAssignmentNil tests Assignment to return nil in case
// *Code is nil. The test fails if Assignment does not return nil.
func TestAssignmentNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if Assignment does not return nil in case code is nil.
	if n := c.Assignment(&lpcode.AssignmentArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Assignment"}))
	}
}

// TestAssignmentNil2 tests Assignment to return nil in case
// a is nil. The test fails if Assignment does not return nil in case a is nil.
func TestAssignmentNil2(t *testing.T) {
	// The test fails if Assignment does not return nil in case a is nil.
	if n := lpcode.NewCode().Assignment(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Assignment"}))
	}
}

// TestReturnNil tests Return to return nil in case
// *Code is nil. The test fails if Return does not return nil.
func TestReturnNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if Return does not return nil.
	if n := c.Return(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Return"}))
	}
}

// TestIfNil checks that If returns nil on a nil receiver.
func TestIfNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if If does not return nil.
	if n := c.If(&lpcode.IfArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "If"}))
	}
}

// TestIfNil2 tests If to return nil in case
// a is nil. The test fails if If does not return nil.
func TestIfNil2(t *testing.T) {
	// The test fails if If does not return nil.
	if n := lpcode.NewCode().If(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "If"}))
	}
}

// TestIfErrNil2 checks that IfErr returns nil for a nil argument.
func TestIfErrNil2(t *testing.T) {
	// The test fails if If does not return nil.
	if n := lpcode.NewCode().IfErr(nil); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "IfErr"}))
	}
}

// TestIfErrNil tests IfErr to return nil in case
// *Code is nil. The test fails if IfErr does not return nil.
func TestIfErrNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if IfErr does not return nil.
	if n := c.IfErr(&lpcode.IfErrArgs{}); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "IfErr"}))
	}
}

// TestCompositeLitNil tests CompositeLit to return nil in case
// *Code is nil. The test fails if CompositeLit does not return nil.
func TestCompositeLitNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if CompositeLit does not return nil.
	if n := c.CompositeLit(""); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "CompositeLit"}))
	}
}

// TestAddrNil tests Addr to return nil in case
// *Code is nil. The test fails if Addr does not return nil.
func TestAddrNil(t *testing.T) {
	// Declare c as type *Code and assign nil.
	var c *lpcode.Code = nil
	// The test fails if Addr does not return nil.
	if n := c.Addr(); n != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Addr"}))
	}
}

// TestFormatNil checks that Format returns an error on a nil receiver.
func TestFormatNil(t *testing.T) {
	// Declare c as type *Code and assign nil
	var c *lpcode.Code = nil
	// Require an error from Format.
	if err := c.Format(); err == nil {
		// Report the missing error.
		t.Error(tserr.NilFailed("Format"))
	}
}
