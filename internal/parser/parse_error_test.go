package parser

import (
	"maki/internal/common"
	"maki/internal/tokenizer"
	"testing"
)

func TestParseErrorTitleAndDetails(t *testing.T) {
	tests := []struct {
		name        string
		kind        ParseError
		src         string
		span        common.Span
		wantTitle   string
		wantDetails string
	}{
		{
			name: "unexpected token",
			kind: ParseError{
				tag:      ParseErrUnexpectedToken,
				found:    "'let'",
				expected: "a type name",
			},
			wantTitle:   "Unexpected Token",
			wantDetails: "Unexpected 'let', expected a type name",
		},
		{
			name: "unexpected end of input",
			kind: ParseError{
				tag:      ParseErrUnexpectedEOF,
				found:    "end of input",
				expected: "'}'",
			},
			wantTitle:   "Unexpected End of Input",
			wantDetails: "Unexpected end of input, expected '}'",
		},
		{
			name: "missing statement terminator",
			kind: ParseError{
				tag:   ParseErrMissingStatementTerminator,
				found: "identifier 'y'",
			},
			wantTitle:   "Missing Statement Terminator",
			wantDetails: "Missing newline before identifier 'y'; each statement must be terminated by a newline",
		},
		{
			name:        "missing statement terminator without found",
			kind:        ParseError{tag: ParseErrMissingStatementTerminator},
			wantTitle:   "Missing Statement Terminator",
			wantDetails: "Missing newline before end of input; each statement must be terminated by a newline",
		},
		{
			name: "unclosed delimiter",
			kind: ParseError{
				tag:      ParseErrUnclosedDelimiter,
				context:  "(",
				expected: ")",
			},
			wantTitle:   "Unclosed Delimiter",
			wantDetails: "Unclosed '('; expected ')' before end of input",
		},
		{
			name:        "invalid assignment target",
			kind:        ParseError{tag: ParseErrInvalidAssignTarget},
			wantTitle:   "Invalid Assignment Target",
			wantDetails: "Invalid assignment target; expected an identifier, field access, or index expression",
		},
		{
			name: "opening brace on new line",
			kind: ParseError{
				tag:     ParseErrOpeningBraceOnNewLine,
				context: "if",
			},
			wantTitle:   "Misplaced Opening Brace",
			wantDetails: "Opening '{' must be on the same line as the if header",
		},
		{
			name:        "opening brace on new line without header",
			kind:        ParseError{tag: ParseErrOpeningBraceOnNewLine},
			wantTitle:   "Misplaced Opening Brace",
			wantDetails: "Opening '{' must be on the same line as its header",
		},
		{
			name: "struct literal in header",
			kind: ParseError{
				tag:     ParseErrStructLiteralInHeader,
				context: "for",
			},
			wantTitle:   "Misplaced Struct Literal",
			wantDetails: "Struct literals are not allowed in for headers; wrap the literal in parentheses",
		},
		{
			name:        "struct literal in header without context",
			kind:        ParseError{tag: ParseErrStructLiteralInHeader},
			wantTitle:   "Misplaced Struct Literal",
			wantDetails: "Struct literals are not allowed in if/for headers; wrap the literal in parentheses",
		},
		{
			name:        "unknown tag fallback",
			kind:        ParseError{tag: ParseErrorTag(255)},
			wantTitle:   "Syntax Error",
			wantDetails: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.kind.Title(); got != tt.wantTitle {
				t.Errorf("Title() = %q, want %q", got, tt.wantTitle)
			}
			if got := tt.kind.Details(tt.src, tt.span); got != tt.wantDetails {
				t.Errorf("Details() = %q, want %q", got, tt.wantDetails)
			}
		})
	}
}

func TestDescribeToken(t *testing.T) {
	src := "let x = 42 \"hello\""

	tests := []struct {
		name string
		tok  tokenizer.Token
		want string
	}{
		{
			name: "eof",
			tok:  tokenizer.Token{Tag: tokenizer.Eof},
			want: "end of input",
		},
		{
			name: "synthetic semicolon",
			tok:  tokenizer.Token{Tag: tokenizer.Semi},
			want: "newline",
		},
		{
			name: "error token",
			tok:  tokenizer.Token{Tag: tokenizer.Err},
			want: "an invalid token",
		},
		{
			name: "identifier",
			tok: tokenizer.Token{
				Tag:  tokenizer.Ident,
				Span: common.Span{Line: 1, Col: 1, Pos: 0, Len: 3},
			},
			want: "identifier 'let'",
		},
		{
			name: "integer literal",
			tok: tokenizer.Token{
				Tag:  tokenizer.IntLit,
				Span: common.Span{Line: 1, Col: 9, Pos: 8, Len: 2},
			},
			want: "integer literal '42'",
		},
		{
			name: "string literal",
			tok: tokenizer.Token{
				Tag:  tokenizer.StringLit,
				Span: common.Span{Line: 1, Col: 12, Pos: 11, Len: 7},
			},
			want: "string literal \"hello\"",
		},
		{
			name: "keyword",
			tok:  tokenizer.Token{Tag: tokenizer.LetKw},
			want: "'let'",
		},
		{
			name: "punctuation",
			tok:  tokenizer.Token{Tag: tokenizer.LParen},
			want: "'('",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := describeToken(tt.tok, src); got != tt.want {
				t.Errorf("describeToken() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseErrorConstructors(t *testing.T) {
	span := common.Span{Line: 2, Col: 3, Pos: 5, Len: 4}
	openerSpan := common.Span{Line: 1, Col: 8, Pos: 7, Len: 1}
	src := "abcdefghij"

	tests := []struct {
		name       string
		diag       common.Diag
		wantTag    ParseErrorTag
		wantExpect string
		wantFound  string
		wantCtx    string
	}{
		{
			name:       "unexpected token",
			diag:       unexpectedToken(tokenizer.Token{Tag: tokenizer.LetKw, Span: span}, src, "a type name"),
			wantTag:    ParseErrUnexpectedToken,
			wantExpect: "a type name",
			wantFound:  "'let'",
		},
		{
			name:       "unexpected eof",
			diag:       unexpectedToken(tokenizer.Token{Tag: tokenizer.Eof, Span: span}, src, "'}'"),
			wantTag:    ParseErrUnexpectedEOF,
			wantExpect: "'}'",
			wantFound:  "end of input",
		},
		{
			name:      "missing statement terminator",
			diag:      missingStatementTerminator(tokenizer.Token{Tag: tokenizer.Ident, Span: span}, src),
			wantTag:   ParseErrMissingStatementTerminator,
			wantFound: "identifier 'fghi'",
		},
		{
			name:       "unclosed delimiter",
			diag:       unclosedDelimiter(span, openerSpan, "(", ")"),
			wantTag:    ParseErrUnclosedDelimiter,
			wantExpect: ")",
			wantCtx:    "(",
		},
		{
			name:    "invalid assign target",
			diag:    invalidAssignTarget(span),
			wantTag: ParseErrInvalidAssignTarget,
		},
		{
			name:    "opening brace on new line",
			diag:    openingBraceOnNewLine(span, "if"),
			wantTag: ParseErrOpeningBraceOnNewLine,
			wantCtx: "if",
		},
		{
			name:    "struct literal in header",
			diag:    structLiteralInHeader(span, "for"),
			wantTag: ParseErrStructLiteralInHeader,
			wantCtx: "for",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.diag.Span != span {
				t.Errorf("span = %+v, want %+v", tt.diag.Span, span)
			}

			kind, ok := tt.diag.Kind.(ParseError)
			if !ok {
				t.Fatalf("kind = %T, want ParseError", tt.diag.Kind)
			}
			if kind.Tag() != tt.wantTag {
				t.Errorf("tag = %v, want %v", kind.Tag(), tt.wantTag)
			}
			if kind.expected != tt.wantExpect {
				t.Errorf("expected = %q, want %q", kind.expected, tt.wantExpect)
			}
			if kind.found != tt.wantFound {
				t.Errorf("found = %q, want %q", kind.found, tt.wantFound)
			}
			if kind.context != tt.wantCtx {
				t.Errorf("context = %q, want %q", kind.context, tt.wantCtx)
			}
		})
	}
}

func TestUnclosedDelimiterRelatedLocation(t *testing.T) {
	span := common.Span{Line: 3, Col: 1, Pos: 10}
	openerSpan := common.Span{Line: 1, Col: 8, Pos: 7, Len: 1}

	diag := unclosedDelimiter(span, openerSpan, "[", "]")

	if len(diag.Related) != 1 {
		t.Fatalf("related locations = %d, want 1", len(diag.Related))
	}
	if diag.Related[0].Span != openerSpan {
		t.Errorf("related span = %+v, want %+v", diag.Related[0].Span, openerSpan)
	}
	if got, want := diag.Related[0].Message, "'[' opened here"; got != want {
		t.Errorf("related message = %q, want %q", got, want)
	}
}
