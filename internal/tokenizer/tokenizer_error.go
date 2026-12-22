package tokenizer

import (
	"fmt"
	"maki/internal/common"
)

type TokenErrorTag uint8

const (
	TokenErrUnexpectedChar TokenErrorTag = iota
	TokenErrUnsupportedChar
	TokenErrNonASCII
	TokenErrInvalidLit
	TokenErrInvalidIdent
)

type TokenError struct {
	tag      TokenErrorTag
	expected string
}

func (e TokenError) Tag() TokenErrorTag {
	return e.tag
}

func (e TokenError) Title() string {
	switch e.tag {
	case TokenErrUnexpectedChar:
		return "Unexpected Character"
	case TokenErrUnsupportedChar:
		return "Unsupported Character"
	case TokenErrNonASCII:
		return "Non-ASCII Character"
	case TokenErrInvalidLit:
		return "Invalid Literal"
	case TokenErrInvalidIdent:
		return "Invalid Identifier"
	default:
		return "Lexical Error"
	}
}

func (e TokenError) Details(src string, diagSpan common.Span) string {
	lexeme := diagSpan.Text(src)

	switch e.tag {
	case TokenErrUnexpectedChar:
		found := "end of input"
		if lexeme != "" {
			found = fmt.Sprintf("'%s'", lexeme)
		}
		return fmt.Sprintf("Unexpected %s, expected '%s'", found, e.expected)
	case TokenErrUnsupportedChar:
		return fmt.Sprintf("Unsupported character '%s'", lexeme)
	case TokenErrNonASCII:
		return fmt.Sprintf("Non-ASCII character '%s'", lexeme)
	case TokenErrInvalidLit:
		return fmt.Sprintf("Invalid literal '%s'", lexeme)
	case TokenErrInvalidIdent:
		return fmt.Sprintf("Invalid identifier '%s'", lexeme)
	default:
		return ""
	}
}

func unexpectedChar(span common.Span, expected string) common.Diag {
	return common.New(TokenError{tag: TokenErrUnexpectedChar, expected: expected}, span)
}

func unsupportedChar(span common.Span) common.Diag {
	return common.New(TokenError{tag: TokenErrUnsupportedChar}, span)
}

func nonASCII(span common.Span) common.Diag {
	return common.New(TokenError{tag: TokenErrNonASCII}, span)
}

func invalidLit(span common.Span, cause string) common.Diag {
	d := common.New(TokenError{tag: TokenErrInvalidLit}, span)
	if cause != "" {
		d = d.WithCause(cause)
	}
	return d
}

func invalidIdent(span common.Span, cause string) common.Diag {
	d := common.New(TokenError{tag: TokenErrInvalidIdent}, span)
	if cause != "" {
		d = d.WithCause(cause)
	}
	return d
}
