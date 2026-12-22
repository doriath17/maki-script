package tokenizer

import (
	"maki/internal/common"
	"unicode/utf8"
)

type startPos struct {
	pos  int
	line int
	col  int
}

func (t *tokenizer) here() startPos {
	return startPos{pos: t.pos, line: t.line, col: t.col}
}

func (t *tokenizer) make_token(tag TokenTag, start startPos) Token {
	tok := Token{
		Tag: tag,
		Span: common.Span{
			Line: uint(start.line),
			Col:  uint(start.col),
			Pos:  uint(start.pos),
			Len:  uint(t.pos - start.pos),
		},
	}
	t.last = tag
	t.hasLast = true
	return tok
}

// insert_semi creates a zero-width synthetic statement terminator at the
// newline or EOF position.
func (t *tokenizer) insert_semi(at startPos) Token {
	tok := Token{
		Tag: Semi,
		Span: common.Span{
			Line: uint(at.line),
			Col:  uint(at.col),
			Pos:  uint(at.pos),
		},
	}
	t.last = Semi
	t.hasLast = true
	return tok
}

func (t *tokenizer) error_token(start startPos, build func(common.Span) common.Diag) Token {
	tok := t.make_token(Err, start)
	t.diagnostics = append(t.diagnostics, build(tok.Span))
	return tok
}

func (t *tokenizer) can_insert_semi() bool {
	if !t.hasLast {
		return false
	}

	switch t.last {
	case Ident, LitInt, LitString, TrueKw, FalseKw,
		RParen, RBracket, RBrace,
		ReturnKw, BreakKw, ContinueKw:
		return true
	default:
		return false
	}
}

func (t *tokenizer) skip_line_comment() {
	t.advance() // first '/'
	t.advance() // second '/'
	for !t.isAtEnd() && t.peek() != '\n' {
		t.advance()
	}
}

func (t *tokenizer) next_token() Token {
	for {
		// Skip horizontal whitespace, but leave newlines for the ASI check.
		for !t.isAtEnd() {
			r := t.peek()
			if r == ' ' || r == '\t' || r == '\r' {
				t.advance()
				continue
			}
			break
		}

		if t.isAtEnd() {
			if t.can_insert_semi() {
				return t.insert_semi(t.here())
			}
			return t.make_token(Eof, t.here())
		}

		if t.peek() == '\n' {
			nl := t.here()
			t.advance()
			if t.can_insert_semi() {
				return t.insert_semi(nl)
			}
			continue
		}

		// Line comments are semantically invisible, but their terminating
		// newline remains visible to ASI.
		if t.peek() == '/' && t.peekNext() == '/' {
			t.skip_line_comment()
			continue
		}

		break
	}

	start := t.here()
	r := t.advance()

	if r >= utf8.RuneSelf {
		return t.error_token(start, nonASCII)
	}

	switch {
	case r == '(':
		return t.make_token(LParen, start)
	case r == ')':
		return t.make_token(RParen, start)
	case r == '{':
		return t.make_token(LBrace, start)
	case r == '}':
		return t.make_token(RBrace, start)
	case r == '[':
		return t.make_token(LBracket, start)
	case r == ']':
		return t.make_token(RBracket, start)
	case r == ',':
		return t.make_token(Comma, start)
	case r == '.':
		return t.make_token(Dot, start)

	case r == '+':
		return t.make_token(Plus, start)
	case r == '-':
		return t.make_token(Minus, start)
	case r == '*':
		return t.make_token(Asterisk, start)
	case r == '/':
		return t.classify_slash(start)
	case r == '%':
		return t.make_token(Percent, start)

	case r == '=':
		return t.classify_equal(start)
	case r == '!':
		return t.classify_bang(start)
	case r == '<':
		return t.classify_less(start)
	case r == '>':
		return t.classify_greater(start)
	case r == '&':
		return t.classify_and(start)
	case r == '|':
		return t.classify_or(start)

	case r == '"':
		return t.classify_string(start)

	case r >= '0' && r <= '9':
		return t.classify_int(start)

	case r == ';':
		return t.error_token(start, func(span common.Span) common.Diag {
			return unsupportedChar(span).WithCause(
				"Maki statements are terminated by newlines; semicolons are not used")
		})

	case is_ident_start(r):
		return t.classify_identifier(start)

	case r == '\'':
		return t.error_token(start, func(span common.Span) common.Diag {
			return unsupportedChar(span).WithCause(
				"Maki has no character literals; use double quotes for strings")
		})

	default:
		return t.error_token(start, unsupportedChar)
	}
}

func (t *tokenizer) classify_slash(start startPos) Token {
	if t.peek() == '*' {
		t.advance()
		return t.error_token(start, func(span common.Span) common.Diag {
			return unsupportedChar(span).WithCause(
				"Maki supports only single-line comments starting with //")
		})
	}
	return t.make_token(Slash, start)
}

func (t *tokenizer) classify_equal(start startPos) Token {
	if t.peek() == '=' {
		t.advance()
		return t.make_token(Eq, start)
	}
	return t.make_token(Assign, start)
}

func (t *tokenizer) classify_bang(start startPos) Token {
	if t.peek() == '=' {
		t.advance()
		return t.make_token(Ne, start)
	}
	return t.make_token(Bang, start)
}

func (t *tokenizer) classify_less(start startPos) Token {
	if t.peek() == '=' {
		t.advance()
		return t.make_token(Le, start)
	}
	return t.make_token(Lt, start)
}

func (t *tokenizer) classify_greater(start startPos) Token {
	if t.peek() == '=' {
		t.advance()
		return t.make_token(Ge, start)
	}
	return t.make_token(Gt, start)
}

func (t *tokenizer) classify_and(start startPos) Token {
	if t.peek() == '&' {
		t.advance()
		return t.make_token(AndAnd, start)
	}
	return t.error_token(start, func(span common.Span) common.Diag {
		return unexpectedChar(span, "&&")
	})
}

func (t *tokenizer) classify_or(start startPos) Token {
	if t.peek() == '|' {
		t.advance()
		return t.make_token(OrOr, start)
	}
	return t.error_token(start, func(span common.Span) common.Diag {
		return unexpectedChar(span, "||")
	})
}

func (t *tokenizer) classify_string(start startPos) Token {
	for !t.isAtEnd() {
		r := t.peek()
		if r == '\n' {
			break
		}
		if r == '"' {
			t.advance()
			return t.make_token(LitString, start)
		}
		if r == '\\' {
			t.advance()
			if t.isAtEnd() || t.peek() == '\n' {
				break
			}
			// Consume the escaped rune so an escaped quote does not close the
			// string early.
			t.advance()
			continue
		}
		t.advance()
	}

	return t.error_token(start, func(span common.Span) common.Diag {
		return invalidLit(span, "Unterminated string literal")
	})
}

func (t *tokenizer) classify_int(start startPos) Token {
	for is_digit(t.peek()) || t.peek() == '_' {
		t.advance()
	}

	if t.peek() == '.' && is_digit(t.peekNext()) {
		t.advance() // consume '.'
		for is_digit(t.peek()) || t.peek() == '_' {
			t.advance()
		}
		for is_ident_continue(t.peek()) {
			t.advance()
		}
		return t.error_token(start, func(span common.Span) common.Diag {
			return invalidLit(span, "Floating-point literals are not supported in Maki V1")
		})
	}

	if is_ident_continue(t.peek()) {
		for is_ident_continue(t.peek()) {
			t.advance()
		}
		return t.error_token(start, func(span common.Span) common.Diag {
			return invalidLit(span, "A numeric literal cannot be followed by identifier characters")
		})
	}

	lexeme := t.src[start.pos:t.pos]
	for i := 1; i < len(lexeme); i++ {
		if lexeme[i] != '_' {
			continue
		}
		prevIsDigit := is_digit(rune(lexeme[i-1]))
		nextIsDigit := i+1 < len(lexeme) && is_digit(rune(lexeme[i+1]))
		if !prevIsDigit || !nextIsDigit {
			return t.error_token(start, func(span common.Span) common.Diag {
				return invalidLit(span, "Underscores in integer literals are only allowed between digits")
			})
		}
	}

	return t.make_token(LitInt, start)
}

func (t *tokenizer) classify_identifier(start startPos) Token {
	for is_ident_continue(t.peek()) {
		t.advance()
	}

	lexeme := t.src[start.pos:t.pos]
	if tag, ok := keywords[lexeme]; ok {
		return t.make_token(tag, start)
	}
	return t.make_token(Ident, start)
}

func is_digit(r rune) bool {
	return r >= '0' && r <= '9'
}

func is_ident_start(r rune) bool {
	return r == '_' ||
		(r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z')
}

func is_ident_continue(r rune) bool {
	return is_ident_start(r) || is_digit(r)
}

var keywords = map[string]TokenTag{
	"def":      DefKw,
	"let":      LetKw,
	"for":      ForKw,
	"if":       IfKw,
	"else":     ElseKw,
	"in":       InKw,
	"return":   ReturnKw,
	"break":    BreakKw,
	"continue": ContinueKw,
	"true":     TrueKw,
	"false":    FalseKw,
}
