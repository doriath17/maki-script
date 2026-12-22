package ast

import "maki/internal/common"

type Param struct {
	NameSpan common.Span
	TypeAnn  TypeExpr
}

type FunctionDef struct {
	Span       common.Span
	NameSpan   common.Span
	Params     []Param
	ReturnType TypeExpr
	Body       BlockStatement
}
