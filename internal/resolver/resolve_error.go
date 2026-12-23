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
	// built-in type or global name.
	ResolverErrBuiltinTypeName

	// ResolverErrUnknownType reports a type reference that names no declared type.
	ResolverErrUnknownType

	// ResolverErrDuplicateField reports a struct field whose name already appears
	// in the same struct declaration.
	ResolverErrDuplicateField

	// ResolverErrDuplicateFunction reports a function declaration whose name is
	// already declared in the global value namespace.
	ResolverErrDuplicateFunction

	// ResolverErrDuplicateParameter reports a function parameter whose name
	// already appears in the same parameter list.
	ResolverErrDuplicateParameter

	// ResolverErrBuiltinGlobalName reports a global declaration that uses a
	// reserved built-in global name.
	ResolverErrBuiltinGlobalName

	// ResolverErrTypeMismatch reports an expression whose type does not match
	// the expected type for its context (assignment, return, let annotation).
	ResolverErrTypeMismatch

	// ResolverErrUndefinedName reports an identifier that does not resolve to
	// any symbol in scope or in the global namespace.
	ResolverErrUndefinedName

	// ResolverErrInvalidOperator reports an operator applied to operand types
	// for which it is not defined.
	ResolverErrInvalidOperator

	// ResolverErrWrongArgCount reports a call with the wrong number of
	// arguments for the callee's parameter list.
	ResolverErrWrongArgCount

	// ResolverErrInvalidField reports a field access on a non-struct target or
	// with a field name that does not exist on the struct type.
	ResolverErrInvalidField

	// ResolverErrInvalidIndex reports an index operation on a non-vector
	// target or with a non-Int index expression.
	ResolverErrInvalidIndex

	// ResolverErrBreakOutsideLoop reports a break statement that appears
	// outside of any for loop body.
	ResolverErrBreakOutsideLoop

	// ResolverErrContinueOutsideLoop reports a continue statement that appears
	// outside of any for loop body.
	ResolverErrContinueOutsideLoop

	// ResolverErrReturnOutsideFunction reports a return statement that appears
	// outside of any function body.
	ResolverErrReturnOutsideFunction

	// ResolverErrReturnWithValue reports a return expression in a function
	// that declares no return type.
	ResolverErrReturnWithValue

	// ResolverErrReturnWithoutValue reports a bare return in a function that
	// declares a return type.
	ResolverErrReturnWithoutValue

	// ResolverErrEmptyArrayNoContext reports an empty array literal [] that
	// has no surrounding type context to determine the element type.
	ResolverErrEmptyArrayNoContext

	// ResolverErrMixedArrayElements reports an array literal whose elements
	// do not all share the same type.
	ResolverErrMixedArrayElements
)

// ResolverError describes a semantic error encountered while resolving names
// and types. It implements common.DiagDetails.
type ResolverError struct {
	tag      ResolverErrorTag
	name     string // Offending type, field, function, or parameter name.
	owner    string // Containing declaration name, for field and parameter diagnostics.
	expected string // Expected type name or count, for mismatch / arg-count diagnostics.
	actual   string // Actual type name or count, for mismatch / arg-count diagnostics.
	op       string // Operator lexeme, for invalid-operator diagnostics.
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
	case ResolverErrDuplicateFunction:
		return "Duplicate Function"
	case ResolverErrDuplicateParameter:
		return "Duplicate Parameter"
	case ResolverErrBuiltinGlobalName:
		return "Reserved Global Name"
	case ResolverErrTypeMismatch:
		return "Type Mismatch"
	case ResolverErrUndefinedName:
		return "Undefined Name"
	case ResolverErrInvalidOperator:
		return "Invalid Operator"
	case ResolverErrWrongArgCount:
		return "Wrong Argument Count"
	case ResolverErrInvalidField:
		return "Invalid Field"
	case ResolverErrInvalidIndex:
		return "Invalid Index"
	case ResolverErrBreakOutsideLoop:
		return "Break Outside Loop"
	case ResolverErrContinueOutsideLoop:
		return "Continue Outside Loop"
	case ResolverErrReturnOutsideFunction:
		return "Return Outside Function"
	case ResolverErrReturnWithValue:
		return "Return With Value"
	case ResolverErrReturnWithoutValue:
		return "Return Without Value"
	case ResolverErrEmptyArrayNoContext:
		return "Empty Array"
	case ResolverErrMixedArrayElements:
		return "Mixed Array Elements"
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
		if isReservedGlobalName(e.name) {
			return fmt.Sprintf(
				"Type name '%s' is reserved for %s",
				e.name,
				reservedGlobalTarget(e.name),
			)
		}
		return fmt.Sprintf("Type name '%s' is reserved for a built-in type", e.name)
	case ResolverErrUnknownType:
		return fmt.Sprintf("Unknown type '%s'", e.name)
	case ResolverErrDuplicateField:
		if e.owner == "" {
			return fmt.Sprintf("Field '%s' is already declared", e.name)
		}
		return fmt.Sprintf("Field '%s' is already declared in type '%s'", e.name, e.owner)
	case ResolverErrDuplicateFunction:
		return fmt.Sprintf("Function '%s' is already declared", e.name)
	case ResolverErrDuplicateParameter:
		if e.owner == "" {
			return fmt.Sprintf("Parameter '%s' is already declared", e.name)
		}
		return fmt.Sprintf("Parameter '%s' is already declared in function '%s'", e.name, e.owner)
	case ResolverErrBuiltinGlobalName:
		return fmt.Sprintf(
			"Name '%s' is reserved for %s",
			e.name,
			reservedGlobalTarget(e.name),
		)
	case ResolverErrTypeMismatch:
		return fmt.Sprintf("Expected type '%s' but found '%s'", e.expected, e.actual)
	case ResolverErrUndefinedName:
		return fmt.Sprintf("Undefined name '%s'", e.name)
	case ResolverErrInvalidOperator:
		return fmt.Sprintf("Operator '%s' cannot be applied to types '%s' and '%s'", e.op, e.name, e.owner)
	case ResolverErrWrongArgCount:
		return fmt.Sprintf("Function '%s' expects %s arguments but got %s", e.name, e.expected, e.actual)
	case ResolverErrInvalidField:
		if e.owner == "" {
			return fmt.Sprintf("Field '%s' does not exist", e.name)
		}
		return fmt.Sprintf("Type '%s' has no field '%s'", e.owner, e.name)
	case ResolverErrInvalidIndex:
		return fmt.Sprintf("Cannot index into type '%s'", e.name)
	case ResolverErrBreakOutsideLoop:
		return "'break' is only allowed inside a 'for' loop"
	case ResolverErrContinueOutsideLoop:
		return "'continue' is only allowed inside a 'for' loop"
	case ResolverErrReturnOutsideFunction:
		return "'return' is only allowed inside a function"
	case ResolverErrReturnWithValue:
		return "Return with value in a function that does not return a value"
	case ResolverErrReturnWithoutValue:
		return fmt.Sprintf("Return without value in a function that returns '%s'", e.name)
	case ResolverErrEmptyArrayNoContext:
		return "Empty array literal '[]' requires a type annotation"
	case ResolverErrMixedArrayElements:
		return fmt.Sprintf("Array elements must have the same type; found '%s' and '%s'", e.name, e.owner)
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
// reserved built-in type or global name.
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

// duplicateFunction builds a diagnostic for a function declaration whose name
// is already declared in the global value namespace. firstSpan points at the
// earlier declaration when it has a source location.
func duplicateFunction(span, firstSpan common.Span, name string) common.Diag {
	diag := common.New(ResolverError{
		tag:  ResolverErrDuplicateFunction,
		name: name,
	}, span).WithHints("Rename one of the functions")

	if firstSpan.Line != 0 {
		diag = diag.WithRelated(common.RelatedLocation{
			Span:    firstSpan,
			Message: "first declared here",
		})
	}

	return diag
}

// duplicateParameter builds a diagnostic for a function parameter whose name
// already appears in the same parameter list. firstSpan points at the earlier
// parameter.
func duplicateParameter(span, firstSpan common.Span, owner, name string) common.Diag {
	diag := common.New(ResolverError{
		tag:   ResolverErrDuplicateParameter,
		name:  name,
		owner: owner,
	}, span).WithHints("Rename one of the parameters")

	if firstSpan.Line != 0 {
		diag = diag.WithRelated(common.RelatedLocation{
			Span:    firstSpan,
			Message: "first declared here",
		})
	}

	return diag
}

// builtinGlobalName builds a diagnostic for a global declaration that uses a
// reserved built-in global name.
func builtinGlobalName(span common.Span, name string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrBuiltinGlobalName,
		name: name,
	}, span).WithHints("Choose a different name")
}

// typeMismatchDiag builds a diagnostic for a type mismatch where an expression
// of one type appears where another type was expected.
func typeMismatchDiag(span common.Span, expected, actual string) common.Diag {
	return common.New(ResolverError{
		tag:      ResolverErrTypeMismatch,
		expected: expected,
		actual:   actual,
	}, span).WithHints("Check the expression type or the expected type")
}

// undefinedNameDiag builds a diagnostic for an identifier that does not resolve
// to any symbol.
func undefinedNameDiag(span common.Span, name string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrUndefinedName,
		name: name,
	}, span).WithHints("Declare the variable with 'let' or check the spelling")
}

// invalidOperatorDiag builds a diagnostic for an operator applied to
// incompatible operand types.
func invalidOperatorDiag(span common.Span, op string, left, right string) common.Diag {
	return common.New(ResolverError{
		tag:   ResolverErrInvalidOperator,
		op:    op,
		name:  left,
		owner: right,
	}, span).WithHints("Check the operand types; only compatible type pairs are allowed")
}

// wrongArgCountDiag builds a diagnostic for a call with the wrong number of
// arguments.
func wrongArgCountDiag(span common.Span, funcName, expected, actual string) common.Diag {
	return common.New(ResolverError{
		tag:      ResolverErrWrongArgCount,
		name:     funcName,
		expected: expected,
		actual:   actual,
	}, span).WithHints("Check the number of arguments passed to the function")
}

// invalidFieldDiag builds a diagnostic for a field access that references a
// field that does not exist on the target type.
func invalidFieldDiag(span common.Span, structName, fieldName string) common.Diag {
	return common.New(ResolverError{
		tag:   ResolverErrInvalidField,
		name:  fieldName,
		owner: structName,
	}, span).WithHints("Check the field name or the struct type")
}

// invalidIndexDiag builds a diagnostic for an index operation on a non-vector
// type or with a non-Int index.
func invalidIndexDiag(span common.Span, typeName string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrInvalidIndex,
		name: typeName,
	}, span).WithHints("Only vectors can be indexed; use the correct type")
}

// breakOutsideLoopDiag builds a diagnostic for a break statement outside a loop.
func breakOutsideLoopDiag(span common.Span) common.Diag {
	return common.New(ResolverError{
		tag: ResolverErrBreakOutsideLoop,
	}, span).WithHints("Use 'break' only inside a 'for' loop body")
}

// continueOutsideLoopDiag builds a diagnostic for a continue statement outside
// a loop.
func continueOutsideLoopDiag(span common.Span) common.Diag {
	return common.New(ResolverError{
		tag: ResolverErrContinueOutsideLoop,
	}, span).WithHints("Use 'continue' only inside a 'for' loop body")
}

// returnOutsideFunctionDiag builds a diagnostic for a return statement outside
// a function body.
func returnOutsideFunctionDiag(span common.Span) common.Diag {
	return common.New(ResolverError{
		tag: ResolverErrReturnOutsideFunction,
	}, span).WithHints("Use 'return' only inside a function body")
}

// returnWithValueDiag builds a diagnostic for a return expression in a void
// function.
func returnWithValueDiag(span common.Span) common.Diag {
	return common.New(ResolverError{
		tag: ResolverErrReturnWithValue,
	}, span).WithHints("Remove the return value or add a return type to the function")
}

// returnWithoutValueDiag builds a diagnostic for a bare return in a function
// that declares a return type.
func returnWithoutValueDiag(span common.Span, expectedType string) common.Diag {
	return common.New(ResolverError{
		tag:  ResolverErrReturnWithoutValue,
		name: expectedType,
	}, span).WithHints("Add a value to the return statement")
}

// emptyArrayNoContextDiag builds a diagnostic for an empty array literal without
// a type context.
func emptyArrayNoContextDiag(span common.Span) common.Diag {
	return common.New(ResolverError{
		tag: ResolverErrEmptyArrayNoContext,
	}, span).WithHints("Add a type annotation, e.g. '[]Int' or 'let x Vec(Int) = []'")
}

// mixedArrayElementsDiag builds a diagnostic for an array literal whose elements
// have different types.
func mixedArrayElementsDiag(span common.Span, firstType, secondType string) common.Diag {
	return common.New(ResolverError{
		tag:   ResolverErrMixedArrayElements,
		name:  firstType,
		owner: secondType,
	}, span).WithHints("All elements in an array literal must have the same type")
}
