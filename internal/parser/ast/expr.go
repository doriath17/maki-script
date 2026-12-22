package ast

import "maki/internal/common"

type Expr interface {
	GetSpan() common.Span
	exprNode() 
}

// ==========================================
// Literal Expression
// ==========================================

type LiteralKind uint8

const (
	LitBool LiteralKind = iota
	LitInt
	LitString
)

type LiteralExpr struct {
	Span common.Span
	Kind LiteralKind
	Int int
	Bool bool
	String string
}

// ==========================================
// Expression Nodes
// ==========================================

type IdentifierExpr struct {
	Span common.Span
}

type CallExpr struct {
	Span common.Span
	Callee Expr
	Args []Expr
}

type FieldAccessExpr struct {
	Span common.Span
	Target Expr
	Field Expr
}

type ObjectLiteralExpr struct {
	NameSpan common.Span
	Span common.Span
	Fields map[string]Expr
}

type ErrorExpr struct {
	Span common.Span
}

// ==========================================
// Binary Operator
// ==========================================

type BinaryOp uint8

const (
	OpAdd BinaryOp = iota
	OpSub
	OpMul
	OpDiv
	OpAnd
	OpMod
	OpOr
	OpEq
	OpNe
	OpLt
	OpLe
	OpGt
	OpGe
)

type BinaryExpr struct {
	// The span of the binary operator (the entire expression)
	Span common.Span
	Op BinaryOp
	Left Expr
	Right Expr
}

// ==========================================
// Unary Operator
// ==========================================
type UnaryOp uint8

const (
	OpNeg UnaryOp = iota
	OpNot
)

type UnaryExpr struct {
	Span common.Span
	Op UnaryOp
	Expr Expr
}

// ==========================================
// Marker Method
// ==========================================

func (*LiteralExpr) exprNode() {}
func (e *LiteralExpr) GetSpan() common.Span { return e.Span }
func (*IdentifierExpr) exprNode() {}
func (e *IdentifierExpr) GetSpan() common.Span { return e.Span }
func (*CallExpr) exprNode() {}
func (e *CallExpr) GetSpan() common.Span { return e.Span }
func (*FieldAccessExpr) exprNode() {}
func (e *FieldAccessExpr) GetSpan() common.Span { return e.Span }
func (*ObjectLiteralExpr) exprNode() {}
func (e *ObjectLiteralExpr) GetSpan() common.Span { return e.Span }
func (*ErrorExpr) exprNode() {}
func (e *ErrorExpr) GetSpan() common.Span { return e.Span }
func (*BinaryExpr) exprNode() {}
func (e *BinaryExpr) GetSpan() common.Span { return e.Span }
func (*UnaryExpr) exprNode() {}
func (e *UnaryExpr) GetSpan() common.Span { return e.Span }