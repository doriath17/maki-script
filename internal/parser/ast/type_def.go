package ast

import "maki/internal/common"

type TypeDef interface {
	typeNode()
	GetDeclaration() common.Span
	GetName() common.Span
}

type StructTypeDef struct {
	DeclarationSpan common.Span
	NameSpan        common.Span
	Fields          []StructField
}

type StructField struct {
	NameSpan common.Span
	TypeAnn  TypeExpr
}

// ErrorTypeDef marks a type declaration that could not be parsed.
// Keeping it in the AST prevents cascading errors during semantic analysis.
type ErrorTypeDef struct {
	NameSpan        common.Span
	DeclarationSpan common.Span
}

// TypeExpr is a type annotation written in source code.
type TypeExpr interface {
	typeExprNode()
	GetSpan() common.Span
}

// NamedType is a reference to a named type, including primitives such as Int.
type NamedType struct {
	NameSpan common.Span
}

// VecType represents the type annotation Vec(T).
type VecType struct {
	Span common.Span
	Elem TypeExpr
}

// ErrorType marks a type annotation that could not be parsed.
type ErrorType struct {
	Span common.Span
}

func (*StructTypeDef) typeNode() {}
func (*ErrorTypeDef) typeNode()  {}

func (s *StructTypeDef) GetDeclaration() common.Span { return s.DeclarationSpan }
func (s *StructTypeDef) GetName() common.Span        { return s.NameSpan }

func (e *ErrorTypeDef) GetDeclaration() common.Span { return e.DeclarationSpan }
func (e *ErrorTypeDef) GetName() common.Span        { return e.NameSpan }

func (*NamedType) typeExprNode() {}
func (*VecType) typeExprNode()   {}
func (*ErrorType) typeExprNode() {}

func (t *NamedType) GetSpan() common.Span { return t.NameSpan }
func (t *VecType) GetSpan() common.Span   { return t.Span }
func (t *ErrorType) GetSpan() common.Span { return t.Span }
