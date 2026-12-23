package resolver

import (
	"maki/internal/common"
	"testing"
)

// resolveValid is a helper that parses valid source, runs the full resolve
// pipeline, and asserts zero diagnostics.
func resolveValid(t *testing.T, src string) *TypedProgram {
	t.Helper()
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, diags := Resolve(program, src, &types, &symbols)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	if prog == nil {
		t.Fatal("TypedProgram is nil")
	}
	return prog
}

// resolveWithDiags is a helper that parses valid source, runs the full resolve
// pipeline, and returns diagnostics.
func resolveWithDiags(t *testing.T, src string) []common.Diag {
	t.Helper()
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	_, diags := Resolve(program, src, &types, &symbols)
	return diags
}

// wantTag asserts that diagnostics contain at least one entry with the given
// tag and span line.
func wantTag(t *testing.T, diags []common.Diag, tag ResolverErrorTag, line uint) {
	t.Helper()
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == tag && d.Span.Line == line {
			return // found
		}
	}
	t.Errorf("expected diagnostic tag %v at line %d, got %+v", tag, line, diags)
}

// ==========================================
// Acceptance Tests
// ==========================================

func TestAcceptLiteralTypes(t *testing.T) {
	src := "" +
		"let a = 42\n" +
		"let b = true\n" +
		"let c = \"hello\"\n"
	prog := resolveValid(t, src)
	if len(prog.Statements) != 3 {
		t.Fatalf("statements = %d, want 3", len(prog.Statements))
	}

	// a: Int
	aLet := prog.Statements[0].(*TypedLetStmt)
	if aLet.Value.Type() != TypeIdInt {
		t.Errorf("a type = %v, want TypeIdInt", aLet.Value.Type())
	}

	// b: Bool
	bLet := prog.Statements[1].(*TypedLetStmt)
	if bLet.Value.Type() != TypeIdBool {
		t.Errorf("b type = %v, want TypeIdBool", bLet.Value.Type())
	}

	// c: String
	cLet := prog.Statements[2].(*TypedLetStmt)
	if cLet.Value.Type() != TypeIdString {
		t.Errorf("c type = %v, want TypeIdString", cLet.Value.Type())
	}
}

func TestAcceptIdentifierResolution(t *testing.T) {
	src := "" +
		"let x = 10\n" +
		"let y = x\n"
	prog := resolveValid(t, src)

	yLet := prog.Statements[1].(*TypedLetStmt)
	ident, ok := yLet.Value.(*TypedIdentifierExpr)
	if !ok {
		t.Fatalf("y value = %T, want *TypedIdentifierExpr", yLet.Value)
	}
	if ident.Type() != TypeIdInt {
		t.Errorf("y type = %v, want TypeIdInt", ident.Type())
	}
	if ident.Ref == SymbolIdError {
		t.Error("y Ref = SymbolIdError, want valid SymbolId")
	}
}

func TestAcceptFunctionCall(t *testing.T) {
	src := "" +
		"def add(x Int, y Int) Int {\n" +
		"    return x + y\n" +
		"}\n" +
		"let result = add(1, 2)\n"
	prog := resolveValid(t, src)

	resultLet := prog.Statements[0].(*TypedLetStmt)
	if resultLet.Value.Type() != TypeIdInt {
		t.Errorf("result type = %v, want TypeIdInt", resultLet.Value.Type())
	}
}

func TestAcceptStructLiteralAndFieldAccess(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"    y Int\n" +
		"}\n" +
		"let p = Point { x = 1, y = 2 }\n" +
		"let px = p.x\n"
	prog := resolveValid(t, src)

	pLet := prog.Statements[0].(*TypedLetStmt)
	pointType, ok := prog.Types.Names()["Point"]
	if !ok {
		t.Fatal("Point type not registered")
	}
	if pLet.Value.Type() != pointType {
		t.Errorf("p type = %v, want Point (%v)", pLet.Value.Type(), pointType)
	}

	pxLet := prog.Statements[1].(*TypedLetStmt)
	if pxLet.Value.Type() != TypeIdInt {
		t.Errorf("px type = %v, want TypeIdInt", pxLet.Value.Type())
	}
}

func TestAcceptArrayLiteral(t *testing.T) {
	src := "" +
		"let xs = [1, 2, 3]\n" +
		"let ys Vec(Int) = []\n"
	prog := resolveValid(t, src)

	xsLet := prog.Statements[0].(*TypedLetStmt)
	arrLit, ok := xsLet.Value.(*TypedArrayLiteralExpr)
	if !ok {
		t.Fatalf("xs value = %T, want *TypedArrayLiteralExpr", xsLet.Value)
	}
	if len(arrLit.Elements) != 3 {
		t.Errorf("xs elements = %d, want 3", len(arrLit.Elements))
	}
	// xs should have Vec(Int) type.
	vecInt := prog.Types.vecOf(TypeIdInt)
	if xsLet.Value.Type() != vecInt {
		t.Errorf("xs type = %v, want Vec(Int) (%v)", xsLet.Value.Type(), vecInt)
	}

	ysLet := prog.Statements[1].(*TypedLetStmt)
	if ysLet.Value.Type() != vecInt {
		t.Errorf("ys type = %v, want Vec(Int) (%v)", ysLet.Value.Type(), vecInt)
	}
}

func TestAcceptIfStatement(t *testing.T) {
	src := "" +
		"let x = 10\n" +
		"if x > 5 {\n" +
		"    let y = 1\n" +
		"}\n"
	resolveValid(t, src)
}

func TestAcceptForLoop(t *testing.T) {
	src := "" +
		"let xs = [1, 2, 3]\n" +
		"for x in xs {\n" +
		"    let y = x\n" +
		"}\n" +
		"for true {\n" +
		"    break\n" +
		"}\n"
	resolveValid(t, src)
}

func TestAcceptReturnTyped(t *testing.T) {
	src := "" +
		"def f() Int {\n" +
		"    return 42\n" +
		"}\n"
	prog := resolveValid(t, src)
	if len(prog.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", prog.Diagnostics)
	}
}

func TestAcceptReturnVoid(t *testing.T) {
	src := "" +
		"def f() {\n" +
		"    return\n" +
		"}\n"
	resolveValid(t, src)
}

func TestAcceptFallback(t *testing.T) {
	src := "" +
		"let x = 1 else 2\n"
	prog := resolveValid(t, src)

	xLet := prog.Statements[0].(*TypedLetStmt)
	if xLet.Value.Type() != TypeIdInt {
		t.Errorf("x type = %v, want TypeIdInt", xLet.Value.Type())
	}
}

func TestAcceptBuiltinCall(t *testing.T) {
	src := "print(\"hello\")\n"
	resolveValid(t, src)
}

func TestAcceptFSModuleCall(t *testing.T) {
	src := "let content = fs.read(\"/path\")\n"
	prog := resolveValid(t, src)

	contentLet := prog.Statements[0].(*TypedLetStmt)
	if contentLet.Value.Type() != TypeIdString {
		t.Errorf("content type = %v, want TypeIdString", contentLet.Value.Type())
	}
}

func TestAcceptIndexExpr(t *testing.T) {
	src := "" +
		"let xs = [1, 2, 3]\n" +
		"let x = xs[0]\n"
	prog := resolveValid(t, src)

	xLet := prog.Statements[1].(*TypedLetStmt)
	if xLet.Value.Type() != TypeIdInt {
		t.Errorf("x type = %v, want TypeIdInt", xLet.Value.Type())
	}
}

func TestAcceptUnaryOperators(t *testing.T) {
	src := "" +
		"let a = -10\n" +
		"let b = !true\n"
	prog := resolveValid(t, src)

	aLet := prog.Statements[0].(*TypedLetStmt)
	if aLet.Value.Type() != TypeIdInt {
		t.Errorf("a type = %v, want TypeIdInt", aLet.Value.Type())
	}

	bLet := prog.Statements[1].(*TypedLetStmt)
	if bLet.Value.Type() != TypeIdBool {
		t.Errorf("b type = %v, want TypeIdBool", bLet.Value.Type())
	}
}

func TestAcceptBinaryOperators(t *testing.T) {
	src := "" +
		"let a = 1 + 2\n" +
		"let b = 3 * 4\n" +
		"let c = \"a\" + \"b\"\n" +
		"let d = 1 == 2\n" +
		"let e = 1 < 2\n" +
		"let f = true && false\n"
	prog := resolveValid(t, src)

	// a: Int+Int → Int
	aLet := prog.Statements[0].(*TypedLetStmt)
	if aLet.Value.Type() != TypeIdInt {
		t.Errorf("a type = %v, want TypeIdInt", aLet.Value.Type())
	}

	// c: String+String → String
	cLet := prog.Statements[2].(*TypedLetStmt)
	if cLet.Value.Type() != TypeIdString {
		t.Errorf("c type = %v, want TypeIdString", cLet.Value.Type())
	}

	// d: Int==Int → Bool
	dLet := prog.Statements[3].(*TypedLetStmt)
	if dLet.Value.Type() != TypeIdBool {
		t.Errorf("d type = %v, want TypeIdBool", dLet.Value.Type())
	}

	// f: Bool&&Bool → Bool
	fLet := prog.Statements[5].(*TypedLetStmt)
	if fLet.Value.Type() != TypeIdBool {
		t.Errorf("f type = %v, want TypeIdBool", fLet.Value.Type())
	}
}

func TestAcceptShadowing(t *testing.T) {
	src := "" +
		"let x = 1\n" +
		"if true {\n" +
		"    let x = \"hello\"\n" +
		"    let y = x\n" +
		"}\n" +
		"let z = x\n"
	prog := resolveValid(t, src)

	// Inner x should be String (shadowed inside if body).
	ifStmt := prog.Statements[1].(*TypedIfStmt)
	bodyLet := ifStmt.Branches[0].Body.Stmts[0].(*TypedLetStmt)
	if bodyLet.Value.Type() != TypeIdString {
		t.Errorf("inner x type = %v, want TypeIdString", bodyLet.Value.Type())
	}

	// y should be String (shadowed x).
	yLet := ifStmt.Branches[0].Body.Stmts[1].(*TypedLetStmt)
	if yLet.Value.Type() != TypeIdString {
		t.Errorf("y type = %v, want TypeIdString", yLet.Value.Type())
	}

	// z should be Int (outer x).
	zLet := prog.Statements[2].(*TypedLetStmt)
	if zLet.Value.Type() != TypeIdInt {
		t.Errorf("z type = %v, want TypeIdInt", zLet.Value.Type())
	}
}

func TestAcceptFunctionParamScope(t *testing.T) {
	src := "" +
		"def f(x Int) Int {\n" +
		"    return x\n" +
		"}\n"
	resolveValid(t, src)
}

func TestAcceptForIterVarScope(t *testing.T) {
	src := "" +
		"let xs = [1, 2, 3]\n" +
		"for x in xs {\n" +
		"    let y = x\n" +
		"}\n"
	prog := resolveValid(t, src)

	// Check y has type Int (x is the iteration variable of Vec(Int)).
	forStmt := prog.Statements[1].(*TypedForStmt)
	yLet := forStmt.Body.Stmts[0].(*TypedLetStmt)
	if yLet.Value.Type() != TypeIdInt {
		t.Errorf("y type = %v, want TypeIdInt", yLet.Value.Type())
	}
}

// ==========================================
// Rejection Tests
// ==========================================

func TestRejectTypeMismatch(t *testing.T) {
	src := "let x Int = \"hello\"\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 1)
}

func TestRejectUndefinedName(t *testing.T) {
	src := "let x = y\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrUndefinedName, 1)
}

func TestRejectInvalidOperator(t *testing.T) {
	src := "let x = 1 + \"hello\"\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidOperator, 1)
}

func TestRejectWrongArgCount(t *testing.T) {
	src := "" +
		"def f(x Int) Int {\n" +
		"    return x\n" +
		"}\n" +
		"let x = f(1, 2)\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrWrongArgCount, 4)
}

func TestRejectInvalidField(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"}\n" +
		"let p = Point { x = 1 }\n" +
		"let z = p.z\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidField, 5)
}

func TestRejectInvalidIndex(t *testing.T) {
	src := "let x = 42[0]\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidIndex, 1)
}

func TestRejectBreakOutsideLoop(t *testing.T) {
	src := "break\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrBreakOutsideLoop, 1)
}

func TestRejectContinueOutsideLoop(t *testing.T) {
	src := "continue\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrContinueOutsideLoop, 1)
}

func TestRejectReturnOutsideFunction(t *testing.T) {
	src := "return 42\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrReturnOutsideFunction, 1)
}

func TestRejectReturnWithValue(t *testing.T) {
	src := "" +
		"def f() {\n" +
		"    return 42\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrReturnWithValue, 2)
}

func TestRejectReturnWithoutValue(t *testing.T) {
	src := "" +
		"def f() Int {\n" +
		"    return\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrReturnWithoutValue, 2)
}

func TestRejectEmptyArrayNoContext(t *testing.T) {
	src := "let x = []\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrEmptyArrayNoContext, 1)
}

func TestRejectMixedArrayElements(t *testing.T) {
	src := "let x = [1, \"hello\"]\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrMixedArrayElements, 1)
}

func TestRejectAssignmentTypeMismatch(t *testing.T) {
	src := "" +
		"let x = 1\n" +
		"x = \"hello\"\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 2)
}

func TestRejectIfConditionNotBool(t *testing.T) {
	src := "" +
		"if 42 {\n" +
		"    let x = 1\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 1)
}

func TestRejectForConditionNotBool(t *testing.T) {
	src := "" +
		"for 42 {\n" +
		"    break\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 1)
}

func TestRejectForIterableNotVec(t *testing.T) {
	src := "" +
		"for x in 42 {\n" +
		"    let y = x\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidIndex, 1)
}

// ==========================================
// Task Group 6: Poison Tolerance
// ==========================================

func TestPoisonProgramProducesTypedProgram(t *testing.T) {
	src := "" +
		"def S {\n" +
		"    123\n" + // syntax error: field without name
		"}\n" +
		"let x = 42\n"
	program := parsePoisonedProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	if prog == nil {
		t.Fatal("TypedProgram is nil for poisoned AST")
	}

	// The let x = 42 should still resolve correctly.
	if len(prog.Statements) != 1 {
		t.Fatalf("statements = %d, want 1", len(prog.Statements))
	}
	xLet := prog.Statements[0].(*TypedLetStmt)
	if xLet.Value.Type() != TypeIdInt {
		t.Errorf("x type = %v, want TypeIdInt", xLet.Value.Type())
	}
}

// TestPoisonLetNoCascadeUndefinedName verifies that a let binding initialized
// from an undefined identifier does not cascade "undefined name" diagnostics
// when the poisoned binding is later referenced.
func TestPoisonLetNoCascadeUndefinedName(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"let y = x\n"
	diags := resolveWithDiags(t, src)

	// Should have exactly one undefinedNameDiag for 'undefined_var'.
	count := 0
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrUndefinedName {
			count++
			if d.Span.Line != 1 {
				t.Errorf("undefinedNameDiag at line %d, want 1", d.Span.Line)
			}
		}
	}
	if count != 1 {
		t.Errorf("expected 1 UndefinedName diagnostic, got %d: %+v", count, diags)
	}
}

// TestPoisonLetBindingTypeIsError verifies that a let binding initialized from
// an undefined identifier (poison) is bound with TypeIdError.
func TestPoisonLetBindingTypeIsError(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"let y = x\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	// x should have TypeIdError type.
	xLet := prog.Statements[0].(*TypedLetStmt)
	if xLet.Value.Type() != TypeIdError {
		t.Errorf("x type = %v, want TypeIdError (poison)", xLet.Value.Type())
	}

	// y should also have TypeIdError (references poisoned x).
	yLet := prog.Statements[1].(*TypedLetStmt)
	if yLet.Value.Type() != TypeIdError {
		t.Errorf("y type = %v, want TypeIdError (poison)", yLet.Value.Type())
	}
}

// TestPoisonLetNoCascadeGlobal verifies the same non-cascading behavior for
// module-level let bindings with poison.
func TestPoisonLetNoCascadeGlobal(t *testing.T) {
	src := "" +
		"def f(x Int) Int {\n" +
		"    let a = unknown\n" +
		"    let b = a\n" +
		"    return b\n" +
		"}\n"
	diags := resolveWithDiags(t, src)

	// Should have one undefinedNameDiag for 'unknown', no additional cascading
	// for 'a' or 'b'.
	count := 0
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrUndefinedName {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected 1 UndefinedName diagnostic, got %d: %+v", count, diags)
	}
}

// TestPoisonBinarySuppressesErrors verifies that poison operands in binary
// expressions suppress cascading operator mismatch errors.
func TestPoisonBinarySuppressesErrors(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"let y = x + 1\n"
	diags := resolveWithDiags(t, src)

	// Should have one undefinedNameDiag, not an extra InvalidOperator.
	count := 0
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrInvalidOperator {
			t.Errorf("unexpected InvalidOperator diagnostic: %+v", d)
		}
		if kind.Tag() == ResolverErrUndefinedName {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected 1 UndefinedName diagnostic, got %d: %+v", count, diags)
	}
}

// TestPoisonUnarySuppressesErrors verifies that a poison operand in a unary
// expression suppresses cascading operator mismatch errors.
func TestPoisonUnarySuppressesErrors(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"let y = -x\n"
	diags := resolveWithDiags(t, src)

	// Should have one undefinedNameDiag, not an extra InvalidOperator.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrInvalidOperator {
			t.Errorf("unexpected InvalidOperator diagnostic: %+v", d)
		}
	}
}

// TestPoisonCallArgSuppressesErrors verifies that a poison argument to a
// function call does not cascade a type mismatch diagnostic.
func TestPoisonCallArgSuppressesErrors(t *testing.T) {
	src := "" +
		"def f(x Int) { }\n" +
		"let a = undefined_var\n" +
		"f(a)\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for the call arg.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison call arg: %+v", d)
		}
	}
}

// TestPoisonReturnSuppressesErrors verifies that a poison value in a return
// statement does not cascade a return type mismatch diagnostic.
func TestPoisonReturnSuppressesErrors(t *testing.T) {
	src := "" +
		"def f() Int {\n" +
		"    let a = undefined_var\n" +
		"    return a\n" +
		"}\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for return.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison return: %+v", d)
		}
	}
}

// TestPoisonIfCondSuppressesErrors verifies that a poison value as an if
// condition does not cascade a type mismatch diagnostic.
func TestPoisonIfCondSuppressesErrors(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"if x {\n" +
		"    let y = 1\n" +
		"}\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for condition.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison condition: %+v", d)
		}
	}
}

// TestPoisonForCondSuppressesErrors verifies that a poison value as a for
// condition does not cascade a type mismatch diagnostic.
func TestPoisonForCondSuppressesErrors(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"for x {\n" +
		"    break\n" +
		"}\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for condition.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison for-condition: %+v", d)
		}
	}
}

// TestPoisonAssignSuppressesErrors verifies that a poison value in an
// assignment does not cascade a type mismatch diagnostic.
func TestPoisonAssignSuppressesErrors(t *testing.T) {
	src := "" +
		"let x = 1\n" +
		"let y = undefined_var\n" +
		"x = y\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for assignment.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison assignment: %+v", d)
		}
	}
}

// TestPoisonFallbackSuppressesErrors verifies that poison in a fallback
// expression does not cascade a type mismatch diagnostic.
func TestPoisonFallbackSuppressesErrors(t *testing.T) {
	src := "" +
		"let x = 1 else undefined_var\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no type mismatch for fallback sides.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrTypeMismatch {
			t.Errorf("unexpected TypeMismatch diagnostic for poison fallback: %+v", d)
		}
	}
}

// TestPoisonStructFieldPropagation verifies that a struct type with a poisoned
// field type annotation resolves without crashing and the struct still exists.
func TestPoisonStructFieldPropagation(t *testing.T) {
	// A struct with a field that has an unknown type (poison).
	src := "" +
		"def Widget {\n" +
		"    name String\n" +
		"    data UnknownType\n" +
		"}\n" +
		"let w = Widget { name = \"test\" }\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	if prog == nil {
		t.Fatal("TypedProgram is nil with poisoned struct field")
	}
	// The struct type Widget should exist (possibly as ErrorType).
	widgetID, ok := prog.Types.Names()["Widget"]
	if !ok {
		t.Fatal("Widget type not registered")
	}
	_ = widgetID
}

// TestPoisonFunctionParamPropagation verifies that a function with a poisoned
// parameter type resolves without crashing.
func TestPoisonFunctionParamPropagation(t *testing.T) {
	src := "" +
		"def f(x UnknownType) {\n" +
		"    let y = x\n" +
		"}\n" +
		"let z = 42\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	if prog == nil {
		t.Fatal("TypedProgram is nil with poisoned function param")
	}
	// The unrelated `let z = 42` should resolve correctly.
	zLet := prog.Statements[0].(*TypedLetStmt)
	if zLet.Value.Type() != TypeIdInt {
		t.Errorf("z type = %v, want TypeIdInt", zLet.Value.Type())
	}
}

// TestPoisonVecFieldPropagation verifies that a struct with a Vec(UnknownType)
// field resolves without crashing.
func TestPoisonVecFieldPropagation(t *testing.T) {
	src := "" +
		"def Container {\n" +
		"    items Vec(UnknownType)\n" +
		"}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	_ = types
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	if prog == nil {
		t.Fatal("TypedProgram is nil with poisoned Vec field")
	}
}

// TestPoisonIndexSuppressesErrors verifies that index on a poison target does
// not cascade an invalid-index diagnostic.
func TestPoisonIndexSuppressesErrors(t *testing.T) {
	src := "" +
		"let x = undefined_var\n" +
		"let y = x[0]\n"
	diags := resolveWithDiags(t, src)

	// Should have undefinedNameDiag, but no invalid-index diagnostic.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrInvalidIndex {
			t.Errorf("unexpected InvalidIndex diagnostic for poison index: %+v", d)
		}
	}
}

// ==========================================
// Empty Array Context Tests
// ==========================================

func TestAcceptEmptyArrayAnnotation(t *testing.T) {
	src := "let xs Vec(Int) = []\n"
	prog := resolveValid(t, src)
	xsLet := prog.Statements[0].(*TypedLetStmt)
	vecInt := prog.Types.vecOf(TypeIdInt)
	if xsLet.Value.Type() != vecInt {
		t.Errorf("xs type = %v, want Vec(Int) (%v)", xsLet.Value.Type(), vecInt)
	}
}

func TestAcceptEmptyArrayFunctionArg(t *testing.T) {
	src := "" +
		"def f(xs Vec(String)) {\n" +
		"}\n" +
		"f([])\n"
	// Empty array in function argument position infers its type from the
	// parameter type (Vec(String)). This must produce zero diagnostics.
	prog := resolveValid(t, src)

	if len(prog.Statements) != 1 {
		t.Fatalf("statements = %d, want 1", len(prog.Statements))
	}
	// f([]) is an expression statement; verify the call argument resolved.
	exprStmt := prog.Statements[0].(*TypedExprStmt)
	call, ok := exprStmt.Value.(*TypedCallExpr)
	if !ok {
		t.Fatalf("value = %T, want *TypedCallExpr", exprStmt.Value)
	}
	if len(call.Args) != 1 {
		t.Fatalf("args = %d, want 1", len(call.Args))
	}
	vecString := prog.Types.vecOf(TypeIdString)
	if call.Args[0].Type() != vecString {
		t.Errorf("argument type = %v, want Vec(String) (%v)", call.Args[0].Type(), vecString)
	}
}

func TestRejectMixedArrayElementsDetailed(t *testing.T) {
	src := "let x = [1, \"hello\"]\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrMixedArrayElements, 1)

	// Also verify the diagnostic details.
	for _, d := range diags {
		kind, ok := d.Kind.(ResolverError)
		if !ok {
			continue
		}
		if kind.Tag() == ResolverErrMixedArrayElements {
			if kind.name != "Int" {
				t.Errorf("first element type = %q, want Int", kind.name)
			}
			if kind.owner != "String" {
				t.Errorf("second element type = %q, want String", kind.owner)
			}
		}
	}
}

// ==========================================
// Task Group 5: Operator Type Compatibility
// ==========================================
// Comprehensive tests for every binary and unary operator from the plan.

func TestAcceptBinaryOpArithmetic(t *testing.T) {
	src := "" +
		"let add = 1 + 2\n" +
		"let sub = 5 - 3\n" +
		"let mul = 4 * 7\n" +
		"let div = 10 / 2\n" +
		"let mod = 10 % 3\n"
	prog := resolveValid(t, src)
	stmts := prog.Statements
	check := func(idx int, name string, want TypeId) {
		let := stmts[idx].(*TypedLetStmt)
		if let.Value.Type() != want {
			t.Errorf("%s type = %v, want %v", name, let.Value.Type(), want)
		}
	}
	check(0, "add", TypeIdInt)
	check(1, "sub", TypeIdInt)
	check(2, "mul", TypeIdInt)
	check(3, "div", TypeIdInt)
	check(4, "mod", TypeIdInt)
}

func TestAcceptBinaryOpLogical(t *testing.T) {
	src := "" +
		"let and = true && false\n" +
		"let or = true || false\n"
	prog := resolveValid(t, src)
	stmts := prog.Statements
	for i, name := range []string{"and", "or"} {
		let := stmts[i].(*TypedLetStmt)
		if let.Value.Type() != TypeIdBool {
			t.Errorf("%s type = %v, want TypeIdBool", name, let.Value.Type())
		}
	}
}

func TestAcceptBinaryOpEquality(t *testing.T) {
	src := "" +
		"let eq_int = 1 == 2\n" +
		"let ne_int = 1 != 2\n" +
		"let eq_str = \"a\" == \"b\"\n" +
		"let ne_str = \"a\" != \"b\"\n" +
		"let eq_bool = true == false\n" +
		"let ne_bool = true != false\n"
	prog := resolveValid(t, src)
	stmts := prog.Statements
	for i, name := range []string{"eq_int", "ne_int", "eq_str", "ne_str", "eq_bool", "ne_bool"} {
		let := stmts[i].(*TypedLetStmt)
		if let.Value.Type() != TypeIdBool {
			t.Errorf("%s type = %v, want TypeIdBool", name, let.Value.Type())
		}
	}
}

func TestAcceptBinaryOpComparison(t *testing.T) {
	src := "" +
		"let lt_int = 1 < 2\n" +
		"let le_int = 1 <= 2\n" +
		"let gt_int = 2 > 1\n" +
		"let ge_int = 2 >= 1\n" +
		"let lt_str = \"a\" < \"b\"\n" +
		"let le_str = \"a\" <= \"b\"\n" +
		"let gt_str = \"b\" > \"a\"\n" +
		"let ge_str = \"b\" >= \"a\"\n"
	prog := resolveValid(t, src)
	stmts := prog.Statements
	for i, name := range []string{"lt_int", "le_int", "gt_int", "ge_int", "lt_str", "le_str", "gt_str", "ge_str"} {
		let := stmts[i].(*TypedLetStmt)
		if let.Value.Type() != TypeIdBool {
			t.Errorf("%s type = %v, want TypeIdBool", name, let.Value.Type())
		}
	}
}

func TestAcceptBinaryOpStringConcat(t *testing.T) {
	src := "let s = \"hello\" + \" \" + \"world\"\n"
	prog := resolveValid(t, src)
	let := prog.Statements[0].(*TypedLetStmt)
	if let.Value.Type() != TypeIdString {
		t.Errorf("s type = %v, want TypeIdString", let.Value.Type())
	}
}

func TestAcceptUnaryOpNegation(t *testing.T) {
	src := "" +
		"let a = -42\n" +
		"let b = -(1 + 2)\n"
	prog := resolveValid(t, src)
	for i, name := range []string{"a", "b"} {
		let := prog.Statements[i].(*TypedLetStmt)
		if let.Value.Type() != TypeIdInt {
			t.Errorf("%s type = %v, want TypeIdInt", name, let.Value.Type())
		}
	}
}

func TestAcceptUnaryOpNot(t *testing.T) {
	src := "" +
		"let a = !true\n" +
		"let b = !(false || true)\n"
	prog := resolveValid(t, src)
	for i, name := range []string{"a", "b"} {
		let := prog.Statements[i].(*TypedLetStmt)
		if let.Value.Type() != TypeIdBool {
			t.Errorf("%s type = %v, want TypeIdBool", name, let.Value.Type())
		}
	}
}

func TestRejectBinaryOpArithOnString(t *testing.T) {
	// -, *, /, % are not valid on String.
	ops := []string{"-", "*", "/", "%"}
	src := "let x = \"a\" + \"b\"\n" // baseline: + on String is valid
	_ = resolveWithDiags(t, src)     // verify no crash
	for _, op := range ops {
		s := "let x = \"a\" " + op + " \"b\"\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

func TestRejectBinaryOpLogicalOnNonBool(t *testing.T) {
	ops := []string{"&&", "||"}
	for _, op := range ops {
		s := "let x = 1 " + op + " 2\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

func TestRejectBinaryOpEqualityMismatch(t *testing.T) {
	// == and != require matching types.
	ops := []string{"==", "!="}
	for _, op := range ops {
		s := "let x = 1 " + op + " \"hello\"\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

func TestRejectBinaryOpComparisonOnBool(t *testing.T) {
	// <, >, <=, >= are not valid on Bool.
	ops := []string{"<", ">", "<=", ">="}
	for _, op := range ops {
		s := "let x = true " + op + " false\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

func TestRejectBinaryOpComparisonMismatch(t *testing.T) {
	// <, >, <=, >= require matching types.
	s := "let x = 1 < \"hello\"\n"
	diags := resolveWithDiags(t, s)
	wantTag(t, diags, ResolverErrInvalidOperator, 1)
}

func TestRejectUnaryOpNegOnNonInt(t *testing.T) {
	ops := []string{"-true", "-\"hello\""}
	for _, expr := range ops {
		s := "let x = " + expr + "\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

func TestRejectUnaryOpNotOnNonBool(t *testing.T) {
	ops := []string{"!42", "!\"hello\""}
	for _, expr := range ops {
		s := "let x = " + expr + "\n"
		diags := resolveWithDiags(t, s)
		wantTag(t, diags, ResolverErrInvalidOperator, 1)
	}
}

// ==========================================
// Task Group 9: Per-Rule Fixtures (Gaps)
// ==========================================

// --- Acceptance: Assignment Compatibility ---

func TestAcceptAssignment(t *testing.T) {
	src := "" +
		"let x = 10\n" +
		"x = 20\n"
	prog := resolveValid(t, src)

	if len(prog.Statements) != 2 {
		t.Fatalf("statements = %d, want 2", len(prog.Statements))
	}

	// x = 20 is a TypedAssignStmt.
	assign, ok := prog.Statements[1].(*TypedAssignStmt)
	if !ok {
		t.Fatalf("statement 1 = %T, want *TypedAssignStmt", prog.Statements[1])
	}
	if assign.Value.Type() != TypeIdInt {
		t.Errorf("assignment value type = %v, want TypeIdInt", assign.Value.Type())
	}
	if assign.Target.Type() != TypeIdInt {
		t.Errorf("assignment target type = %v, want TypeIdInt", assign.Target.Type())
	}
}

// --- Rejection: Fallback Type Mismatch ---

func TestRejectFallbackTypeMismatch(t *testing.T) {
	src := "let x = 1 else \"hello\"\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 1)
}

// --- Rejection: Struct Initializer (wrong field type, missing field, duplicate field) ---

func TestRejectStructLiteralWrongFieldType(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"    y Int\n" +
		"}\n" +
		"let p = Point { x = \"hello\", y = 2 }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrTypeMismatch, 5)
}

func TestRejectStructLiteralMissingField(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"    y Int\n" +
		"}\n" +
		"let p = Point { x = 1 }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidField, 5)
}

func TestRejectStructLiteralDuplicateField(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"    y Int\n" +
		"}\n" +
		"let p = Point { x = 1, x = 2, y = 3 }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrInvalidField, 5)
}

// --- Rejection: Existing diagnostic tags (7 pre-existing tags) ---

func TestRejectDuplicateType(t *testing.T) {
	src := "" +
		"def Foo {\n" +
		"    x Int\n" +
		"}\n" +
		"def Foo {\n" +
		"    y Int\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrDuplicateType, 4)
}

func TestRejectBuiltinTypeName(t *testing.T) {
	// 'print' is a reserved built-in function name, cannot be used as a type.
	src := "def print {\n    x Int\n}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrBuiltinTypeName, 1)
}

func TestRejectUnknownType(t *testing.T) {
	src := "let x UnknownType = 1\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrUnknownType, 1)
}

func TestRejectDuplicateField(t *testing.T) {
	src := "" +
		"def Foo {\n" +
		"    x Int\n" +
		"    x String\n" +
		"}\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrDuplicateField, 3)
}

func TestRejectDuplicateFunction(t *testing.T) {
	src := "" +
		"def f() { }\n" +
		"def f() { }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrDuplicateFunction, 2)
}

func TestRejectDuplicateParameter(t *testing.T) {
	src := "def f(x Int, x String) { }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrDuplicateParameter, 1)
}

func TestRejectReservedGlobalNameDef(t *testing.T) {
	// 'print' is a reserved built-in function name, cannot be used as a user function.
	src := "def print() { }\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrBuiltinGlobalName, 1)
}

func TestRejectReservedGlobalNameLet(t *testing.T) {
	// 'print' is a reserved built-in function name, cannot be used as a variable.
	src := "let print = 1\n"
	diags := resolveWithDiags(t, src)
	wantTag(t, diags, ResolverErrBuiltinGlobalName, 1)
}

// ==========================================
// Task Group 10: Integration Fixtures
// ==========================================

// TestIntegrationFullBuildScript exercises types, functions, locals, shadowing,
// calls, operators, and fallback in a single program.
func TestIntegrationFullBuildScript(t *testing.T) {
	src := "" +
		"def Point {\n" +
		"    x Int\n" +
		"    y Int\n" +
		"}\n" +
		"def translate(p Point, dx Int, dy Int) Point {\n" +
		"    return Point { x = p.x + dx, y = p.y + dy }\n" +
		"}\n" +
		"let origin = Point { x = 0, y = 0 }\n" +
		"let moved = translate(origin, 5, 10)\n" +
		"let xVal = moved.x else 0\n" +
		"let dx = 5\n" +
		"let dy = 10\n" +
		"let shifted = translate(origin, dx, dy)\n" +
		"let sx = shifted.x\n" +
		"let sy = shifted.y\n" +
		"let sum = sx + sy\n"

	prog := resolveValid(t, src)

	// Struct types: Point and its fields.
	pointType, ok := prog.Types.Names()["Point"]
	if !ok {
		t.Fatal("Point type not registered")
	}

	// Function and struct declarations (functions first, then structs).
	if len(prog.Declarations) != 2 {
		t.Fatalf("Declarations = %d, want 2 (translate + Point)", len(prog.Declarations))
	}
	fnDecl, ok := prog.Declarations[0].(*TypedFunctionDecl)
	if !ok {
		t.Fatalf("declaration 0 = %T, want *TypedFunctionDecl", prog.Declarations[0])
	}
	if fnDecl.FunctionDef.NameSpan.Text(src) != "translate" {
		t.Errorf("function name = %s, want translate", fnDecl.FunctionDef.NameSpan.Text(src))
	}
	structDecl, ok := prog.Declarations[1].(*TypedStructDecl)
	if !ok {
		t.Fatalf("declaration 1 = %T, want *TypedStructDecl", prog.Declarations[1])
	}
	if structDecl.StructTypeDef.NameSpan.Text(src) != "Point" {
		t.Errorf("struct name = %s, want Point", structDecl.StructTypeDef.NameSpan.Text(src))
	}
	if fnDecl.Symbol == SymbolIdError {
		t.Error("translate Symbol = SymbolIdError, want valid SymbolId")
	}

	// origin: Point { x = 0, y = 0 } → Point
	originLet := prog.Statements[0].(*TypedLetStmt)
	if originLet.Value.Type() != pointType {
		t.Errorf("origin type = %v, want Point", originLet.Value.Type())
	}

	// moved: translate(origin, 5, 10) → Point
	movedLet := prog.Statements[1].(*TypedLetStmt)
	if movedLet.Value.Type() != pointType {
		t.Errorf("moved type = %v, want Point", movedLet.Value.Type())
	}

	// xVal: moved.x else 0 → Int (fallback)
	xValLet := prog.Statements[2].(*TypedLetStmt)
	if xValLet.Value.Type() != TypeIdInt {
		t.Errorf("xVal type = %v, want TypeIdInt", xValLet.Value.Type())
	}

	// dx: Int literal
	dxLet := prog.Statements[3].(*TypedLetStmt)
	if dxLet.Value.Type() != TypeIdInt {
		t.Errorf("dx type = %v, want TypeIdInt", dxLet.Value.Type())
	}

	// shifted: translate(origin, dx, dy) → Point (call with variables)
	shiftedLet := prog.Statements[5].(*TypedLetStmt)
	if shiftedLet.Value.Type() != pointType {
		t.Errorf("shifted type = %v, want Point", shiftedLet.Value.Type())
	}

	// sx: shifted.x → Int (field access)
	sxLet := prog.Statements[6].(*TypedLetStmt)
	if sxLet.Value.Type() != TypeIdInt {
		t.Errorf("sx type = %v, want TypeIdInt", sxLet.Value.Type())
	}

	// sum: sx + sy → Int (operator)
	sumLet := prog.Statements[8].(*TypedLetStmt)
	if sumLet.Value.Type() != TypeIdInt {
		t.Errorf("sum type = %v, want TypeIdInt", sumLet.Value.Type())
	}
}

// TestIntegrationShadowingChain verifies 3+ nested scopes with the same
// variable name, confirming each identifier resolves to the correct scope.
func TestIntegrationShadowingChain(t *testing.T) {
	src := "" +
		"let x = 1\n" +
		"def f() {\n" +
		"    let x = \"inner\"\n" +
		"    if true {\n" +
		"        let x = true\n" + // innermost: Bool
		"        let a = x\n" +
		"    }\n" +
		"    let b = x\n" +
		"}\n" +
		"let c = x\n"

	prog := resolveValid(t, src)

	// Outer x is Int (note: def f() is a declaration, not a statement)
	cLet := prog.Statements[1].(*TypedLetStmt)
	if cLet.Value.Type() != TypeIdInt {
		t.Errorf("outer c type = %v, want TypeIdInt", cLet.Value.Type())
	}

	// Function body: x is "inner" → String
	fnDecl, ok := prog.Declarations[0].(*TypedFunctionDecl)
	if !ok {
		t.Fatalf("declaration 0 = %T, want *TypedFunctionDecl", prog.Declarations[0])
	}

	// b = x inside function body (x = "inner")
	bLet := fnDecl.Body.Stmts[2].(*TypedLetStmt)
	if bLet.Value.Type() != TypeIdString {
		t.Errorf("function-body b type = %v, want TypeIdString", bLet.Value.Type())
	}

	// Innermost scope: x = true → Bool inside if block
	ifStmt := fnDecl.Body.Stmts[1].(*TypedIfStmt)
	aLet := ifStmt.Branches[0].Body.Stmts[1].(*TypedLetStmt) // let a = x
	if aLet.Value.Type() != TypeIdBool {
		t.Errorf("innermost a type = %v, want TypeIdBool", aLet.Value.Type())
	}

	// The innermost let x = true itself
	innerX := ifStmt.Branches[0].Body.Stmts[0].(*TypedLetStmt) // let x = true
	if innerX.Value.Type() != TypeIdBool {
		t.Errorf("innermost x type = %v, want TypeIdBool", innerX.Value.Type())
	}
}

// TestIntegrationStructVecInteraction exercises structs with Vec(T) fields,
// array literals, field access, and indexing in combination.
func TestIntegrationStructVecInteraction(t *testing.T) {
	src := "" +
		"def Entry {\n" +
		"    name String\n" +
		"    tags Vec(String)\n" +
		"}\n" +
		"let e = Entry { name = \"test\", tags = [\"a\", \"b\"] }\n" +
		"let firstTag = e.tags[0]\n" +
		"let nameCopy = e.name\n"

	prog := resolveValid(t, src)

	entryType, ok := prog.Types.Names()["Entry"]
	if !ok {
		t.Fatal("Entry type not registered")
	}

	// e: Entry { name = "test", tags = ["a", "b"] }
	eLet := prog.Statements[0].(*TypedLetStmt)
	if eLet.Value.Type() != entryType {
		t.Errorf("e type = %v, want Entry", eLet.Value.Type())
	}

	// firstTag: e.tags[0] → String (index into Vec(String))
	firstTagLet := prog.Statements[1].(*TypedLetStmt)
	if firstTagLet.Value.Type() != TypeIdString {
		t.Errorf("firstTag type = %v, want TypeIdString", firstTagLet.Value.Type())
	}
	// Verify the expression structure: index on field access.
	indexExpr, ok := firstTagLet.Value.(*TypedIndexExpr)
	if !ok {
		t.Fatalf("firstTag value = %T, want *TypedIndexExpr", firstTagLet.Value)
	}
	fieldAccess, ok := indexExpr.Target.(*TypedFieldAccessExpr)
	if !ok {
		t.Fatalf("index target = %T, want *TypedFieldAccessExpr", indexExpr.Target)
	}
	if fieldAccess.Type() != prog.Types.vecOf(TypeIdString) {
		t.Errorf("tags field type = %v, want Vec(String)", fieldAccess.Type())
	}

	// nameCopy: e.name → String (field access)
	nameCopyLet := prog.Statements[2].(*TypedLetStmt)
	if nameCopyLet.Value.Type() != TypeIdString {
		t.Errorf("nameCopy type = %v, want TypeIdString", nameCopyLet.Value.Type())
	}
}

// TestIntegrationPoisonIsolation verifies that a single syntax error does not
// prevent the resolver from correctly resolving unrelated valid expressions
// and producing a TypedProgram.
func TestIntegrationPoisonIsolation(t *testing.T) {
	src := "" +
		"def S {\n" +
		"    789\n" + // syntax error: field without name (poison)
		"}\n" +
		"let x = 42\n" +
		"let y = x + 8\n" +
		"let z = y > 40\n" +
		"let msg = \"hello\"\n" +
		"let cond = true && z\n"

	program := parsePoisonedProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)
	prog, _ := Resolve(program, src, &types, &symbols)

	if prog == nil {
		t.Fatal("TypedProgram is nil for poisoned AST")
	}

	// All 5 valid let statements should resolve.
	if len(prog.Statements) != 5 {
		t.Fatalf("statements = %d, want 5", len(prog.Statements))
	}

	// x = 42 → Int
	xLet := prog.Statements[0].(*TypedLetStmt)
	if xLet.Value.Type() != TypeIdInt {
		t.Errorf("x type = %v, want TypeIdInt", xLet.Value.Type())
	}

	// y = x + 8 → Int
	yLet := prog.Statements[1].(*TypedLetStmt)
	if yLet.Value.Type() != TypeIdInt {
		t.Errorf("y type = %v, want TypeIdInt", yLet.Value.Type())
	}

	// z = y > 40 → Bool
	zLet := prog.Statements[2].(*TypedLetStmt)
	if zLet.Value.Type() != TypeIdBool {
		t.Errorf("z type = %v, want TypeIdBool", zLet.Value.Type())
	}

	// msg = "hello" → String
	msgLet := prog.Statements[3].(*TypedLetStmt)
	if msgLet.Value.Type() != TypeIdString {
		t.Errorf("msg type = %v, want TypeIdString", msgLet.Value.Type())
	}

	// cond = true && z → Bool
	condLet := prog.Statements[4].(*TypedLetStmt)
	if condLet.Value.Type() != TypeIdBool {
		t.Errorf("cond type = %v, want TypeIdBool", condLet.Value.Type())
	}
}
