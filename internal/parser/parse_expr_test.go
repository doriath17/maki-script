package parser

import (
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
	"testing"
)

func parseTestExpr(t *testing.T, src string) (*parser, ast.Expr, error) {
	t.Helper()

	out := tokenizer.Tokenize(src)
	if len(out.Diagnostics) != 0 {
		t.Fatalf("tokenizer diagnostics for %q: %v", src, out.Diagnostics)
	}

	p := &parser{src: src, tokens: out.Tokens}
	expr, err := p.parseExpr()
	if expr == nil {
		t.Fatalf("parseExpr(%q) returned nil expression", src)
	}
	return p, expr, err
}

func wantDiagnosticTag(t *testing.T, p *parser, want ParseErrorTag) {
	t.Helper()

	if len(p.diagnostics) != 1 {
		t.Fatalf("diagnostics = %d, want 1: %+v", len(p.diagnostics), p.diagnostics)
	}
	kind, ok := p.diagnostics[0].Kind.(ParseError)
	if !ok {
		t.Fatalf("diagnostic kind = %T, want ParseError", p.diagnostics[0].Kind)
	}
	if kind.Tag() != want {
		t.Fatalf("diagnostic tag = %v, want %v", kind.Tag(), want)
	}
}

func wantBinary(t *testing.T, expr ast.Expr, op ast.BinaryOp) *ast.BinaryExpr {
	t.Helper()

	binary, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expression = %T, want *ast.BinaryExpr", expr)
	}
	if binary.Op != op {
		t.Fatalf("binary op = %v, want %v", binary.Op, op)
	}
	return binary
}

func TestExpressionPrecedence(t *testing.T) {
	t.Run("logical and over or", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "a || b && c")
		if err != nil {
			t.Fatal(err)
		}
		or := wantBinary(t, expr, ast.OpOr)
		and := wantBinary(t, or.Right, ast.OpAnd)
		if _, ok := and.Left.(*ast.IdentifierExpr); !ok {
			t.Fatalf("and left = %T, want identifier", and.Left)
		}
	})

	t.Run("equality over comparison", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "a == b < c")
		if err != nil {
			t.Fatal(err)
		}
		eq := wantBinary(t, expr, ast.OpEq)
		wantBinary(t, eq.Right, ast.OpLt)
	})

	t.Run("arithmetic", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "a + b * c / d")
		if err != nil {
			t.Fatal(err)
		}
		add := wantBinary(t, expr, ast.OpAdd)
		div := wantBinary(t, add.Right, ast.OpDiv)
		wantBinary(t, div.Left, ast.OpMul)
	})
}

func TestExpressionAssociativity(t *testing.T) {
	tests := []struct {
		src string
		op  ast.BinaryOp
	}{
		{"a + b + c", ast.OpAdd},
		{"a * b * c", ast.OpMul},
		{"a - b - c", ast.OpSub},
		{"a / b / c", ast.OpDiv},
		{"a == b == c", ast.OpEq},
		{"a < b < c", ast.OpLt},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, expr, err := parseTestExpr(t, tt.src)
			if err != nil {
				t.Fatal(err)
			}
			outer := wantBinary(t, expr, tt.op)
			wantBinary(t, outer.Left, tt.op)
		})
	}
}

func TestElseFallback(t *testing.T) {
	_, expr, err := parseTestExpr(t, "a else b else c")
	if err != nil {
		t.Fatal(err)
	}
	outer, ok := expr.(*ast.FallbackExpr)
	if !ok {
		t.Fatalf("expression = %T, want *ast.FallbackExpr", expr)
	}
	inner, ok := outer.Value.(*ast.FallbackExpr)
	if !ok {
		t.Fatalf("outer value = %T, want *ast.FallbackExpr", outer.Value)
	}
	if _, ok := inner.Value.(*ast.IdentifierExpr); !ok {
		t.Fatalf("inner value = %T, want identifier", inner.Value)
	}
}

func TestPostfixExpressions(t *testing.T) {
	t.Run("fields and calls compose", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "a().b().c")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := expr.(*ast.FieldAccessExpr); !ok {
			t.Fatalf("expression = %T, want field access", expr)
		}
	})

	t.Run("grouped receiver keeps identifier span", func(t *testing.T) {
		src := "(a).b"
		_, expr, err := parseTestExpr(t, src)
		if err != nil {
			t.Fatal(err)
		}
		field, ok := expr.(*ast.FieldAccessExpr)
		if !ok {
			t.Fatalf("expression = %T, want field access", expr)
		}
		ident, ok := field.Target.(*ast.IdentifierExpr)
		if !ok {
			t.Fatalf("target = %T, want identifier", field.Target)
		}
		if got := ident.Span.Text(src); got != "a" {
			t.Fatalf("identifier text = %q, want %q", got, "a")
		}
	})
}

func TestCallArgumentRecovery(t *testing.T) {
	t.Run("malformed argument recovers at comma", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "foo(1 + , 2)")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered call", err)
		}
		call, ok := expr.(*ast.CallExpr)
		if !ok {
			t.Fatalf("expression = %T, want call", expr)
		}
		if len(call.Args) != 2 {
			t.Fatalf("args = %d, want 2", len(call.Args))
		}
		first := wantBinary(t, call.Args[0], ast.OpAdd)
		if _, ok := first.Right.(*ast.ErrorExpr); !ok {
			t.Fatalf("first arg right = %T, want *ast.ErrorExpr", first.Right)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("missing comma poisons the call", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "foo(1 2)")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered error expression", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want *ast.ErrorExpr", expr)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("unclosed call leaves outer boundary to caller", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "foo(1, 2\nlet y = 3")
		if err != parseAbort {
			t.Fatalf("parse error = %v, want parseAbort", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want *ast.ErrorExpr", expr)
		}
		if got := p.peek().Tag; got != tokenizer.Semi {
			t.Fatalf("current token = %v, want ;", got)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("trailing comma accepted", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "foo(1,)")
		if err != nil {
			t.Fatal(err)
		}
		if got := len(expr.(*ast.CallExpr).Args); got != 1 {
			t.Fatalf("args = %d, want 1", got)
		}
	})

	t.Run("leading comma is reported", func(t *testing.T) {
		p, _, err := parseTestExpr(t, "foo(, 1)")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered call", err)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})
}

func TestArrayLiteral(t *testing.T) {
	t.Run("parses expressions", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "[a + 1, f(), 2,]")
		if err != nil {
			t.Fatal(err)
		}
		array, ok := expr.(*ast.ArrayLiteralExpr)
		if !ok {
			t.Fatalf("expression = %T, want array", expr)
		}
		if len(array.Elements) != 3 {
			t.Fatalf("elements = %d, want 3", len(array.Elements))
		}
	})

	t.Run("malformed element keeps list shape", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "[1, 2 +, 3]")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered array", err)
		}
		array, ok := expr.(*ast.ArrayLiteralExpr)
		if !ok {
			t.Fatalf("expression = %T, want array", expr)
		}
		if len(array.Elements) != 3 {
			t.Fatalf("elements = %d, want 3", len(array.Elements))
		}
		poisoned := wantBinary(t, array.Elements[1], ast.OpAdd)
		if _, ok := poisoned.Right.(*ast.ErrorExpr); !ok {
			t.Fatalf("second element rhs = %T, want error", poisoned.Right)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})
}

func TestObjectLiteral(t *testing.T) {
	t.Run("parses fields", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "Box { label = name, dims = Size { w = 2 }, }")
		if err != nil {
			t.Fatal(err)
		}
		object, ok := expr.(*ast.ObjectLiteralExpr)
		if !ok {
			t.Fatalf("expression = %T, want object", expr)
		}
		if len(object.Fields) != 2 {
			t.Fatalf("fields = %d, want 2", len(object.Fields))
		}
	})

	t.Run("missing value poisons one field", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "A{x=}")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered object", err)
		}
		object, ok := expr.(*ast.ObjectLiteralExpr)
		if !ok {
			t.Fatalf("expression = %T, want object", expr)
		}
		if _, ok := object.Fields[0].Value.(*ast.ErrorExpr); !ok {
			t.Fatalf("field value = %T, want error", object.Fields[0].Value)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("missing equals poisons literal", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "A{x 1}")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered error expression", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want error", expr)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})

	t.Run("struct literals can be disabled for headers", func(t *testing.T) {
		src := "A { x = 1 }"
		out := tokenizer.Tokenize(src)
		p := &parser{src: src, tokens: out.Tokens}
		expr, err := p.parseExprWithoutStructLiterals()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := expr.(*ast.IdentifierExpr); !ok {
			t.Fatalf("expression = %T, want identifier", expr)
		}
		if p.peek().Tag != tokenizer.LBrace {
			t.Fatalf("current token = %v, want {", p.peek().Tag)
		}
	})

	t.Run("parentheses re-enable struct literals in headers", func(t *testing.T) {
		src := "(A { x = 1 }).x"
		out := tokenizer.Tokenize(src)
		p := &parser{src: src, tokens: out.Tokens}
		p.disallowStructLiterals = true
		expr, err := p.parseExpr()
		if err != nil {
			t.Fatal(err)
		}
		field, ok := expr.(*ast.FieldAccessExpr)
		if !ok {
			t.Fatalf("expression = %T, want field access", expr)
		}
		if _, ok := field.Target.(*ast.ObjectLiteralExpr); !ok {
			t.Fatalf("field target = %T, want object", field.Target)
		}
	})
}

func TestLiteralParsing(t *testing.T) {
	t.Run("integer separators", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "1_000")
		if err != nil {
			t.Fatal(err)
		}
		literal := expr.(*ast.LiteralExpr)
		if literal.Kind != ast.LitInt || literal.Int != 1000 {
			t.Fatalf("literal = %+v", literal)
		}
	})

	t.Run("integer overflow is poisoned", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "9223372036854775808")
		if err != parseAbort {
			t.Fatalf("parse error = %v, want parseAbort", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want error", expr)
		}
		wantDiagnosticTag(t, p, ParseErrInvalidLiteral)
	})

	t.Run("string escapes", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, `"a\nb\t\\\""`)
		if err != nil {
			t.Fatal(err)
		}
		literal := expr.(*ast.LiteralExpr)
		if literal.Kind != ast.LitString || literal.String != "a\nb\t\\\"" {
			t.Fatalf("literal = %+v", literal)
		}
	})

	t.Run("invalid string escape is poisoned", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, `"\q"`)
		if err != parseAbort {
			t.Fatalf("parse error = %v, want parseAbort", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want error", expr)
		}
		wantDiagnosticTag(t, p, ParseErrInvalidLiteral)
	})

	t.Run("empty grouping is poisoned", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "()")
		if err != nil {
			t.Fatalf("parse error = %v, want recovered error expression", err)
		}
		if _, ok := expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("expression = %T, want error", expr)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedToken)
	})
}

func TestUnaryAndBinaryErrors(t *testing.T) {
	t.Run("unary nests right", func(t *testing.T) {
		_, expr, err := parseTestExpr(t, "!-a")
		if err != nil {
			t.Fatal(err)
		}
		not := expr.(*ast.UnaryExpr)
		if not.Op != ast.OpNot {
			t.Fatalf("outer op = %v, want !", not.Op)
		}
		neg := not.Expr.(*ast.UnaryExpr)
		if neg.Op != ast.OpNeg {
			t.Fatalf("inner op = %v, want -", neg.Op)
		}
	})

	t.Run("missing operand keeps poisoned unary", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "!")
		if err != parseAbort {
			t.Fatalf("parse error = %v, want parseAbort", err)
		}
		unary, ok := expr.(*ast.UnaryExpr)
		if !ok {
			t.Fatalf("expression = %T, want unary", expr)
		}
		if _, ok := unary.Expr.(*ast.ErrorExpr); !ok {
			t.Fatalf("unary operand = %T, want error", unary.Expr)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedEOF)
	})

	t.Run("missing addition rhs is poisoned", func(t *testing.T) {
		p, expr, err := parseTestExpr(t, "a +")
		if err != parseAbort {
			t.Fatalf("parse error = %v, want parseAbort", err)
		}
		binary := wantBinary(t, expr, ast.OpAdd)
		if _, ok := binary.Right.(*ast.ErrorExpr); !ok {
			t.Fatalf("rhs = %T, want error", binary.Right)
		}
		wantDiagnosticTag(t, p, ParseErrUnexpectedEOF)
	})
}

func TestUnclosedGroupingDiagnostic(t *testing.T) {
	p, expr, err := parseTestExpr(t, "(a")
	if err != parseAbort {
		t.Fatalf("parse error = %v, want parseAbort", err)
	}
	if _, ok := expr.(*ast.ErrorExpr); !ok {
		t.Fatalf("expression = %T, want error", expr)
	}
	wantDiagnosticTag(t, p, ParseErrUnclosedDelimiter)

	diag := p.diagnostics[0]
	if len(diag.Related) != 1 || diag.Related[0].Span.Line != 1 {
		t.Fatalf("related locations = %+v", diag.Related)
	}
}
