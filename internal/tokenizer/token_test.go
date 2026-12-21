package tokenizer

import (
	"slices"
	"testing"
)

func TestTokenString(t *testing.T) {
	tests := []struct {
		tag  TokenTag
		want string
	}{
		{DefKw, "def"},
		{LetKw, "let"},
		{ForKw, "for"},
		{IfKw, "if"},
		{ElseKw, "else"},
		{InKw, "in"},
		{ReturnKw, "return"},
		{BreakKw, "break"},
		{ContinueKw, "continue"},
		{TrueKw, "true"},
		{FalseKw, "false"},
		{Semi, ";"},
		{LParen, "("},
		{RParen, ")"},
		{LBrace, "{"},
		{RBrace, "}"},
		{LBracket, "["},
		{RBracket, "]"},
		{Comma, ","},
		{Assign, "="},
		{Dot, "."},
		{Eq, "=="},
		{Ne, "!="},
		{Lt, "<"},
		{Le, "<="},
		{Gt, ">"},
		{Ge, ">="},
		{AndAnd, "&&"},
		{OrOr, "||"},
		{Bang, "!"},
		{Plus, "+"},
		{Minus, "-"},
		{Asterisk, "*"},
		{Slash, "/"},
		{Percent, "%"},
		{IntLit, "int"},
		{StringLit, "string"},
		{Ident, "ident"},
		{Eof, "EOF"},
		{Err, "error"},
		{TokenTag(-1), "unknown"},
		{TokenTag(999), "unknown"},
	}

	for _, tt := range tests {
		token := Token{Tag: tt.tag}

		if got := token.String(); got != tt.want {
			t.Errorf("Token{%v}.String() = %q, want %q", tt.tag, got, tt.want)
		}
	}
}

func TestTokenTagSetBasics(t *testing.T) {
	var set TokenTagSet

	if !set.IsEmpty() {
		t.Fatal("zero TokenTagSet.IsEmpty() = false, want true")
	}
	if set.Contains(DefKw) {
		t.Fatal("zero TokenTagSet contains DefKw")
	}

	set.Insert(DefKw)
	set.Insert(Eof)
	if set.IsEmpty() {
		t.Fatal("TokenTagSet with tags reports empty")
	}
	if !set.Contains(DefKw) || !set.Contains(Eof) {
		t.Fatal("TokenTagSet missing inserted tag")
	}

	before := set
	set.Insert(TokenTag(-1))
	set.Insert(TokenTag(64))
	if set != before {
		t.Error("Insert with out-of-range tag changed the set")
	}
	if set.Contains(TokenTag(-1)) || set.Contains(TokenTag(64)) {
		t.Error("Contains accepted an out-of-range tag")
	}

	set.Remove(DefKw)
	if set.Contains(DefKw) {
		t.Error("Remove did not clear DefKw")
	}
	if !set.Contains(Eof) {
		t.Error("Remove cleared an unrelated tag")
	}

	set.Remove(TokenTag(64))
	if !set.Contains(Eof) {
		t.Error("Remove with out-of-range tag changed the set")
	}

	set.Clear()
	if !set.IsEmpty() || set.Contains(Eof) {
		t.Error("Clear did not empty the set")
	}
}

func TestTokenTagSetBuilders(t *testing.T) {
	base := NewTokenTagSet(DefKw, DefKw)
	with := base.With(Eof)
	without := with.Without(DefKw)
	union := NewTokenTagSet(Plus).Union(NewTokenTagSet(Eof, StringLit))

	if !base.Contains(DefKw) || base.Contains(Eof) {
		t.Errorf("base set changed or missing tag: %+v", base)
	}
	if !with.Contains(DefKw) || !with.Contains(Eof) {
		t.Errorf("With/Without result missing tags: %+v", with)
	}
	if without.Contains(DefKw) || !without.Contains(Eof) {
		t.Errorf("Without result wrong tags: %+v", without)
	}
	for _, tag := range []TokenTag{Plus, Eof, StringLit} {
		if !union.Contains(tag) {
			t.Errorf("Union missing tag %v", tag)
		}
	}
	if union.Contains(DefKw) {
		t.Errorf("Union unexpectedly contains DefKw")
	}
}

func TestTokenTagSetIteration(t *testing.T) {
	set := NewTokenTagSet(Eof, Plus, DefKw, Eof)
	want := []TokenTag{DefKw, Plus, Eof}

	var got []TokenTag
	iter := set.Iter()
	for {
		tag, ok := iter.Next()
		if !ok {
			break
		}
		got = append(got, tag)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Iter tags = %v, want %v", got, want)
	}
	if tag, ok := iter.Next(); ok || tag != 0 {
		t.Errorf("exhausted Iter.Next() = (%v, true), want (0, false)", tag)
	}

	got = nil
	for tag := range set.All() {
		got = append(got, tag)
	}
	if !slices.Equal(got, want) {
		t.Errorf("All tags = %v, want %v", got, want)
	}

	got = nil
	for tag := range set.All() {
		got = append(got, tag)
		if len(got) == 2 {
			break
		}
	}
	if !slices.Equal(got, want[:2]) {
		t.Errorf("early-stopped All tags = %v, want %v", got, want[:2])
	}

	empty := TokenTagSet{}
	emptyIter := empty.Iter()
	if tag, ok := emptyIter.Next(); ok || tag != 0 {
		t.Errorf("empty Iter.Next() = (%v, true), want (0, false)", tag)
	}
	for tag := range empty.All() {
		t.Errorf("empty All yielded %v", tag)
	}
}
