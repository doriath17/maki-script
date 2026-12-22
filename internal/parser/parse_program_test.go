package parser

import (
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
	"testing"
)

func parseTestProgram(t *testing.T, src string) (*parser, ast.Program) {
	t.Helper()

	out := tokenizer.Tokenize(src)
	if len(out.Diagnostics) != 0 {
		t.Fatalf("tokenizer diagnostics for %q: %v", src, out.Diagnostics)
	}

	p := &parser{src: src, tokens: out.Tokens}
	program := p.parseProgram()
	if !p.isAtEnd() {
		t.Fatalf("parser stopped at %v for %q", p.peek().Tag, src)
	}
	return p, program
}

func wantDiagnosticTags(t *testing.T, p *parser, want ...ParseErrorTag) {
	t.Helper()

	if len(p.diagnostics) != len(want) {
		t.Fatalf("diagnostics = %d, want %d: %+v", len(p.diagnostics), len(want), p.diagnostics)
	}
	for i, tag := range want {
		kind, ok := p.diagnostics[i].Kind.(ParseError)
		if !ok {
			t.Fatalf("diagnostic %d kind = %T, want ParseError", i, p.diagnostics[i].Kind)
		}
		if kind.Tag() != tag {
			t.Fatalf("diagnostic %d tag = %v, want %v", i, kind.Tag(), tag)
		}
	}
}

func TestParseEmptyProgram(t *testing.T) {
	p, program := parseTestProgram(t, "")
	if len(p.diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v", p.diagnostics)
	}
	if len(program.Statements) != 0 || len(program.Types) != 0 || len(program.Functions) != 0 {
		t.Fatalf("program = %+v, want empty", program)
	}
}

func TestParseProgramSeparatesDeclarationsAndStatements(t *testing.T) {
	src := `def BuildConfig {
    std String
    flags Vec(String)
}

def build_cmd(compiler String, cfg BuildConfig) String {
    return compiler
}

let compiler = "clang++"
print(compiler)
`
	p, program := parseTestProgram(t, src)
	if len(p.diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v", p.diagnostics)
	}
	if len(program.Types) != 1 {
		t.Fatalf("types = %d, want 1", len(program.Types))
	}
	if len(program.Functions) != 1 {
		t.Fatalf("functions = %d, want 1", len(program.Functions))
	}
	if len(program.Statements) != 2 {
		t.Fatalf("statements = %d, want 2", len(program.Statements))
	}
	if _, ok := program.Statements[0].(*ast.LetStatement); !ok {
		t.Fatalf("statement 0 = %T, want *ast.LetStatement", program.Statements[0])
	}
	if _, ok := program.Statements[1].(*ast.ExprStatement); !ok {
		t.Fatalf("statement 1 = %T, want *ast.ExprStatement", program.Statements[1])
	}
}

func TestParseProgramRecoversAcrossDeclarationsAndStatements(t *testing.T) {
	t.Run("malformed declaration then statement", func(t *testing.T) {
		src := "def 123 {}\nlet x = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Types) != 1 {
			t.Fatalf("types = %d, want 1 poisoned declaration", len(program.Types))
		}
		if _, ok := program.Types[0].(*ast.ErrorTypeDef); !ok {
			t.Fatalf("type = %T, want *ast.ErrorTypeDef", program.Types[0])
		}
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.LetStatement); !ok {
			t.Fatalf("statement = %T, want *ast.LetStatement", program.Statements[0])
		}
	})

	t.Run("malformed statement then declaration", func(t *testing.T) {
		src := "let = 1\n\ndef S {\n    x Int\n}\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Statements) != 1 {
			t.Fatalf("statements = %d, want 1 poisoned statement", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.ErrorStatement); !ok {
			t.Fatalf("statement = %T, want *ast.ErrorStatement", program.Statements[0])
		}
		if len(program.Types) != 1 {
			t.Fatalf("types = %d, want 1", len(program.Types))
		}
	})

	t.Run("stray top-level token", func(t *testing.T) {
		src := ")\nlet x = 1\n"
		p, program := parseTestProgram(t, src)
		wantDiagnosticTags(t, p, ParseErrUnexpectedToken)
		if len(program.Statements) != 2 {
			t.Fatalf("statements = %d, want error statement plus let", len(program.Statements))
		}
		if _, ok := program.Statements[0].(*ast.ErrorStatement); !ok {
			t.Fatalf("statement 0 = %T, want *ast.ErrorStatement", program.Statements[0])
		}
		if _, ok := program.Statements[1].(*ast.LetStatement); !ok {
			t.Fatalf("statement 1 = %T, want *ast.LetStatement", program.Statements[1])
		}
	})
}

func TestParseMalformedInputsTerminate(t *testing.T) {
	sources := []string{
		"if",
		"for",
		"if x",
		"for x in",
		"def",
		"def S {",
		"def f(",
		"def f(x Int",
		"let",
		"let x =",
		"let x [",
		"x.",
		"x[",
		"x[1",
		"if x { else }",
		"for { ) }",
		"}",
		"{",
		"else {}",
		"return +",
		"break +",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			p, _ := parseTestProgram(t, src)
			if len(p.diagnostics) == 0 {
				t.Fatalf("expected a diagnostic for malformed source %q", src)
			}
		})
	}
}

func TestParseProgramPublicEntryPoint(t *testing.T) {
	program, diagnostics := Parse("let x = 1\n")
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v", diagnostics)
	}
	if len(program.Statements) != 1 {
		t.Fatalf("statements = %d, want 1", len(program.Statements))
	}

	program, diagnostics = Parse("let = 1\n")
	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %d, want 1", len(diagnostics))
	}
	if len(program.Statements) != 1 {
		t.Fatalf("poisoned statements = %d, want 1", len(program.Statements))
	}
}
