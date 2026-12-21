package tokenizer

import (
	"maki/internal/common"
	"testing"
)

func TestTokenErrorTitleAndDetails(t *testing.T) {
	tests := []struct {
		name        string
		kind        TokenError
		src         string
		span        common.Span
		wantTitle   string
		wantDetails string
	}{
		{
			name:        "unexpected character",
			kind:        TokenError{tag: TokenErrUnexpectedChar, expected: "&&"},
			src:         "&",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 1},
			wantTitle:   "Unexpected Character",
			wantDetails: "Unexpected '&', expected '&&'",
		},
		{
			name:        "unexpected end of input",
			kind:        TokenError{tag: TokenErrUnexpectedChar, expected: "&&"},
			src:         "",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 0},
			wantTitle:   "Unexpected Character",
			wantDetails: "Unexpected end of input, expected '&&'",
		},
		{
			name:        "unsupported character",
			kind:        TokenError{tag: TokenErrUnsupportedChar},
			src:         "@",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 1},
			wantTitle:   "Unsupported Character",
			wantDetails: "Unsupported character '@'",
		},
		{
			name:        "non-ascii character",
			kind:        TokenError{tag: TokenErrNonASCII},
			src:         "é",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 2},
			wantTitle:   "Non-ASCII Character",
			wantDetails: "Non-ASCII character 'é'",
		},
		{
			name:        "invalid literal",
			kind:        TokenError{tag: TokenErrInvalidLit},
			src:         "1.5",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 3},
			wantTitle:   "Invalid Literal",
			wantDetails: "Invalid literal '1.5'",
		},
		{
			name:        "invalid identifier",
			kind:        TokenError{tag: TokenErrInvalidIdent},
			src:         "abc",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 3},
			wantTitle:   "Invalid Identifier",
			wantDetails: "Invalid identifier 'abc'",
		},
		{
			name:        "unknown tag fallback",
			kind:        TokenError{tag: TokenErrorTag(255)},
			src:         "x",
			span:        common.Span{Line: 1, Col: 1, Pos: 0, Len: 1},
			wantTitle:   "Lexical Error",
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

func TestTokenErrorConstructors(t *testing.T) {
	span := common.Span{Line: 2, Col: 3, Pos: 5, Len: 2}

	tests := []struct {
		name       string
		diag       common.Diag
		wantTag    TokenErrorTag
		wantCause  string
		wantExpect string
	}{
		{
			name:       "unexpected character",
			diag:       unexpectedChar(span, "&&"),
			wantTag:    TokenErrUnexpectedChar,
			wantExpect: "&&",
		},
		{
			name:    "unsupported character",
			diag:    unsupportedChar(span),
			wantTag: TokenErrUnsupportedChar,
		},
		{
			name:    "non-ascii character",
			diag:    nonASCII(span),
			wantTag: TokenErrNonASCII,
		},
		{
			name:    "invalid literal without cause",
			diag:    invalidLit(span, ""),
			wantTag: TokenErrInvalidLit,
		},
		{
			name:      "invalid literal with cause",
			diag:      invalidLit(span, "bad literal"),
			wantTag:   TokenErrInvalidLit,
			wantCause: "bad literal",
		},
		{
			name:    "invalid identifier without cause",
			diag:    invalidIdent(span, ""),
			wantTag: TokenErrInvalidIdent,
		},
		{
			name:      "invalid identifier with cause",
			diag:      invalidIdent(span, "bad identifier"),
			wantTag:   TokenErrInvalidIdent,
			wantCause: "bad identifier",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.diag.Span != span {
				t.Errorf("span = %+v, want %+v", tt.diag.Span, span)
			}
			if tt.diag.Cause != tt.wantCause {
				t.Errorf("cause = %q, want %q", tt.diag.Cause, tt.wantCause)
			}

			kind, ok := tt.diag.Kind.(TokenError)
			if !ok {
				t.Fatalf("kind = %T, want TokenError", tt.diag.Kind)
			}
			if kind.Tag() != tt.wantTag {
				t.Errorf("tag = %v, want %v", kind.Tag(), tt.wantTag)
			}
			if kind.expected != tt.wantExpect {
				t.Errorf("expected = %q, want %q", kind.expected, tt.wantExpect)
			}
		})
	}
}
