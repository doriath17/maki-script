package ast

import "maki/internal/common"

type Statement interface {
	GetSpan() common.Span
	stmtNode()
}

type LetStatement struct {
	NameSpan common.Span
	Span     common.Span
	TypeAnn  TypeExpr
	Value    Expr
}

type BlockStatement struct {
	Span       common.Span
	Statements []Statement
}

type ForStatement struct {
	Span common.Span

	// Exactly one of Cond or Iterable is non-nil. IterVar is set for the
	// iterator form (for x in xs) and nil for condition and infinite loops.
	Cond     Expr
	Iterable Expr
	IterVar  *common.Span

	Body BlockStatement
}

type IfBranch struct {
	Cond Expr
	Body BlockStatement
}

type ElseBranch struct {
	Body BlockStatement
}

type IfStatement struct {
	Span     common.Span
	Branches []IfBranch
	Else     *ElseBranch
}

type AssignStatement struct {
	Span   common.Span
	Target Expr
	Value  Expr
}

type ExprStatement struct {
	Span  common.Span
	Value Expr
}

type BreakStatement struct {
	Span common.Span
}

type ContinueStatement struct {
	Span common.Span
}

type ReturnStatement struct {
	Span  common.Span
	Value Expr
}

type ErrorStatement struct {
	Span common.Span
}

func (*LetStatement) stmtNode()      {}
func (*BlockStatement) stmtNode()    {}
func (*ForStatement) stmtNode()      {}
func (*IfStatement) stmtNode()       {}
func (*AssignStatement) stmtNode()   {}
func (*ExprStatement) stmtNode()     {}
func (*BreakStatement) stmtNode()    {}
func (*ContinueStatement) stmtNode() {}
func (*ReturnStatement) stmtNode()   {}
func (*ErrorStatement) stmtNode()    {}

func (s *LetStatement) GetSpan() common.Span      { return s.Span }
func (s *BlockStatement) GetSpan() common.Span    { return s.Span }
func (s *ForStatement) GetSpan() common.Span      { return s.Span }
func (s *IfStatement) GetSpan() common.Span       { return s.Span }
func (s *AssignStatement) GetSpan() common.Span   { return s.Span }
func (s *ExprStatement) GetSpan() common.Span     { return s.Span }
func (s *BreakStatement) GetSpan() common.Span    { return s.Span }
func (s *ContinueStatement) GetSpan() common.Span { return s.Span }
func (s *ReturnStatement) GetSpan() common.Span   { return s.Span }
func (s *ErrorStatement) GetSpan() common.Span    { return s.Span }
