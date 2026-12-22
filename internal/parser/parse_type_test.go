package parser

import (
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
	"testing"
)

func parseTestType(t *testing.T, src string) (*parser, ast.TypeExpr, error) {
	t.Helper()

	out := tokenizer.Tokenize(src)
	if len(out.Diagnostics) != 0 {
		t.Fatalf("tokenizer diagnostics for %q: %v", src, out.Diagnostics)
	}

	p := &parser{src: src, tokens: out.Tokens}
	typ, err := p.parseTypeExpr()
	if typ == nil {
		t.Fatalf("parseTypeExpr(%q) returned nil type", src)
	}
	return p, typ, err
}

func TestTypeExpressions(t *testing.T) {
	t.Run("primitives and named types", func(t *testing.T) {
		for _, name := range []string{"Int", "Bool", "String", "BuildConfig"} {
			_, typ, err := parseTestType(t, name)
			if err != nil {
				t.Fatalf("parseTypeExpr(%q) error = %v", name, err)
			}
			named, ok := typ.(*ast.NamedType)
			if !ok {
				t.Fatalf("type = %T, want *ast.NamedType", typ)
			}
			if got := named.NameSpan.Text(name); got != name {
				t.Fatalf("name = %q, want %q", got, name)
			}
		}
	})

	t.Run("nested vec", func(t *testing.T) {
		src := "Vec(Vec(String))"
		_, typ, err := parseTestType(t, src)
		if err != nil {
			t.Fatal(err)
		}
		outer, ok := typ.(*ast.VecType)
		if !ok {
			t.Fatalf("type = %T, want *ast.VecType", typ)
		}
		inner, ok := outer.Elem.(*ast.VecType)
		if !ok {
			t.Fatalf("elem = %T, want *ast.VecType", outer.Elem)
		}
		if _, ok := inner.Elem.(*ast.NamedType); !ok {
			t.Fatalf("inner elem = %T, want *ast.NamedType", inner.Elem)
		}
		span := typ.GetSpan()
		if got := span.Text(src); got != src {
			t.Fatalf("span text = %q, want %q", got, src)
		}
	})
}

func TestTypeExpressionErrors(t *testing.T) {
	t.Run("missing type", func(t *testing.T) {
		p, typ, err := parseTestType(t, "123")
		if err != parseAbort {
			t.Fatalf("error = %v, want parseAbort", err)
		}
		if _, ok := typ.(*ast.ErrorType); !ok {
			t.Fatalf("type = %T, want *ast.ErrorType", typ)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("vec without paren", func(t *testing.T) {
		p, typ, err := parseTestType(t, "Vec")
		if err != parseAbort {
			t.Fatalf("error = %v, want parseAbort", err)
		}
		if _, ok := typ.(*ast.ErrorType); !ok {
			t.Fatalf("type = %T, want *ast.ErrorType", typ)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("vec missing inner type keeps vec shape at closer", func(t *testing.T) {
		p, typ, err := parseTestType(t, "Vec()")
		if err != nil {
			t.Fatalf("error = %v, want recovered vec", err)
		}
		vec, ok := typ.(*ast.VecType)
		if !ok {
			t.Fatalf("type = %T, want *ast.VecType", typ)
		}
		if _, ok := vec.Elem.(*ast.ErrorType); !ok {
			t.Fatalf("elem = %T, want *ast.ErrorType", vec.Elem)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("vec unclosed at end of input", func(t *testing.T) {
		p, typ, err := parseTestType(t, "Vec(Int")
		if err != parseAbort {
			t.Fatalf("error = %v, want parseAbort", err)
		}
		if _, ok := typ.(*ast.ErrorType); !ok {
			t.Fatalf("type = %T, want *ast.ErrorType", typ)
		}
		wantDiagnosticTag(t, p, ParseErrUnclosedDelimiter)
		if len(p.diagnostics[0].Related) != 1 {
			t.Fatalf("related locations = %+v, want one opener", p.diagnostics[0].Related)
		}
	})

	t.Run("vec missing closer at outer boundary", func(t *testing.T) {
		p, typ, err := parseTestType(t, "Vec(Int =")
		if err != parseAbort {
			t.Fatalf("error = %v, want parseAbort", err)
		}
		if _, ok := typ.(*ast.ErrorType); !ok {
			t.Fatalf("type = %T, want *ast.ErrorType", typ)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
		if p.peek().Tag != tokenizer.Assign {
			t.Fatalf("current token = %v, want =", p.peek().Tag)
		}
	})
}
