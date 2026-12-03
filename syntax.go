// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode

// Import packages
import (
	"go/format" // Format Go source fragments.
	"strings"   // Accumulate source fragments efficiently.

	"github.com/thorsphere/tserr" // Report validation and formatting errors.
)

// Code is a fluent builder for Go source text. Its zero value is an empty builder.
// Builder methods append text in place and return the receiver on success.
// String returns the raw text; Format applies Go syntax formatting without type checking.
// Do not copy a Code after first use; pass it by pointer instead.
type Code struct {
	source strings.Builder // The accumulated source text.
}

// NewCode returns a pointer to a new Code instance.
// The source code in the new Code instance is empty.
func NewCode() *Code {
	// Return a new Code instance
	return &Code{}
}

// String returns the source code in code as string.
// It returns an empty string if code is nil.
func (code *Code) String() string {
	// Return an empty string if code is nil
	if code == nil {
		// Return an empty string
		return ""
	}
	// Return the source code as string
	return code.source.String()
}

// appendFragments appends each fragment to code in order without joining them first.
func (code *Code) appendFragments(fragments ...string) {
	// Write each fragment directly into the builder.
	for _, fragment := range fragments {
		// Append the fragment verbatim.
		code.source.WriteString(fragment)
	}
}

// LineComment adds a line comment and a new line to code: // c\n. The comment is provided by argument c.
func (code *Code) LineComment(c string) *Code {
	// Return nil if code is nil
	if code == nil {
		return nil
	}
	// Add a line comment and a new line to code
	code.appendFragments("// ", c, "\n")
	// Return code
	return code
}

// FuncEnd adds a block end and two new lines to code: }\n\n.
func (code *Code) FuncEnd() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add a block end and two new lines to code
	code.source.WriteString("}\n\n")
	// Return code
	return code
}

// BlockEnd adds a block ending to code: }\n.
func (code *Code) BlockEnd() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add a block ending to code
	code.source.WriteString("}\n")
	// Return code
	return code
}

// Call adds a function call to code: n(. The function name is
// provided by n.
func (code *Code) Call(n string) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add a function call to code
	code.appendFragments(n, "(")
	// Return code
	return code
}

// ParamEndln adds a parameters ending and a new line to code: )\n.
func (code *Code) ParamEndln() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add a parameters ending and a new line to code
	code.source.WriteString(")\n")
	// Return code
	return code
}

// ParamEnd adds a parameters ending to code: ).
func (code *Code) ParamEnd() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add parameters ending to code
	code.source.WriteByte(')')
	// Return code
	return code
}

// Func1Args contains the configuration for the generation of a function declaration with Func1.
type Func1Args struct {
	Name   string // The function name.
	Var    string // The parameter name.
	Type   string // The parameter type.
	Return string // The result fragment, or empty if there are no results.
}

// Func1 adds a function declaration with one parameter to code: func Name(Var Type) Return {\n.
// The function name, parameter variable, parameter type and return type are provided by a.
func (code *Code) Func1(a *Func1Args) *Code {
	// Return nil in case code is nil.
	if code == nil {
		return nil
	}
	// Return nil in case a is nil.
	if a == nil {
		return nil
	}
	// Add a function declaration with one parameter to code.
	code.appendFragments("func ", a.Name, "(", a.Var, " ", a.Type, ") ", a.Return, " {\n")
	// Return code
	return code
}

// TypeStruct adds a type declaration for a struct type to code: type n struct {\n.
// The name of the type is provided with n.
func (code *Code) TypeStruct(n string) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add a type declaration for a struct type to code
	code.appendFragments("type ", n, " struct {\n")
	// Return code
	return code
}

// VarSpecArgs contains the identifier Ident and type Type to generate
// a variable specification with VarSpec.
type VarSpecArgs struct {
	Ident string // The variable or field name.
	Type  string // The variable or field type.
}

// VarSpec appends Ident, a space, Type, and a newline to code.
// It returns nil without appending anything if code or a is nil.
func (code *Code) VarSpec(a *VarSpecArgs) *Code {
	// Reject a nil receiver or argument before writing.
	if code == nil || a == nil {
		// Return nil without changing the builder.
		return nil
	}
	// Add a variable specification to code
	code.appendFragments(a.Ident, " ", a.Type, "\n")
	// Return code
	return code
}

// List adds an identifier list to code: , .
func (code *Code) List() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add an identifier list to code
	code.source.WriteString(", ")
	// Return code
	return code
}

// Listln adds an identifier list and a new line to code: ,\n.
func (code *Code) Listln() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add an identifier list and a new line to code
	code.source.WriteString(",\n")
	// Return code
	return code
}

// SelArgs describes a selector for SelField or SelMethod.
type SelArgs struct {
	Val string // The expression to select from.
	Sel string // The field or method name.
}

// SelField adds a field selector to code: val.sel. The value val and selector sel are
// provided by a. It returns nil if a is nil.
func (code *Code) SelField(a *SelArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add a field selector to code
	code.appendFragments(a.Val, ".", a.Sel)
	// Return code
	return code
}

// SelMethod adds a method selector to code: val.sel(. The value val and selector sel are
// provided by a. It returns nil if a is nil.
func (code *Code) SelMethod(a *SelArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add a method selector to code
	code.appendFragments(a.Val, ".", a.Sel, "(")
	// Return code
	return code
}

// IfArgs contains the left and right hand side expressions and the operator to generate
// an if statement with If.
type IfArgs struct {
	ExprLeft  string // The left operand.
	ExprRight string // The right operand.
	Operator  string // The operator between the operands.
}

// If adds an if statement to code: if ExprLeft Operator ExprRight {\n.
// The left and right hand side expressions and the operator are provided by a.
// It returns nil if a is nil.
func (code *Code) If(a *IfArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add an if statement to code
	code.appendFragments("if ", a.ExprLeft, " ", a.Operator, " ", a.ExprRight, " {\n")
	// Return code
	return code
}

// IfErrArgs describes an error expression and comparison for IfErr.
type IfErrArgs struct {
	Method   string // The expression assigned to err.
	Operator string // The operator used to compare err with nil.
}

// IfErr adds an if statement for error handling to code: if err := Method; err Operator nil {\n.
// The method and operator are provided by a. It returns nil if a is nil.
func (code *Code) IfErr(a *IfErrArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add an if statement for error handling to code
	code.appendFragments("if err := ", a.Method, "; err ", a.Operator, " nil {\n")
	// Return code
	return code
}

// Return adds the return statement to code: return . It returns nil if code is nil.
func (code *Code) Return() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add the return statement to code
	code.source.WriteString("return ")
	// Return code
	return code
}

// Addr adds an address operator to code: &. It returns nil if code is nil.
func (code *Code) Addr() *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add an address operator to code
	code.source.WriteByte('&')
	// Return code
	return code
}

// Ident adds an identifier to code: n. The identifier is provided by argument n.
func (code *Code) Ident(n string) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add identifier n to code
	code.source.WriteString(n)
	// Return code
	return code
}

// AssignmentArgs contains the left and right hand side expressions
// to generate an assignment with Assignment.
type AssignmentArgs struct {
	ExprLeft  string // The assignment target.
	ExprRight string // The expression to assign.
}

// Assignment adds an assignment to code: ExprLeft = ExprRight.
// The left and right hand side expressions are provided by a.
// It returns nil if code or a is nil.
func (code *Code) Assignment(a *AssignmentArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add an assignment to code
	code.appendFragments(a.ExprLeft, " = ", a.ExprRight)
	// Return code
	return code
}

// CompositeLit appends literalType and an opening brace to code, without a newline.
func (code *Code) CompositeLit(literalType string) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Add the beginning of a composite literal to code
	code.appendFragments(literalType, "{")
	// Return code
	return code
}

// ShortVarDeclArgs contains the identifier Ident and expression Expr to generate
// a short variable declaration with ShortVarDecl.
type ShortVarDeclArgs struct {
	Ident string // The identifier fragment on the left of :=.
	Expr  string // The expression fragment on the right of :=.
}

// ShortVarDecl generates a short variable declaration: Ident := Expr\n. The identifier
// and expression is provided by a. It returns nil if a is nil.
func (code *Code) ShortVarDecl(a *ShortVarDeclArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add a short variable declaration to code
	code.appendFragments(a.Ident, " := ", a.Expr, "\n")
	// Return code
	return code
}

// KeyedElementArgs contains the key Key and element Elem to generate
// a keyed element of a composite literal with KeyedElement.
type KeyedElementArgs struct {
	Key  string // The element key.
	Elem string // The element expression.
}

// KeyedElement generates a keyed element of a composite literal: Key: Element,\n. The key and element
// is provided by a. It returns nil if a is nil.
func (code *Code) KeyedElement(a *KeyedElementArgs) *Code {
	// Return nil in case code is nil
	if code == nil {
		return nil
	}
	// Return nil in case a is nil
	if a == nil {
		return nil
	}
	// Add keyed element of a composite literal to code
	code.appendFragments(a.Key, ": ", a.Elem, ",\n")
	// Return code
	return code
}

// Format applies go/format.Source to code without type checking.
// It returns an error if code is nil or formatting fails. On failure, it does not change the text.
func (code *Code) Format() error {
	// Return an error if code is nil.
	if code == nil {
		// Report the nil receiver.
		return tserr.NilPtr()
	}
	// Convert source code into a slice of bytes
	b := []byte(code.source.String())
	// Format the source code using Source from the go/format package
	o, e := format.Source(b)
	// Return an error in case Source fails
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "format source", Fn: "code", Err: e})
	}
	// Discard the old buffer only after formatting succeeds.
	code.source.Reset()
	// Store the formatted text so future fragments append to it.
	code.source.Write(o)
	// Return nil
	return nil
}
