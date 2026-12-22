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
	Span   common.Span
	Kind   LiteralKind
	Int    int64
	Bool   bool
	String string
}

// ==========================================
// Expression Nodes
// ==========================================

type IdentifierExpr struct {
	Span common.Span
}

type CallExpr struct {
	Span   common.Span
	Callee Expr
	Args   []Expr
}

type FieldAccessExpr struct {
	Span          common.Span
	Target        Expr
	FieldNameSpan common.Span
}

type IndexExpr struct {
	Span   common.Span
	Target Expr
	Index  Expr
}

type FieldInit struct {
	NameSpan common.Span
	Value    Expr
}

type ObjectLiteralExpr struct {
	TypeNameSpan common.Span
	Span         common.Span
	Fields       []FieldInit
}

type ArrayLiteralExpr struct {
	Span     common.Span
	Elements []Expr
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
	// Span covers the entire binary expression.
	Span  common.Span
	Op    BinaryOp
	Left  Expr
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
	Op   UnaryOp
	Expr Expr
}

// ==========================================
// Marker Method
// ==========================================

func (*LiteralExpr) exprNode()       {}
func (*IdentifierExpr) exprNode()    {}
func (*CallExpr) exprNode()          {}
func (*FieldAccessExpr) exprNode()   {}
func (*IndexExpr) exprNode()         {}
func (*ObjectLiteralExpr) exprNode() {}
func (*ArrayLiteralExpr) exprNode()  {}
func (*ErrorExpr) exprNode()         {}
func (*BinaryExpr) exprNode()        {}
func (*UnaryExpr) exprNode()         {}

func (e *LiteralExpr) GetSpan() common.Span       { return e.Span }
func (e *IdentifierExpr) GetSpan() common.Span    { return e.Span }
func (e *CallExpr) GetSpan() common.Span          { return e.Span }
func (e *FieldAccessExpr) GetSpan() common.Span   { return e.Span }
func (e *IndexExpr) GetSpan() common.Span         { return e.Span }
func (e *ObjectLiteralExpr) GetSpan() common.Span { return e.Span }
func (e *ArrayLiteralExpr) GetSpan() common.Span  { return e.Span }
func (e *ErrorExpr) GetSpan() common.Span         { return e.Span }
func (e *BinaryExpr) GetSpan() common.Span        { return e.Span }
func (e *UnaryExpr) GetSpan() common.Span         { return e.Span }
