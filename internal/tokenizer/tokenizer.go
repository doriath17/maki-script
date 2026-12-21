package tokenizer

import (
	"maki/internal/common"
	"unicode/utf8"
)

type tokenizer struct {
	src         string
	pos         int
	line        int
	col         int
	tokens      []Token
	diagnostics []common.Diag

	last    TokenTag
	hasLast bool
}

type TokenizerOutput struct {
	Tokens      []Token
	Diagnostics []common.Diag
}

func Tokenize(src string) TokenizerOutput {
	t := tokenizer{src: src, line: 1, col: 1}

	for {
		tok := t.next_token()
		t.tokens = append(t.tokens, tok)
		if tok.Tag == Eof {
			break
		}
	}

	return TokenizerOutput{
		Tokens:      t.tokens,
		Diagnostics: t.diagnostics,
	}
}

// advance reads the next rune and updates the byte position, line and column.
// CRLF is consumed as a single logical newline so that '\r' does not occupy a
// visible source column.
func (t *tokenizer) advance() rune {
	if t.isAtEnd() {
		return 0
	}

	if t.src[t.pos] == '\r' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '\n' {
		t.pos += 2
		t.line++
		t.col = 1
		return '\n'
	}

	b := t.src[t.pos]

	// fast path for ASCII characters
	if b < utf8.RuneSelf {
		t.pos++
		if b == '\n' {
			t.line++
			t.col = 1
		} else {
			t.col++
		}
		return rune(b)
	}

	// slow path for Unicode
	r, width := utf8.DecodeRuneInString(t.src[t.pos:])
	t.pos += width
	t.col++
	return r
}

func (t *tokenizer) peek() rune {
	if t.isAtEnd() {
		return 0
	}

	if t.src[t.pos] == '\r' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '\n' {
		return '\n'
	}

	b := t.src[t.pos]
	if b < utf8.RuneSelf {
		return rune(b)
	}

	r, _ := utf8.DecodeRuneInString(t.src[t.pos:])
	return r
}

// peekNext returns the rune after the current one, treating CRLF as one rune.
func (t *tokenizer) peekNext() rune {
	if t.isAtEnd() {
		return 0
	}

	next := t.pos + 1
	if t.src[t.pos] == '\r' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '\n' {
		next = t.pos + 2
	} else if t.src[t.pos] >= utf8.RuneSelf {
		_, width := utf8.DecodeRuneInString(t.src[t.pos:])
		next = t.pos + width
	}

	if next >= len(t.src) {
		return 0
	}
	if t.src[next] == '\r' && next+1 < len(t.src) && t.src[next+1] == '\n' {
		return '\n'
	}

	b := t.src[next]
	if b < utf8.RuneSelf {
		return rune(b)
	}

	r, _ := utf8.DecodeRuneInString(t.src[next:])
	return r
}

func (t *tokenizer) isAtEnd() bool {
	return t.pos >= len(t.src)
}
