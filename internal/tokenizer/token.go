package tokenizer

import (
	"iter"
	"maki/internal/common"
	"math/bits"
)

type Token struct {
	Tag  TokenTag
	Span common.Span
}

type TokenTag int

const (
	DefKw TokenTag = iota
	LetKw
	ForKw
	IfKw
	ElseKw
	InKw
	ReturnKw
	BreakKw
	ContinueKw
	TrueKw
	FalseKw

	// Symbols
	Semi
	LParen
	RParen
	LBrace
	RBrace
	LBracket
	RBracket
	Comma
	Assign
	Dot

	// Comparison
	Eq
	Ne
	Lt
	Le
	Gt
	Ge

	// Logical operators
	AndAnd
	OrOr
	Bang

	// Math
	Plus
	Minus
	Asterisk
	Slash
	Percent

	// Literals
	LitInt
	LitString

	Ident

	Eof
	Err
)

func (t *Token) String() string {
	return t.Tag.String()
}

func (t TokenTag) String() string {
	switch t {
	case DefKw:
		return "def"
	case LetKw:
		return "let"
	case ForKw:
		return "for"
	case IfKw:
		return "if"
	case ElseKw:
		return "else"
	case InKw:
		return "in"
	case ReturnKw:
		return "return"
	case BreakKw:
		return "break"
	case ContinueKw:
		return "continue"
	case TrueKw:
		return "true"
	case FalseKw:
		return "false"
	case Semi:
		return ";"
	case LParen:
		return "("
	case RParen:
		return ")"
	case LBrace:
		return "{"
	case RBrace:
		return "}"
	case LBracket:
		return "["
	case RBracket:
		return "]"
	case Comma:
		return ","
	case Assign:
		return "="
	case Dot:
		return "."
	case Eq:
		return "=="
	case Ne:
		return "!="
	case Lt:
		return "<"
	case Le:
		return "<="
	case Gt:
		return ">"
	case Ge:
		return ">="
	case AndAnd:
		return "&&"
	case OrOr:
		return "||"
	case Bang:
		return "!"
	case Plus:
		return "+"
	case Minus:
		return "-"
	case Asterisk:
		return "*"
	case Slash:
		return "/"
	case Percent:
		return "%"
	case LitInt:
		return "int"
	case LitString:
		return "string"
	case Ident:
		return "ident"
	case Eof:
		return "EOF"
	case Err:
		return "error"
	default:
		return "unknown"
	}
}

// TokenTagSet is a bitset of TokenTag values.
type TokenTagSet struct {
	bits uint64
}

func NewTokenTagSet(tags ...TokenTag) TokenTagSet {
	var set TokenTagSet
	for _, tag := range tags {
		set.Insert(tag)
	}
	return set
}

func (s TokenTagSet) IsEmpty() bool {
	return s.bits == 0
}

func (s TokenTagSet) With(tag TokenTag) TokenTagSet {
	s.Insert(tag)
	return s
}

func (s TokenTagSet) Without(tag TokenTag) TokenTagSet {
	s.Remove(tag)
	return s
}

func (s TokenTagSet) Union(other TokenTagSet) TokenTagSet {
	return TokenTagSet{bits: s.bits | other.bits}
}

func (s *TokenTagSet) Insert(tag TokenTag) {
	if tag < 0 || tag >= 64 {
		return
	}
	s.bits |= uint64(1) << uint(tag)
}

func (s *TokenTagSet) Remove(tag TokenTag) {
	if tag < 0 || tag >= 64 {
		return
	}
	s.bits &^= uint64(1) << uint(tag)
}

func (s TokenTagSet) Contains(tag TokenTag) bool {
	if tag < 0 || tag >= 64 {
		return false
	}
	return s.bits&(uint64(1)<<uint(tag)) != 0
}

func (s *TokenTagSet) Clear() {
	s.bits = 0
}

func (s TokenTagSet) Iter() TokenTagSetIter {
	return TokenTagSetIter{bits: s.bits}
}

func (s TokenTagSet) All() iter.Seq[TokenTag] {
	return func(yield func(TokenTag) bool) {
		it := s.Iter()
		for {
			tag, ok := it.Next()
			if !ok {
				return
			}
			if !yield(tag) {
				return
			}
		}
	}
}

type TokenTagSetIter struct {
	bits uint64
}

func (it *TokenTagSetIter) Next() (TokenTag, bool) {
	if it.bits == 0 {
		return 0, false
	}
	tag := bits.TrailingZeros64(it.bits)
	it.bits &^= uint64(1) << uint(tag)
	return TokenTag(tag), true
}
