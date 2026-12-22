package parser

import (
	"maki/internal/parser/ast"
	"testing"
)

func TestStructDeclarations(t *testing.T) {
	t.Run("fields and nested vec type", func(t *testing.T) {
		src := "def Config {\n    std String\n    flags Vec(String)\n}\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Types) != 1 {
			t.Fatalf("types = %d, want 1", len(program.Types))
		}
		def, ok := program.Types[0].(*ast.StructTypeDef)
		if !ok {
			t.Fatalf("type = %T, want *ast.StructTypeDef", program.Types[0])
		}
		if got := def.NameSpan.Text(src); got != "Config" {
			t.Fatalf("name = %q, want Config", got)
		}
		if len(def.Fields) != 2 {
			t.Fatalf("fields = %d, want 2", len(def.Fields))
		}
		if _, ok := def.Fields[1].TypeAnn.(*ast.VecType); !ok {
			t.Fatalf("field 1 type = %T, want *ast.VecType", def.Fields[1].TypeAnn)
		}
	})

	t.Run("missing field type keeps struct with poisoned type", func(t *testing.T) {
		src := "def S {\n    x\n    y Int\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		def, ok := program.Types[0].(*ast.StructTypeDef)
		if !ok {
			t.Fatalf("type = %T, want *ast.StructTypeDef", program.Types[0])
		}
		if len(def.Fields) != 2 {
			t.Fatalf("fields = %d, want 2", len(def.Fields))
		}
		if _, ok := def.Fields[0].TypeAnn.(*ast.ErrorType); !ok {
			t.Fatalf("field 0 type = %T, want *ast.ErrorType", def.Fields[0].TypeAnn)
		}
	})

	t.Run("missing field name poisons declaration", func(t *testing.T) {
		src := "def S {\n    123\n    y Int\n}\nlet x = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if _, ok := program.Types[0].(*ast.ErrorTypeDef); !ok {
			t.Fatalf("type = %T, want *ast.ErrorTypeDef", program.Types[0])
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("two fields on one line reports missing terminator", func(t *testing.T) {
		src := "def S { x Int y Bool }\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrMissingStatementTerminator)
		def, ok := program.Types[0].(*ast.StructTypeDef)
		if !ok {
			t.Fatalf("type = %T, want *ast.StructTypeDef", program.Types[0])
		}
		if len(def.Fields) != 2 {
			t.Fatalf("fields = %d, want 2", len(def.Fields))
		}
	})

	t.Run("unclosed struct", func(t *testing.T) {
		src := "def S {\n    x Int\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnclosedDelimiter)
		if _, ok := program.Types[0].(*ast.ErrorTypeDef); !ok {
			t.Fatalf("type = %T, want *ast.ErrorTypeDef", program.Types[0])
		}
		if len(p.diagnostics[0].Related) != 1 {
			t.Fatalf("related = %+v, want opener", p.diagnostics[0].Related)
		}
	})

	t.Run("missing closer before next statement", func(t *testing.T) {
		src := "def S {\n    x Int\nlet y = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if _, ok := program.Types[0].(*ast.ErrorTypeDef); !ok {
			t.Fatalf("type = %T, want *ast.ErrorTypeDef", program.Types[0])
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("opening brace on new line", func(t *testing.T) {
		src := "def S\n{\n    x Int\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrOpeningBraceOnNewLine)
		if _, ok := program.Types[0].(*ast.StructTypeDef); !ok {
			t.Fatalf("type = %T, want *ast.StructTypeDef", program.Types[0])
		}
	})
}

func TestFunctionDeclarations(t *testing.T) {
	t.Run("params trailing comma and return type", func(t *testing.T) {
		src := "def build(a String, b Int,) String {\n    return a\n}\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1", len(program.Functions))
		}
		fn := program.Functions[0]
		if len(fn.Params) != 2 {
			t.Fatalf("params = %d, want 2", len(fn.Params))
		}
		if fn.ReturnType == nil {
			t.Fatal("return type is nil")
		}
		if len(fn.Body.Statements) != 1 {
			t.Fatalf("body statements = %d, want 1", len(fn.Body.Statements))
		}
	})

	t.Run("no params and no return type", func(t *testing.T) {
		src := "def run() {\n}\n"
		p, program := parseTestProgram(t, src)
		if len(p.diagnostics) != 0 {
			t.Fatalf("diagnostics = %+v", p.diagnostics)
		}
		fn := program.Functions[0]
		if len(fn.Params) != 0 || fn.ReturnType != nil {
			t.Fatalf("fn = %+v, want empty header", fn)
		}
	})

	t.Run("missing param type keeps parameter poisoned", func(t *testing.T) {
		src := "def f(x) {\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		fn := program.Functions[0]
		if len(fn.Params) != 1 {
			t.Fatalf("params = %d, want 1", len(fn.Params))
		}
		if _, ok := fn.Params[0].TypeAnn.(*ast.ErrorType); !ok {
			t.Fatalf("param type = %T, want *ast.ErrorType", fn.Params[0].TypeAnn)
		}
	})

	t.Run("missing param name recovers to body", func(t *testing.T) {
		src := "def f(123) {\n}\nlet x = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1", len(program.Functions))
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("unclosed params", func(t *testing.T) {
		src := "def f("
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnclosedDelimiter)
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1 poisoned function", len(program.Functions))
		}
		if len(p.diagnostics[0].Related) != 1 {
			t.Fatalf("related = %+v, want opener", p.diagnostics[0].Related)
		}
	})

	t.Run("params unclosed before next statement", func(t *testing.T) {
		src := "def f(x Int\nlet y = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1", len(program.Functions))
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})

	t.Run("opening brace on new line", func(t *testing.T) {
		src := "def f()\n{\n    return\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrOpeningBraceOnNewLine)
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1", len(program.Functions))
		}
		if len(program.Functions[0].Body.Statements) != 1 {
			t.Fatalf("body statements = %d, want 1", len(program.Functions[0].Body.Statements))
		}
	})

	t.Run("malformed return type does not cascade", func(t *testing.T) {
		src := "def f() Vec {\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Functions) != 1 {
			t.Fatalf("functions = %d, want 1", len(program.Functions))
		}
		if _, ok := program.Functions[0].ReturnType.(*ast.ErrorType); !ok {
			t.Fatalf("return type = %T, want *ast.ErrorType", program.Functions[0].ReturnType)
		}
	})

	t.Run("malformed def header recovers at next line", func(t *testing.T) {
		src := "def 123 {}\nlet x = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
	})
}
