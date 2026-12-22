package tokenizer

import (
	"maki/internal/common"
	"reflect"
	"slices"
	"testing"
)

func tok(tag TokenTag, line, col, pos, length uint) Token {
	return Token{
		Tag: tag,
		Span: common.Span{
			Line: line,
			Col:  col,
			Pos:  pos,
			Len:  length,
		},
	}
}

func assertTokens(t *testing.T, got, want []Token) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tokens = %+v, want %+v", got, want)
	}
}

func assertTokenTags(t *testing.T, got []Token, want ...TokenTag) {
	t.Helper()

	gotTags := make([]TokenTag, len(got))
	for i, token := range got {
		gotTags[i] = token.Tag
	}

	if !slices.Equal(gotTags, want) {
		t.Fatalf("token tags = %v, want %v (tokens: %+v)", gotTags, want, got)
	}
}

func assertNoDiagnostics(t *testing.T, diags []common.Diag) {
	t.Helper()

	if len(diags) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diags)
	}
}

type wantDiagnostic struct {
	tag   TokenErrorTag
	span  common.Span
	cause string
}

func assertDiagnostics(t *testing.T, got []common.Diag, want ...wantDiagnostic) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("diagnostic count = %d, want %d (%+v)", len(got), len(want), got)
	}

	for i, w := range want {
		d := got[i]
		kind, ok := d.Kind.(TokenError)
		if !ok {
			t.Fatalf("diagnostic %d kind = %T, want TokenError", i, d.Kind)
		}
		if kind.Tag() != w.tag {
			t.Errorf("diagnostic %d tag = %v, want %v", i, kind.Tag(), w.tag)
		}
		if d.Span != w.span {
			t.Errorf("diagnostic %d span = %+v, want %+v", i, d.Span, w.span)
		}
		if d.Cause != w.cause {
			t.Errorf("diagnostic %d cause = %q, want %q", i, d.Cause, w.cause)
		}
	}
}

func TestTokenizeEmptyAndWhitespace(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Token
	}{
		{
			name: "empty input",
			src:  "",
			want: []Token{tok(Eof, 1, 1, 0, 0)},
		},
		{
			name: "spaces",
			src:  "   ",
			want: []Token{tok(Eof, 1, 4, 3, 0)},
		},
		{
			name: "tabs",
			src:  "\t\t",
			want: []Token{tok(Eof, 1, 3, 2, 0)},
		},
		{
			name: "newlines",
			src:  "\n\n",
			want: []Token{tok(Eof, 3, 1, 2, 0)},
		},
		{
			name: "comment only",
			src:  "// only a comment",
			want: []Token{tok(Eof, 1, 18, 17, 0)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := Tokenize(tt.src)

			assertTokens(t, out.Tokens, tt.want)
			assertNoDiagnostics(t, out.Diagnostics)
		})
	}
}

func TestTokenizeTokenKinds(t *testing.T) {
	t.Run("keywords", func(t *testing.T) {
		src := "def let for if else in return break continue true false def"
		out := Tokenize(src)

		assertTokenTags(t, out.Tokens,
			DefKw, LetKw, ForKw, IfKw, ElseKw, InKw,
			ReturnKw, BreakKw, ContinueKw, TrueKw, FalseKw, DefKw,
			Eof,
		)
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("identifiers", func(t *testing.T) {
		src := "iffy truex _x a1 Z_9 ."
		out := Tokenize(src)

		assertTokenTags(t, out.Tokens, Ident, Ident, Ident, Ident, Ident, Dot, Eof)
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("symbols and operators", func(t *testing.T) {
		src := "( ) { } [ ] , . = == != ! < <= > >= && || + - * / %"
		out := Tokenize(src)

		assertTokenTags(t, out.Tokens,
			LParen, RParen, LBrace, RBrace, LBracket, RBracket,
			Comma, Dot, Assign, Eq, Ne, Bang, Lt, Le, Gt, Ge,
			AndAnd, OrOr, Plus, Minus, Asterisk, Slash, Percent,
			Eof,
		)
		assertNoDiagnostics(t, out.Diagnostics)
	})
}

func TestTokenizeSpansAndPositions(t *testing.T) {
	t.Run("ascii with newline", func(t *testing.T) {
		out := Tokenize("let x = 42\n")

		assertTokens(t, out.Tokens, []Token{
			tok(LetKw, 1, 1, 0, 3),
			tok(Ident, 1, 5, 4, 1),
			tok(Assign, 1, 7, 6, 1),
			tok(LitInt, 1, 9, 8, 2),
			tok(Semi, 1, 11, 10, 0),
			tok(Eof, 2, 1, 11, 0),
		})
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("crlf is one newline", func(t *testing.T) {
		out := Tokenize("x\r\ny")

		assertTokens(t, out.Tokens, []Token{
			tok(Ident, 1, 1, 0, 1),
			tok(Semi, 1, 2, 1, 0),
			tok(Ident, 2, 1, 3, 1),
			tok(Semi, 2, 2, 4, 0),
			tok(Eof, 2, 2, 4, 0),
		})
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("tab counts as one column", func(t *testing.T) {
		out := Tokenize("\tx")

		assertTokens(t, out.Tokens, []Token{
			tok(Ident, 1, 2, 1, 1),
			tok(Semi, 1, 3, 2, 0),
			tok(Eof, 1, 3, 2, 0),
		})
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("multibyte character spans bytes", func(t *testing.T) {
		out := Tokenize("éx")

		assertTokens(t, out.Tokens, []Token{
			tok(Err, 1, 1, 0, 2),
			tok(Ident, 1, 2, 2, 1),
			tok(Semi, 1, 3, 3, 0),
			tok(Eof, 1, 3, 3, 0),
		})
		assertDiagnostics(t, out.Diagnostics, wantDiagnostic{
			tag:  TokenErrNonASCII,
			span: common.Span{Line: 1, Col: 1, Pos: 0, Len: 2},
		})
	})
}

func TestTokenizeAutomaticSemicolonInsertion(t *testing.T) {
	t.Run("eligible tokens", func(t *testing.T) {
		tests := []struct {
			name string
			src  string
			want []TokenTag
		}{
			{name: "identifier", src: "x\n", want: []TokenTag{Ident, Semi, Eof}},
			{name: "integer literal", src: "1\n", want: []TokenTag{LitInt, Semi, Eof}},
			{name: "string literal", src: "\"s\"\n", want: []TokenTag{LitString, Semi, Eof}},
			{name: "true", src: "true\n", want: []TokenTag{TrueKw, Semi, Eof}},
			{name: "false", src: "false\n", want: []TokenTag{FalseKw, Semi, Eof}},
			{name: "right parenthesis", src: "(x)\n", want: []TokenTag{LParen, Ident, RParen, Semi, Eof}},
			{name: "right bracket", src: "[x]\n", want: []TokenTag{LBracket, Ident, RBracket, Semi, Eof}},
			{name: "right brace", src: "{}\n", want: []TokenTag{LBrace, RBrace, Semi, Eof}},
			{name: "return", src: "return\n", want: []TokenTag{ReturnKw, Semi, Eof}},
			{name: "break", src: "break\n", want: []TokenTag{BreakKw, Semi, Eof}},
			{name: "continue", src: "continue\n", want: []TokenTag{ContinueKw, Semi, Eof}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out := Tokenize(tt.src)

				assertTokenTags(t, out.Tokens, tt.want...)
				assertNoDiagnostics(t, out.Diagnostics)
			})
		}
	})

	t.Run("ineligible tokens", func(t *testing.T) {
		tests := []struct {
			name string
			src  string
			want []TokenTag
		}{
			{name: "def", src: "def\n", want: []TokenTag{DefKw, Eof}},
			{name: "let", src: "let\n", want: []TokenTag{LetKw, Eof}},
			{name: "for", src: "for\n", want: []TokenTag{ForKw, Eof}},
			{name: "if", src: "if\n", want: []TokenTag{IfKw, Eof}},
			{name: "else", src: "else\n", want: []TokenTag{ElseKw, Eof}},
			{name: "in", src: "in\n", want: []TokenTag{InKw, Eof}},
			{name: "left parenthesis", src: "(\n", want: []TokenTag{LParen, Eof}},
			{name: "left brace", src: "{\n", want: []TokenTag{LBrace, Eof}},
			{name: "left bracket", src: "[\n", want: []TokenTag{LBracket, Eof}},
			{name: "comma", src: ",\n", want: []TokenTag{Comma, Eof}},
			{name: "dot", src: ".\n", want: []TokenTag{Dot, Eof}},
			{name: "assign", src: "=\n", want: []TokenTag{Assign, Eof}},
			{name: "equal", src: "==\n", want: []TokenTag{Eq, Eof}},
			{name: "not equal", src: "!=\n", want: []TokenTag{Ne, Eof}},
			{name: "bang", src: "!\n", want: []TokenTag{Bang, Eof}},
			{name: "less", src: "<\n", want: []TokenTag{Lt, Eof}},
			{name: "less equal", src: "<=\n", want: []TokenTag{Le, Eof}},
			{name: "greater", src: ">\n", want: []TokenTag{Gt, Eof}},
			{name: "greater equal", src: ">=\n", want: []TokenTag{Ge, Eof}},
			{name: "and", src: "&&\n", want: []TokenTag{AndAnd, Eof}},
			{name: "or", src: "||\n", want: []TokenTag{OrOr, Eof}},
			{name: "plus", src: "+\n", want: []TokenTag{Plus, Eof}},
			{name: "minus", src: "-\n", want: []TokenTag{Minus, Eof}},
			{name: "asterisk", src: "*\n", want: []TokenTag{Asterisk, Eof}},
			{name: "slash", src: "/\n", want: []TokenTag{Slash, Eof}},
			{name: "percent", src: "%\n", want: []TokenTag{Percent, Eof}},
			{name: "error token", src: ";\n", want: []TokenTag{Err, Eof}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out := Tokenize(tt.src)

				assertTokenTags(t, out.Tokens, tt.want...)
			})
		}
	})

	t.Run("inserts at eof", func(t *testing.T) {
		out := Tokenize("x")

		assertTokens(t, out.Tokens, []Token{
			tok(Ident, 1, 1, 0, 1),
			tok(Semi, 1, 2, 1, 0),
			tok(Eof, 1, 2, 1, 0),
		})
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("leading and blank newlines", func(t *testing.T) {
		out := Tokenize("\n\nx\n\n\n")

		assertTokenTags(t, out.Tokens, Ident, Semi, Eof)
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("noneligible token does not leak across newline", func(t *testing.T) {
		out := Tokenize(".\nx")

		assertTokenTags(t, out.Tokens, Dot, Ident, Semi, Eof)
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("comment preserves newline for insertion", func(t *testing.T) {
		out := Tokenize("x // note\ny")

		assertTokenTags(t, out.Tokens, Ident, Semi, Ident, Semi, Eof)
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("comment at eof still inserts terminator", func(t *testing.T) {
		out := Tokenize("x // note")

		assertTokenTags(t, out.Tokens, Ident, Semi, Eof)
		assertNoDiagnostics(t, out.Diagnostics)
	})
}

func TestTokenizeComments(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []TokenTag
	}{
		{
			name: "multiple comments",
			src:  "x // first\n// second\ny",
			want: []TokenTag{Ident, Semi, Ident, Semi, Eof},
		},
		{
			name: "comment ignores punctuation and quotes",
			src:  "// \"unterminated ; @ &\nx",
			want: []TokenTag{Ident, Semi, Eof},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := Tokenize(tt.src)

			assertTokenTags(t, out.Tokens, tt.want...)
			assertNoDiagnostics(t, out.Diagnostics)
		})
	}
}

func TestTokenizeStringLiterals(t *testing.T) {
	t.Run("valid strings", func(t *testing.T) {
		tests := []struct {
			name string
			src  string
		}{
			{name: "empty", src: `""`},
			{name: "text", src: `"hello world"`},
			{name: "escaped quote", src: `"a\"b"`},
			{name: "escaped backslash", src: `"a\\"`},
			{name: "escape sequence", src: `"a\nb"`},
			{name: "comment markers", src: `"// not a comment"`},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out := Tokenize(tt.src)

				assertTokenTags(t, out.Tokens, LitString, Semi, Eof)
				if got, want := out.Tokens[0].Span, (common.Span{Line: 1, Col: 1, Pos: 0, Len: uint(len(tt.src))}); got != want {
					t.Errorf("string span = %+v, want %+v", got, want)
				}
				assertNoDiagnostics(t, out.Diagnostics)
			})
		}
	})

	t.Run("invalid strings", func(t *testing.T) {
		tests := []struct {
			name      string
			src       string
			errLen    uint
			wantTags  []TokenTag
			wantCause string
		}{
			{
				name:      "unterminated at eof",
				src:       `"abc`,
				errLen:    4,
				wantTags:  []TokenTag{Err, Eof},
				wantCause: "Unterminated string literal",
			},
			{
				name:      "unterminated at newline and continues",
				src:       "\"abc\nx",
				errLen:    4,
				wantTags:  []TokenTag{Err, Ident, Semi, Eof},
				wantCause: "Unterminated string literal",
			},
			{
				name:      "trailing backslash",
				src:       `"abc\`,
				errLen:    5,
				wantTags:  []TokenTag{Err, Eof},
				wantCause: "Unterminated string literal",
			},
			{
				name:      "backslash before newline",
				src:       "\"abc\\\nx",
				errLen:    5,
				wantTags:  []TokenTag{Err, Ident, Semi, Eof},
				wantCause: "Unterminated string literal",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out := Tokenize(tt.src)

				assertTokenTags(t, out.Tokens, tt.wantTags...)
				assertDiagnostics(t, out.Diagnostics, wantDiagnostic{
					tag:   TokenErrInvalidLit,
					span:  common.Span{Line: 1, Col: 1, Pos: 0, Len: tt.errLen},
					cause: tt.wantCause,
				})
			})
		}
	})
}

func TestTokenizeIntegerLiterals(t *testing.T) {
	t.Run("valid integers", func(t *testing.T) {
		for _, src := range []string{"0", "42", "1_000", "12_34"} {
			t.Run(src, func(t *testing.T) {
				out := Tokenize(src)

				assertTokenTags(t, out.Tokens, LitInt, Semi, Eof)
				if got, want := out.Tokens[0].Span, (common.Span{Line: 1, Col: 1, Pos: 0, Len: uint(len(src))}); got != want {
					t.Errorf("integer span = %+v, want %+v", got, want)
				}
				assertNoDiagnostics(t, out.Diagnostics)
			})
		}
	})

	t.Run("dot without fraction is a dot token", func(t *testing.T) {
		out := Tokenize("1.")

		assertTokens(t, out.Tokens, []Token{
			tok(LitInt, 1, 1, 0, 1),
			tok(Dot, 1, 2, 1, 1),
			tok(Eof, 1, 3, 2, 0),
		})
		assertNoDiagnostics(t, out.Diagnostics)
	})

	t.Run("invalid integers", func(t *testing.T) {
		tests := []struct {
			name      string
			src       string
			errLen    uint
			wantCause string
		}{
			{
				name:      "trailing underscore",
				src:       "1_",
				errLen:    2,
				wantCause: "Underscores in integer literals are only allowed between digits",
			},
			{
				name:      "double underscore",
				src:       "1__2",
				errLen:    4,
				wantCause: "Underscores in integer literals are only allowed between digits",
			},
			{
				name:      "underscore before end",
				src:       "123_",
				errLen:    4,
				wantCause: "Underscores in integer literals are only allowed between digits",
			},
			{
				name:      "float",
				src:       "1.5",
				errLen:    3,
				wantCause: "Floating-point literals are not supported in Maki V1",
			},
			{
				name:      "float with suffix",
				src:       "1.5abc",
				errLen:    6,
				wantCause: "Floating-point literals are not supported in Maki V1",
			},
			{
				name:      "trailing identifier",
				src:       "12abc",
				errLen:    5,
				wantCause: "A numeric literal cannot be followed by identifier characters",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out := Tokenize(tt.src)

				assertTokenTags(t, out.Tokens, Err, Eof)
				assertDiagnostics(t, out.Diagnostics, wantDiagnostic{
					tag:   TokenErrInvalidLit,
					span:  common.Span{Line: 1, Col: 1, Pos: 0, Len: tt.errLen},
					cause: tt.wantCause,
				})
			})
		}
	})
}

func TestTokenizeDiagnostics(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		errLen      uint
		errTag      TokenErrorTag
		wantTitle   string
		wantDetails string
		wantCause   string
	}{
		{
			name:        "semicolon unsupported",
			src:         ";",
			errLen:      1,
			errTag:      TokenErrUnsupportedChar,
			wantTitle:   "Unsupported Character",
			wantDetails: "Unsupported character ';'",
			wantCause:   "Maki statements are terminated by newlines; semicolons are not used",
		},
		{
			name:        "character literal unsupported",
			src:         "'",
			errLen:      1,
			errTag:      TokenErrUnsupportedChar,
			wantTitle:   "Unsupported Character",
			wantDetails: "Unsupported character '''",
			wantCause:   "Maki has no character literals; use double quotes for strings",
		},
		{
			name:        "block comment unsupported",
			src:         "/* c",
			errLen:      2,
			errTag:      TokenErrUnsupportedChar,
			wantTitle:   "Unsupported Character",
			wantDetails: "Unsupported character '/*'",
			wantCause:   "Maki supports only single-line comments starting with //",
		},
		{
			name:        "generic unsupported character",
			src:         "@",
			errLen:      1,
			errTag:      TokenErrUnsupportedChar,
			wantTitle:   "Unsupported Character",
			wantDetails: "Unsupported character '@'",
			wantCause:   "",
		},
		{
			name:        "non-ascii character",
			src:         "é",
			errLen:      2,
			errTag:      TokenErrNonASCII,
			wantTitle:   "Non-ASCII Character",
			wantDetails: "Non-ASCII character 'é'",
			wantCause:   "",
		},
		{
			name:        "single ampersand",
			src:         "&",
			errLen:      1,
			errTag:      TokenErrUnexpectedChar,
			wantTitle:   "Unexpected Character",
			wantDetails: "Unexpected '&', expected '&&'",
			wantCause:   "",
		},
		{
			name:        "single pipe",
			src:         "|",
			errLen:      1,
			errTag:      TokenErrUnexpectedChar,
			wantTitle:   "Unexpected Character",
			wantDetails: "Unexpected '|', expected '||'",
			wantCause:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := Tokenize(tt.src)

			if len(out.Tokens) == 0 || out.Tokens[0].Tag != Err {
				t.Fatalf("first token = %+v, want error token", out.Tokens)
			}
			errSpan := common.Span{Line: 1, Col: 1, Pos: 0, Len: tt.errLen}
			if out.Tokens[0].Span != errSpan {
				t.Fatalf("error token span = %+v, want %+v", out.Tokens[0].Span, errSpan)
			}

			assertDiagnostics(t, out.Diagnostics, wantDiagnostic{
				tag:   tt.errTag,
				span:  errSpan,
				cause: tt.wantCause,
			})

			d := out.Diagnostics[0]
			kind := d.Kind.(TokenError)
			if got := kind.Title(); got != tt.wantTitle {
				t.Errorf("title = %q, want %q", got, tt.wantTitle)
			}
			if got := kind.Details(tt.src, d.Span); got != tt.wantDetails {
				t.Errorf("details = %q, want %q", got, tt.wantDetails)
			}
		})
	}

	t.Run("continues after errors", func(t *testing.T) {
		out := Tokenize("@ x ; y")

		assertTokenTags(t, out.Tokens, Err, Ident, Err, Ident, Semi, Eof)
		assertDiagnostics(t, out.Diagnostics,
			wantDiagnostic{
				tag:  TokenErrUnsupportedChar,
				span: common.Span{Line: 1, Col: 1, Pos: 0, Len: 1},
			},
			wantDiagnostic{
				tag:   TokenErrUnsupportedChar,
				span:  common.Span{Line: 1, Col: 5, Pos: 4, Len: 1},
				cause: "Maki statements are terminated by newlines; semicolons are not used",
			},
		)
	})
}
