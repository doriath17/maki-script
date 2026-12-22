package parser

import (
	"maki/internal/parser/ast"
	"testing"
)

func TestStatementForms(t *testing.T) {
	t.Run("let with inferred and explicit types", func(t *testing.T) {
		src := "let n = 42\nlet files Vec(String) = []\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
		first, ok := program.Statements[0].(*ast.LetStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.LetStatement", program.Statements[0])
		}
		if first.TypeAnn != nil {
			t.Fatalf("first type annotation = %T, want nil", first.TypeAnn)
		}
		second := program.Statements[1].(*ast.LetStatement)
		if _, ok := second.TypeAnn.(*ast.VecType); !ok {
			t.Fatalf("second type annotation = %T, want *ast.VecType", second.TypeAnn)
		}
	})

	t.Run("assignment and expression statements", func(t *testing.T) {
		src := "x = 1\nf(x)\nobj.field = 2\nxs[0] = 3\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 4 {
			t.Fatalf("statements = %d, want 4", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.AssignStatement); !ok {
			t.Fatalf("statement 0 = %T, want *ast.AssignStatement", program.Statements[0])
		}
		if _, ok := program.Statements[1].(*ast.ExprStatement); !ok {
			t.Fatalf("statement 1 = %T, want *ast.ExprStatement", program.Statements[1])
		}
		if _, ok := program.Statements[2].(*ast.AssignStatement); !ok {
			t.Fatalf("statement 2 = %T, want *ast.AssignStatement", program.Statements[2])
		}
		if _, ok := program.Statements[3].(*ast.AssignStatement); !ok {
			t.Fatalf("statement 3 = %T, want *ast.AssignStatement", program.Statements[3])
		}
	})

	t.Run("return break continue", func(t *testing.T) {
		src := "return\nreturn 1\nbreak\ncontinue\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 4 {
			t.Fatalf("statements = %d, want 4", len(program.Statements))
		}
		bare := program.Statements[0].(*ast.ReturnStatement)
		if bare.Value != nil {
			t.Fatalf("bare return value = %T, want nil", bare.Value)
		}
		valued := program.Statements[1].(*ast.ReturnStatement)
		if _, ok := valued.Value.(*ast.LiteralExpr); !ok {
			t.Fatalf("valued return value = %T, want literal", valued.Value)
		}
	})
}

func TestIfStatements(t *testing.T) {
	t.Run("else if chain flattened", func(t *testing.T) {
		src := "if x { a() } else if y { b() } else { c() }\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		ifStmt, ok := program.Statements[0].(*ast.IfStatement)
		if !ok {
			t.Fatalf("statement = %T, want *ast.IfStatement", program.Statements[0])
		}
		if len(ifStmt.Branches) != 2 {
			t.Fatalf("branches = %d, want 2", len(ifStmt.Branches))
		}
		if ifStmt.Else == nil {
			t.Fatal("else branch is nil")
		}
	})

	t.Run("opening brace on new line recovers body", func(t *testing.T) {
		src := "if x\n{\n    y = 1\n}\nlet z = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrOpeningBraceOnNewLine)
		ifStmt, ok := program.Statements[0].(*ast.IfStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.IfStatement", program.Statements[0])
		}
		if len(ifStmt.Branches[0].Body.Statements) != 1 {
			t.Fatalf("body statements = %d, want 1", len(ifStmt.Branches[0].Body.Statements))
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("missing body recovers next statement", func(t *testing.T) {
		src := "if x\nlet z = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		ifStmt, ok := program.Statements[0].(*ast.IfStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.IfStatement", program.Statements[0])
		}
		if _, ok := ifStmt.Branches[0].Body.Statements[0].(*ast.ErrorStatement); !ok {
			t.Fatalf("body = %T, want *ast.ErrorStatement", ifStmt.Branches[0].Body.Statements[0])
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("malformed condition still parses body", func(t *testing.T) {
		src := "if 1 +\n{\n    y = 2\n}\nlet z = 3\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		ifStmt := program.Statements[0].(*ast.IfStatement)
		binary, ok := ifStmt.Branches[0].Cond.(*ast.BinaryExpr)
		if !ok {
			t.Fatalf("cond = %T, want *ast.BinaryExpr", ifStmt.Branches[0].Cond)
		}
		if _, ok := binary.Right.(*ast.ErrorExpr); !ok {
			t.Fatalf("cond rhs = %T, want *ast.ErrorExpr", binary.Right)
		}
		if len(ifStmt.Branches[0].Body.Statements) != 1 {
			t.Fatalf("body statements = %d, want 1", len(ifStmt.Branches[0].Body.Statements))
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("unclosed body keeps parsed statements", func(t *testing.T) {
		src := "if x {\n    y = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnclosedDelimiter)
		ifStmt := program.Statements[0].(*ast.IfStatement)
		body := ifStmt.Branches[0].Body.Statements
		if len(body) != 2 {
			t.Fatalf("body statements = %d, want assignment plus error placeholder", len(body))
		}
		if _, ok := body[0].(*ast.AssignStatement); !ok {
			t.Fatalf("body statement 0 = %T, want *ast.AssignStatement", body[0])
		}
		if _, ok := body[1].(*ast.ErrorStatement); !ok {
			t.Fatalf("body statement 1 = %T, want *ast.ErrorStatement", body[1])
		}
		if len(p.diagnostics[0].Related) != 1 {
			t.Fatalf("related = %+v, want opener", p.diagnostics[0].Related)
		}
	})
}

func TestForStatements(t *testing.T) {
	t.Run("iterator infinite and condition forms", func(t *testing.T) {
		src := "for x in xs { a(x) }\nfor { break }\nfor i < 10 { i = i + 1 }\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 3 {
			t.Fatalf("statements = %d, want 3", len(program.Statements))
		}

		iter := program.Statements[0].(*ast.ForStatement)
		if iter.IterVar == nil || iter.IterVar.Text(src) != "x" {
			t.Fatalf("iter var = %+v, want x", iter.IterVar)
		}
		if _, ok := iter.Iterable.(*ast.IdentifierExpr); !ok {
			t.Fatalf("iterable = %T, want identifier", iter.Iterable)
		}
		if iter.Cond != nil {
			t.Fatalf("iterator cond = %T, want nil", iter.Cond)
		}

		infinite := program.Statements[1].(*ast.ForStatement)
		if infinite.Cond != nil || infinite.Iterable != nil || infinite.IterVar != nil {
			t.Fatalf("infinite loop header = %+v, want empty", infinite)
		}

		cond := program.Statements[2].(*ast.ForStatement)
		if cond.Cond == nil || cond.Iterable != nil || cond.IterVar != nil {
			t.Fatalf("condition loop header = %+v", cond)
		}
		if _, ok := cond.Cond.(*ast.BinaryExpr); !ok {
			t.Fatalf("cond = %T, want *ast.BinaryExpr", cond.Cond)
		}
	})

	t.Run("opening brace on new line for header", func(t *testing.T) {
		src := "for x in xs\n{\n    a(x)\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrOpeningBraceOnNewLine)
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.ForStatement); !ok {
			t.Fatalf("statement = %T, want *ast.ForStatement", program.Statements[0])
		}
	})

	t.Run("missing body recovers next statement", func(t *testing.T) {
		src := "for x in xs\nlet y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})
}

func TestStatementRecovery(t *testing.T) {
	t.Run("invalid assignment target", func(t *testing.T) {
		src := "f() = 1\nx = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrInvalidAssignTarget)
		first, ok := program.Statements[0].(*ast.AssignStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.AssignStatement", program.Statements[0])
		}
		if _, ok := first.Target.(*ast.ErrorExpr); !ok {
			t.Fatalf("target = %T, want *ast.ErrorExpr", first.Target)
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("missing terminator leaves next keyword statement", func(t *testing.T) {
		src := "let x = 1 let y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrMissingStatementTerminator)
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
		if _, ok := program.Statements[1].(*ast.LetStatement); !ok {
			t.Fatalf("statement 1 = %T, want *ast.LetStatement", program.Statements[1])
		}
	})

	t.Run("missing initializer poisons one let", func(t *testing.T) {
		src := "let x =\nlet y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		first, ok := program.Statements[0].(*ast.LetStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.LetStatement", program.Statements[0])
		}
		if _, ok := first.Value.(*ast.ErrorExpr); !ok {
			t.Fatalf("value = %T, want *ast.ErrorExpr", first.Value)
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
		if _, ok := program.Statements[1].(*ast.LetStatement); !ok {
			t.Fatalf("statement 1 = %T, want *ast.LetStatement", program.Statements[1])
		}
	})

	t.Run("malformed let statement recovers following statement", func(t *testing.T) {
		src := "let = 1\nlet y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if _, ok := program.Statements[0].(*ast.ErrorStatement); !ok {
			t.Fatalf("statement 0 = %T, want *ast.ErrorStatement", program.Statements[0])
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("empty grouping is poisoned but keeps following statement", func(t *testing.T) {
		src := "()\nlet y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		exprStmt, ok := program.Statements[0].(*ast.ExprStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.ExprStatement", program.Statements[0])
		}
		if _, ok := exprStmt.Value.(*ast.ErrorExpr); !ok {
			t.Fatalf("value = %T, want *ast.ErrorExpr", exprStmt.Value)
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("malformed type annotation keeps initializer", func(t *testing.T) {
		src := "let x Vec(Int = []\nlet y = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		first, ok := program.Statements[0].(*ast.LetStatement)
		if !ok {
			t.Fatalf("statement 0 = %T, want *ast.LetStatement", program.Statements[0])
		}
		if _, ok := first.TypeAnn.(*ast.ErrorType); !ok {
			t.Fatalf("type annotation = %T, want *ast.ErrorType", first.TypeAnn)
		}
		if _, ok := first.Value.(*ast.ArrayLiteralExpr); !ok {
			t.Fatalf("value = %T, want *ast.ArrayLiteralExpr", first.Value)
		}
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want 2", len(program.Statements))
		}
	})

	t.Run("struct literal in if header is treated as block opener", func(t *testing.T) {
		src := "if flag { x = 1 }\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		ifStmt := program.Statements[0].(*ast.IfStatement)
		if _, ok := ifStmt.Branches[0].Cond.(*ast.IdentifierExpr); !ok {
			t.Fatalf("cond = %T, want identifier", ifStmt.Branches[0].Cond)
		}
	})

	t.Run("parenthesized struct literal in header is allowed", func(t *testing.T) {
		src := "if (A { x = 1 }).x { y = 2 }\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		ifStmt := program.Statements[0].(*ast.IfStatement)
		if _, ok := ifStmt.Branches[0].Cond.(*ast.FieldAccessExpr); !ok {
			t.Fatalf("cond = %T, want field access", ifStmt.Branches[0].Cond)
		}
	})
}

func TestStatementTerminators(t *testing.T) {
	t.Run("one-line block accepts closing brace as implicit terminator", func(t *testing.T) {
		src := "if flag { x = 1 }\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("stray rbrace at top level is poisoned and skipped", func(t *testing.T) {
		src := "if flag { x = 1 } }\nlet y = 2\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Statements) != 3 {
			t.Fatalf("statements = %d, want if, error statement, let", len(program.Statements))
		}
		if _, ok := program.Statements[1].(*ast.ErrorStatement); !ok {
			t.Fatalf("statement 1 = %T, want *ast.ErrorStatement", program.Statements[1])
		}
		if _, ok := program.Statements[2].(*ast.LetStatement); !ok {
			t.Fatalf("statement 2 = %T, want *ast.LetStatement", program.Statements[2])
		}
	})

	t.Run("tokenizer inserted semicolon before eof is consumed", func(t *testing.T) {
		src := "let x = 1"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("header struct literal in nested array position is rejected", func(t *testing.T) {
		src := "if [A { x = 1 }] { y = 2 }\n"
		p, _ := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrStructLiteralInHeader)
	})
}
