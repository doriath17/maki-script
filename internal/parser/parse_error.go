package parser

import (
	"fmt"
	"maki/internal/common"
	"maki/internal/tokenizer"
)

// ParseErrorTag identifies the category of a syntax diagnostic produced by the
// parser.
type ParseErrorTag uint8

const (
	// ParseErrUnexpectedToken reports a token that is not valid at the current
	// grammar position.
	ParseErrUnexpectedToken ParseErrorTag = iota

	// ParseErrUnexpectedEOF reports that the input ended before a required
	// construct was complete.
	ParseErrUnexpectedEOF

	// ParseErrMissingStatementTerminator reports two statements that are not
	// separated by a newline.
	ParseErrMissingStatementTerminator

	// ParseErrUnclosedDelimiter reports a delimiter that was not closed before
	// the end of the input.
	ParseErrUnclosedDelimiter

	// ParseErrInvalidAssignTarget reports an assignment whose left-hand side is
	// not an assignable expression.
	ParseErrInvalidAssignTarget

	// ParseErrOpeningBraceOnNewLine reports a block-opening brace placed on the
	// line after its header.
	ParseErrOpeningBraceOnNewLine

	// ParseErrStructLiteralInHeader reports a struct literal used directly in an
	// if or for header.
	ParseErrStructLiteralInHeader

	// ParseErrInvalidLiteral reports a literal that the tokenizer recognized but
	// that cannot be represented by the parser, such as an overflowing integer
	// or a string containing an unsupported escape.
	ParseErrInvalidLiteral
)

// ParseError describes a syntax error encountered while parsing. It implements
// common.DiagDetails.
type ParseError struct {
	tag      ParseErrorTag
	expected string // Human-readable description of what the grammar required.
	found    string // Human-readable description of the offending token.
	context  string // Header kind or opening delimiter, when relevant.
}

// Tag returns the error category.
func (e ParseError) Tag() ParseErrorTag {
	return e.tag
}

// Title returns the short diagnostic title for the error category.
func (e ParseError) Title() string {
	switch e.tag {
	case ParseErrUnexpectedToken:
		return "Unexpected Token"
	case ParseErrUnexpectedEOF:
		return "Unexpected End of Input"
	case ParseErrMissingStatementTerminator:
		return "Missing Statement Terminator"
	case ParseErrUnclosedDelimiter:
		return "Unclosed Delimiter"
	case ParseErrInvalidAssignTarget:
		return "Invalid Assignment Target"
	case ParseErrOpeningBraceOnNewLine:
		return "Misplaced Opening Brace"
	case ParseErrStructLiteralInHeader:
		return "Misplaced Struct Literal"
	case ParseErrInvalidLiteral:
		return "Invalid Literal"
	default:
		return "Syntax Error"
	}
}

// Details returns the explanation of the syntax error for the given source and
// diagnostic span.
func (e ParseError) Details(src string, diagSpan common.Span) string {
	switch e.tag {
	case ParseErrUnexpectedToken, ParseErrUnexpectedEOF:
		return fmt.Sprintf("Unexpected %s, expected %s", e.found, e.expected)
	case ParseErrMissingStatementTerminator:
		found := e.found
		if found == "" {
			found = "end of input"
		}
		return fmt.Sprintf(
			"Missing newline before %s; each statement must be terminated by a newline",
			found,
		)
	case ParseErrUnclosedDelimiter:
		return fmt.Sprintf(
			"Unclosed '%s'; expected '%s' before end of input",
			e.context,
			e.expected,
		)
	case ParseErrInvalidAssignTarget:
		return "Invalid assignment target; expected an identifier, field access, or index expression"
	case ParseErrOpeningBraceOnNewLine:
		if e.context == "" {
			return "Opening '{' must be on the same line as its header"
		}
		return fmt.Sprintf(
			"Opening '{' must be on the same line as the %s header",
			e.context,
		)
	case ParseErrStructLiteralInHeader:
		header := e.context
		if header == "" {
			header = "if/for"
		}
		return fmt.Sprintf(
			"Struct literals are not allowed in %s headers; wrap the literal in parentheses",
			header,
		)
	case ParseErrInvalidLiteral:
		if e.context == "" {
			return "Invalid literal"
		}
		return fmt.Sprintf("Invalid %s literal", e.context)
	default:
		return ""
	}
}

// describeToken returns a human-readable description of tok for use in a parse
// diagnostic. Token tags are checked before extracting source text so that
// zero-width synthetic tokens such as Semi and Eof are described correctly.
func describeToken(tok tokenizer.Token, src string) string {
	switch tok.Tag {
	case tokenizer.Eof:
		return "end of input"
	case tokenizer.Semi:
		return "newline"
	case tokenizer.Err:
		return "an invalid token"
	case tokenizer.Ident:
		return fmt.Sprintf("identifier '%s'", tok.Span.Text(src))
	case tokenizer.LitInt:
		return fmt.Sprintf("integer literal '%s'", tok.Span.Text(src))
	case tokenizer.LitString:
		return fmt.Sprintf("string literal %s", tok.Span.Text(src))
	default:
		return fmt.Sprintf("'%s'", tok.String())
	}
}

// unexpectedToken builds a diagnostic for a token that is not allowed at the
// current parser position. It selects ParseErrUnexpectedEOF when tok is the
// end-of-input token and ParseErrUnexpectedToken otherwise. The expected
// argument is the complete phrase following "expected", such as "a type name"
// or "'{'".
func unexpectedToken(tok tokenizer.Token, src, expected string) common.Diag {
	tag := ParseErrUnexpectedToken
	if tok.Tag == tokenizer.Eof {
		tag = ParseErrUnexpectedEOF
	}

	return common.New(ParseError{
		tag:      tag,
		expected: expected,
		found:    describeToken(tok, src),
	}, tok.Span)
}

// missingStatementTerminator builds a diagnostic for an unexpected token that
// appears on the same line as a previous statement.
func missingStatementTerminator(tok tokenizer.Token, src string) common.Diag {
	return common.New(ParseError{
		tag:   ParseErrMissingStatementTerminator,
		found: describeToken(tok, src),
	}, tok.Span)
}

// unclosedDelimiter builds a diagnostic for an opening delimiter that was not
// closed before the end of the input. The diagnostic is located at span, while
// openerSpan is attached as a related location pointing to the opening
// delimiter.
func unclosedDelimiter(
	span, openerSpan common.Span,
	opener, closer string,
) common.Diag {
	diag := common.New(ParseError{
		tag:      ParseErrUnclosedDelimiter,
		expected: closer,
		context:  opener,
	}, span)

	return diag.WithRelated(common.RelatedLocation{
		Span:    openerSpan,
		Message: fmt.Sprintf("'%s' opened here", opener),
	})
}

// invalidAssignTarget builds a diagnostic for an invalid left-hand side of an
// assignment.
func invalidAssignTarget(span common.Span) common.Diag {
	return common.New(ParseError{tag: ParseErrInvalidAssignTarget}, span)
}

// openingBraceOnNewLine builds a diagnostic for a block-opening brace placed
// after the header's newline. The header argument should be "if", "for", or
// "def".
func openingBraceOnNewLine(span common.Span, header string) common.Diag {
	return common.New(ParseError{
		tag:     ParseErrOpeningBraceOnNewLine,
		context: header,
	}, span)
}

// structLiteralInHeader builds a diagnostic for an unparenthesized struct
// literal in an if or for header. The header argument should be "if" or "for".
func structLiteralInHeader(span common.Span, header string) common.Diag {
	return common.New(ParseError{
		tag:     ParseErrStructLiteralInHeader,
		context: header,
	}, span)
}

// invalidLiteral builds a diagnostic for a literal token whose text cannot be
// represented. The kind argument describes the literal, such as "integer" or
// "string".
func invalidLiteral(span common.Span, kind string) common.Diag {
	return common.New(ParseError{
		tag:     ParseErrInvalidLiteral,
		context: kind,
	}, span)
}
