package ast

type Program struct {
	Statements []Statement
	Types      []TypeDef
	Functions  []FunctionDef
}
