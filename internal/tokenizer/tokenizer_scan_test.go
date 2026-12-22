package tokenizer

import "testing"

func TestAdvance(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantRune rune
		wantPos  int
		wantLine int
		wantCol  int
	}{
		{
			name:     "empty input",
			src:      "",
			wantRune: 0,
			wantPos:  0,
			wantLine: 1,
			wantCol:  1,
		},
		{
			name:     "ascii",
			src:      "a",
			wantRune: 'a',
			wantPos:  1,
			wantLine: 1,
			wantCol:  2,
		},
		{
			name:     "newline",
			src:      "\n",
			wantRune: '\n',
			wantPos:  1,
			wantLine: 2,
			wantCol:  1,
		},
		{
			name:     "crlf",
			src:      "\r\nx",
			wantRune: '\n',
			wantPos:  2,
			wantLine: 2,
			wantCol:  1,
		},
		{
			name:     "lone carriage return",
			src:      "\rx",
			wantRune: '\r',
			wantPos:  1,
			wantLine: 1,
			wantCol:  2,
		},
		{
			name:     "unicode",
			src:      "éx",
			wantRune: 'é',
			wantPos:  2,
			wantLine: 1,
			wantCol:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := tokenizer{src: tt.src, line: 1, col: 1}

			got := tokenizer.advance()

			if got != tt.wantRune {
				t.Errorf("rune = %q, want %q", got, tt.wantRune)
			}
			if tokenizer.pos != tt.wantPos {
				t.Errorf("pos = %d, want %d", tokenizer.pos, tt.wantPos)
			}
			if tokenizer.line != tt.wantLine {
				t.Errorf("line = %d, want %d", tokenizer.line, tt.wantLine)
			}
			if tokenizer.col != tt.wantCol {
				t.Errorf("col = %d, want %d", tokenizer.col, tt.wantCol)
			}
		})
	}
}

func TestPeek(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want rune
	}{
		{name: "empty input", src: "", want: 0},
		{name: "ascii", src: "a", want: 'a'},
		{name: "newline", src: "\n", want: '\n'},
		{name: "crlf", src: "\r\nx", want: '\n'},
		{name: "unicode", src: "éx", want: 'é'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := tokenizer{src: tt.src, line: 1, col: 1}

			got := tokenizer.peek()

			if got != tt.want {
				t.Errorf("peek = %q, want %q", got, tt.want)
			}
			if tokenizer.pos != 0 || tokenizer.line != 1 || tokenizer.col != 1 {
				t.Errorf("peek mutated state: pos=%d line=%d col=%d", tokenizer.pos, tokenizer.line, tokenizer.col)
			}
		})
	}
}

func TestPeekNext(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want rune
	}{
		{name: "empty input", src: "", want: 0},
		{name: "single ascii", src: "a", want: 0},
		{name: "second ascii", src: "ab", want: 'b'},
		{name: "after crlf", src: "\r\nx", want: 'x'},
		{name: "after newline", src: "\nx", want: 'x'},
		{name: "after unicode", src: "éx", want: 'x'},
		{name: "crlf as next rune", src: "\n\r\n", want: '\n'},
		{name: "crlf at end", src: "\r\n", want: 0},
		{name: "unicode at end", src: "é", want: 0},
		{name: "unicode after ascii", src: "aé", want: 'é'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := tokenizer{src: tt.src, line: 1, col: 1}

			got := tokenizer.peekNext()

			if got != tt.want {
				t.Errorf("peekNext = %q, want %q", got, tt.want)
			}
			if tokenizer.pos != 0 || tokenizer.line != 1 || tokenizer.col != 1 {
				t.Errorf("peekNext mutated state: pos=%d line=%d col=%d", tokenizer.pos, tokenizer.line, tokenizer.col)
			}
		})
	}
}

func TestIsAtEnd(t *testing.T) {
	tk := tokenizer{src: "", line: 1, col: 1}
	if !tk.isAtEnd() {
		t.Fatal("isAtEnd on empty input = false, want true")
	}

	tk = tokenizer{src: "a", line: 1, col: 1}
	if tk.isAtEnd() {
		t.Fatal("isAtEnd before consuming input = true, want false")
	}
	tk.advance()
	if !tk.isAtEnd() {
		t.Fatal("isAtEnd after consuming input = false, want true")
	}
}

func TestCanInsertSemi(t *testing.T) {
	withoutPrevious := tokenizer{}
	if withoutPrevious.can_insert_semi() {
		t.Fatal("can_insert_semi without previous token = true, want false")
	}

	eligible := map[TokenTag]bool{
		Ident:      true,
		LitInt:     true,
		LitString:  true,
		TrueKw:     true,
		FalseKw:    true,
		RParen:     true,
		RBracket:   true,
		RBrace:     true,
		ReturnKw:   true,
		BreakKw:    true,
		ContinueKw: true,
	}

	for tag := TokenTag(0); tag <= Err; tag++ {
		tokenizer := tokenizer{last: tag, hasLast: true}

		if got, want := tokenizer.can_insert_semi(), eligible[tag]; got != want {
			t.Errorf("can_insert_semi after %v = %v, want %v", tag, got, want)
		}
	}
}
