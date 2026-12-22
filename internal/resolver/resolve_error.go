package resolver

import (
	"fmt"
	"maki/internal/common"
)

// ResolverErrorTag identifies the category of a semantic diagnostic produced by
// the resolver.
type ResolverErrorTag uint8

const (
	// ResolverErrDuplicateType reports a type declaration whose name is already
	// declared.
	ResolverErrDuplicateType ResolverErrorTag = iota

	// ResolverErrBuiltinTypeName reports a type declaration that uses a reserved
	// built-in type name.
	ResolverErrBuiltinTypeName

	// ResolverErrUnknownType reports a type reference that names no declared type.
	ResolverErrUnknownType

	// ResolverErrDuplicateField reports a struct field whose name already appears
	// in the same struct declaration.
	ResolverErrDuplicateField
)

// ResolverError describes a semantic error encountered while resolving types.
// It implements common.DiagDetails.
type ResolverError struct {
	tag   ResolverErrorTag
	name  string // Offending type or field name.
	owner string // Containing struct name, for field diagnostics.
}

// Tag returns the error category.
func (e ResolverError) Tag() ResolverErrorTag {
	return e.tag
}

// Title returns the short diagnostic title for the error category.
func (e ResolverError) Title() string {
	switch e.tag {
	case ResolverErrDuplicateType:
		return "Duplicate Type"
	case ResolverErrBuiltinTypeName:
		return "Reserved Type Name"
	case ResolverErrUnknownType:
		return "Unknown Type"
	case ResolverErrDuplicateField:
		return "Duplicate Field"
	default:
		return "Semantic Error"
	}
}

// Details returns the explanation of the semantic error for the given source
// and diagnostic span.
func (e ResolverError) Details(src string, diagSpan common.Span) string {
	switch e.tag {
	case ResolverErrDuplicateType:
		return fmt.Sprintf("Type '%s' is already declared", e.name)
	case ResolverErrBuiltinTypeName:
		if e.name == "Vec" {
			return "Type name 'Vec' is reserved for the built-in vector type"
		}
		return fmt.Sprintf("Type name '%s' is reserved for a built-in type", e.name)
	case ResolverErrUnknownType:
		return fmt.Sprintf("Unknown type '%s'", e.name)
	case ResolverErrDuplicateField:
		if e.owner == "" {
			return fmt.Sprintf("Field '%s' is already declared", e.name)
		}
		return fmt.Sprintf("Field '%s' is already declared in type '%s'", e.name, e.owner)
	default:
		return ""
	}
}

// duplicateType builds a diagnostic for a type declaration whose name is already
// declared. firstSpan points at the earlier declaration when it has a source
// location.
func duplicateType(span, firstSpan common.Span, name string) common.Diag {
	diag := common.New(ResolverError{
		tag:  ResolverErrDuplicateType,
		name: name,
	}, span).WithHints("Rename one of the type declarations")

	if firstSpan.Line != 0 {
		diag = diag.WithRelated(common.RelatedLocation{
			Span:    firstSpan,
			Message: "first declared here",
		})
	}

	return diag
}

// builtinTypeName builds a diagnostic for a type declaration that uses a
// reserved built-in type name.
func builtinTypeName(span common.Span, name string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrBuiltinTypeName,
		name: name,
	}, span).WithHints("Choose a different type name")
}

// unknownType builds a diagnostic for a type reference that names no declared
// type.
func unknownType(span common.Span, name string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrUnknownType,
		name: name,
	}, span).WithHints("Check the type name or declare it with 'def'")
}

// duplicateField builds a diagnostic for a struct field whose name already
// appears in the same declaration. firstSpan points at the earlier field.
func duplicateField(span, firstSpan common.Span, owner, name string) common.Diag {
	diag := common.New(ResolverError{
		tag:   ResolverErrDuplicateField,
		name:  name,
		owner: owner,
	}, span).WithHints("Rename one of the fields")

	if firstSpan.Line != 0 {
		diag = diag.WithRelated(common.RelatedLocation{
			Span:    firstSpan,
			Message: "first declared here",
		})
	}

	return diag
}
