package resolver

import (
	"maki/internal/common"
	"testing"
)

func TestResolverErrorTitleAndDetails(t *testing.T) {
	tests := []struct {
		name        string
		kind        ResolverError
		src         string
		span        common.Span
		wantTitle   string
		wantDetails string
	}{
		{
			name:        "duplicate type",
			kind:        ResolverError{tag: ResolverErrDuplicateType, name: "Config"},
			wantTitle:   "Duplicate Type",
			wantDetails: "Type 'Config' is already declared",
		},
		{
			name:        "builtin type name",
			kind:        ResolverError{tag: ResolverErrBuiltinTypeName, name: "Int"},
			wantTitle:   "Reserved Type Name",
			wantDetails: "Type name 'Int' is reserved for a built-in type",
		},
		{
			name:        "vec reserved name",
			kind:        ResolverError{tag: ResolverErrBuiltinTypeName, name: "Vec"},
			wantTitle:   "Reserved Type Name",
			wantDetails: "Type name 'Vec' is reserved for the built-in vector type",
		},
		{
			name:        "type reserved builtin function name",
			kind:        ResolverError{tag: ResolverErrBuiltinTypeName, name: "print"},
			wantTitle:   "Reserved Type Name",
			wantDetails: "Type name 'print' is reserved for a built-in function",
		},
		{
			name:        "type reserved builtin module name",
			kind:        ResolverError{tag: ResolverErrBuiltinTypeName, name: "fs"},
			wantTitle:   "Reserved Type Name",
			wantDetails: "Type name 'fs' is reserved for the built-in fs module",
		},
		{
			name:        "unknown type",
			kind:        ResolverError{tag: ResolverErrUnknownType, name: "Missing"},
			wantTitle:   "Unknown Type",
			wantDetails: "Unknown type 'Missing'",
		},
		{
			name:        "duplicate field",
			kind:        ResolverError{tag: ResolverErrDuplicateField, owner: "Config", name: "std"},
			wantTitle:   "Duplicate Field",
			wantDetails: "Field 'std' is already declared in type 'Config'",
		},
		{
			name:        "duplicate field without owner",
			kind:        ResolverError{tag: ResolverErrDuplicateField, name: "std"},
			wantTitle:   "Duplicate Field",
			wantDetails: "Field 'std' is already declared",
		},
		{
			name:        "duplicate function",
			kind:        ResolverError{tag: ResolverErrDuplicateFunction, name: "build"},
			wantTitle:   "Duplicate Function",
			wantDetails: "Function 'build' is already declared",
		},
		{
			name:        "duplicate parameter",
			kind:        ResolverError{tag: ResolverErrDuplicateParameter, owner: "build", name: "flags"},
			wantTitle:   "Duplicate Parameter",
			wantDetails: "Parameter 'flags' is already declared in function 'build'",
		},
		{
			name:        "duplicate parameter without owner",
			kind:        ResolverError{tag: ResolverErrDuplicateParameter, name: "flags"},
			wantTitle:   "Duplicate Parameter",
			wantDetails: "Parameter 'flags' is already declared",
		},
		{
			name:        "reserved builtin function global name",
			kind:        ResolverError{tag: ResolverErrBuiltinGlobalName, name: "print"},
			wantTitle:   "Reserved Global Name",
			wantDetails: "Name 'print' is reserved for a built-in function",
		},
		{
			name:        "reserved builtin module global name",
			kind:        ResolverError{tag: ResolverErrBuiltinGlobalName, name: "fs"},
			wantTitle:   "Reserved Global Name",
			wantDetails: "Name 'fs' is reserved for the built-in fs module",
		},
		{
			name:        "type mismatch",
			kind:        ResolverError{tag: ResolverErrTypeMismatch, expected: "Int", actual: "String"},
			wantTitle:   "Type Mismatch",
			wantDetails: "Expected type 'Int' but found 'String'",
		},
		{
			name:        "undefined name",
			kind:        ResolverError{tag: ResolverErrUndefinedName, name: "foo"},
			wantTitle:   "Undefined Name",
			wantDetails: "Undefined name 'foo'",
		},
		{
			name:        "invalid operator",
			kind:        ResolverError{tag: ResolverErrInvalidOperator, op: "+", name: "String", owner: "Int"},
			wantTitle:   "Invalid Operator",
			wantDetails: "Operator '+' cannot be applied to types 'String' and 'Int'",
		},
		{
			name:        "wrong arg count",
			kind:        ResolverError{tag: ResolverErrWrongArgCount, name: "f", expected: "2", actual: "1"},
			wantTitle:   "Wrong Argument Count",
			wantDetails: "Function 'f' expects 2 arguments but got 1",
		},
		{
			name:        "invalid field with owner",
			kind:        ResolverError{tag: ResolverErrInvalidField, name: "bar", owner: "S"},
			wantTitle:   "Invalid Field",
			wantDetails: "Type 'S' has no field 'bar'",
		},
		{
			name:        "invalid field without owner",
			kind:        ResolverError{tag: ResolverErrInvalidField, name: "bar"},
			wantTitle:   "Invalid Field",
			wantDetails: "Field 'bar' does not exist",
		},
		{
			name:        "invalid index",
			kind:        ResolverError{tag: ResolverErrInvalidIndex, name: "Int"},
			wantTitle:   "Invalid Index",
			wantDetails: "Cannot index into type 'Int'",
		},
		{
			name:        "break outside loop",
			kind:        ResolverError{tag: ResolverErrBreakOutsideLoop},
			wantTitle:   "Break Outside Loop",
			wantDetails: "'break' is only allowed inside a 'for' loop",
		},
		{
			name:        "continue outside loop",
			kind:        ResolverError{tag: ResolverErrContinueOutsideLoop},
			wantTitle:   "Continue Outside Loop",
			wantDetails: "'continue' is only allowed inside a 'for' loop",
		},
		{
			name:        "return outside function",
			kind:        ResolverError{tag: ResolverErrReturnOutsideFunction},
			wantTitle:   "Return Outside Function",
			wantDetails: "'return' is only allowed inside a function",
		},
		{
			name:        "return with value",
			kind:        ResolverError{tag: ResolverErrReturnWithValue},
			wantTitle:   "Return With Value",
			wantDetails: "Return with value in a function that does not return a value",
		},
		{
			name:        "return without value",
			kind:        ResolverError{tag: ResolverErrReturnWithoutValue, name: "Int"},
			wantTitle:   "Return Without Value",
			wantDetails: "Return without value in a function that returns 'Int'",
		},
		{
			name:        "empty array no context",
			kind:        ResolverError{tag: ResolverErrEmptyArrayNoContext},
			wantTitle:   "Empty Array",
			wantDetails: "Empty array literal '[]' requires a type annotation",
		},
		{
			name:        "mixed array elements",
			kind:        ResolverError{tag: ResolverErrMixedArrayElements, name: "Int", owner: "String"},
			wantTitle:   "Mixed Array Elements",
			wantDetails: "Array elements must have the same type; found 'Int' and 'String'",
		},
		{
			name:        "unknown tag fallback",
			kind:        ResolverError{tag: ResolverErrorTag(255)},
			wantTitle:   "Semantic Error",
			wantDetails: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.kind.Title(); got != tt.wantTitle {
				t.Errorf("Title() = %q, want %q", got, tt.wantTitle)
			}
			if got := tt.kind.Details(tt.src, tt.span); got != tt.wantDetails {
				t.Errorf("Details() = %q, want %q", got, tt.wantDetails)
			}
		})
	}
}

func TestResolverErrorConstructors(t *testing.T) {
	span := common.Span{Line: 3, Col: 5, Pos: 12, Len: 3}
	firstSpan := common.Span{Line: 1, Col: 5, Pos: 4, Len: 3}

	tests := []struct {
		name       string
		diag       common.Diag
		wantTag    ResolverErrorTag
		wantName   string
		wantOwner  string
		wantSpan   common.Span
		hasRelated bool
	}{
		{
			name:       "duplicate type",
			diag:       duplicateType(span, firstSpan, "Foo"),
			wantTag:    ResolverErrDuplicateType,
			wantName:   "Foo",
			wantSpan:   span,
			hasRelated: true,
		},
		{
			name:       "builtin type name",
			diag:       builtinTypeName(span, "Int"),
			wantTag:    ResolverErrBuiltinTypeName,
			wantName:   "Int",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "unknown type",
			diag:       unknownType(span, "Missing"),
			wantTag:    ResolverErrUnknownType,
			wantName:   "Missing",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "duplicate field",
			diag:       duplicateField(span, firstSpan, "Config", "std"),
			wantTag:    ResolverErrDuplicateField,
			wantName:   "std",
			wantOwner:  "Config",
			wantSpan:   span,
			hasRelated: true,
		},
		{
			name:       "duplicate function",
			diag:       duplicateFunction(span, firstSpan, "build"),
			wantTag:    ResolverErrDuplicateFunction,
			wantName:   "build",
			wantSpan:   span,
			hasRelated: true,
		},
		{
			name:       "duplicate parameter",
			diag:       duplicateParameter(span, firstSpan, "build", "flags"),
			wantTag:    ResolverErrDuplicateParameter,
			wantName:   "flags",
			wantOwner:  "build",
			wantSpan:   span,
			hasRelated: true,
		},
		{
			name:       "builtin global name",
			diag:       builtinGlobalName(span, "print"),
			wantTag:    ResolverErrBuiltinGlobalName,
			wantName:   "print",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "type mismatch",
			diag:       typeMismatchDiag(span, "Int", "String"),
			wantTag:    ResolverErrTypeMismatch,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "undefined name",
			diag:       undefinedNameDiag(span, "foo"),
			wantTag:    ResolverErrUndefinedName,
			wantName:   "foo",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "invalid operator",
			diag:       invalidOperatorDiag(span, "+", "String", "Int"),
			wantTag:    ResolverErrInvalidOperator,
			wantName:   "String",
			wantOwner:  "Int",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "wrong arg count",
			diag:       wrongArgCountDiag(span, "f", "2", "1"),
			wantTag:    ResolverErrWrongArgCount,
			wantName:   "f",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "invalid field",
			diag:       invalidFieldDiag(span, "S", "bar"),
			wantTag:    ResolverErrInvalidField,
			wantName:   "bar",
			wantOwner:  "S",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "invalid index",
			diag:       invalidIndexDiag(span, "Int"),
			wantTag:    ResolverErrInvalidIndex,
			wantName:   "Int",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "break outside loop",
			diag:       breakOutsideLoopDiag(span),
			wantTag:    ResolverErrBreakOutsideLoop,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "continue outside loop",
			diag:       continueOutsideLoopDiag(span),
			wantTag:    ResolverErrContinueOutsideLoop,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "return outside function",
			diag:       returnOutsideFunctionDiag(span),
			wantTag:    ResolverErrReturnOutsideFunction,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "return with value",
			diag:       returnWithValueDiag(span),
			wantTag:    ResolverErrReturnWithValue,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "return without value",
			diag:       returnWithoutValueDiag(span, "Int"),
			wantTag:    ResolverErrReturnWithoutValue,
			wantName:   "Int",
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "empty array no context",
			diag:       emptyArrayNoContextDiag(span),
			wantTag:    ResolverErrEmptyArrayNoContext,
			wantSpan:   span,
			hasRelated: false,
		},
		{
			name:       "mixed array elements",
			diag:       mixedArrayElementsDiag(span, "Int", "String"),
			wantTag:    ResolverErrMixedArrayElements,
			wantName:   "Int",
			wantOwner:  "String",
			wantSpan:   span,
			hasRelated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.diag.Span != tt.wantSpan {
				t.Errorf("span = %+v, want %+v", tt.diag.Span, tt.wantSpan)
			}

			kind, ok := tt.diag.Kind.(ResolverError)
			if !ok {
				t.Fatalf("kind = %T, want ResolverError", tt.diag.Kind)
			}
			if kind.Tag() != tt.wantTag {
				t.Errorf("tag = %v, want %v", kind.Tag(), tt.wantTag)
			}
			if kind.name != tt.wantName {
				t.Errorf("name = %q, want %q", kind.name, tt.wantName)
			}
			if kind.owner != tt.wantOwner {
				t.Errorf("owner = %q, want %q", kind.owner, tt.wantOwner)
			}

			if tt.hasRelated {
				if len(tt.diag.Related) != 1 {
					t.Fatalf("related = %d, want 1", len(tt.diag.Related))
				}
				if tt.diag.Related[0].Span != firstSpan {
					t.Errorf("related span = %+v, want %+v", tt.diag.Related[0].Span, firstSpan)
				}
				if got, want := tt.diag.Related[0].Message, "first declared here"; got != want {
					t.Errorf("related message = %q, want %q", got, want)
				}
			} else if len(tt.diag.Related) != 0 {
				t.Errorf("related = %+v, want none", tt.diag.Related)
			}

			if len(tt.diag.Hints) == 0 {
				t.Error("hints = none, want actionable hint")
			}
		})
	}
}

func TestDuplicateDiagnosticsOmitZeroRelatedSpan(t *testing.T) {
	span := common.Span{Line: 2, Col: 1, Pos: 10, Len: 3}

	diag := duplicateType(span, common.Span{}, "Foo")
	if len(diag.Related) != 0 {
		t.Fatalf("duplicate type related = %+v, want none", diag.Related)
	}

	fieldDiag := duplicateField(span, common.Span{}, "S", "x")
	if len(fieldDiag.Related) != 0 {
		t.Fatalf("duplicate field related = %+v, want none", fieldDiag.Related)
	}

	functionDiag := duplicateFunction(span, common.Span{}, "f")
	if len(functionDiag.Related) != 0 {
		t.Fatalf("duplicate function related = %+v, want none", functionDiag.Related)
	}

	parameterDiag := duplicateParameter(span, common.Span{}, "f", "x")
	if len(parameterDiag.Related) != 0 {
		t.Fatalf("duplicate parameter related = %+v, want none", parameterDiag.Related)
	}
}
