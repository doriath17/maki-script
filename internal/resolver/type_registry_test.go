package resolver

import (
	"maki/internal/common"
	"maki/internal/parser"
	"maki/internal/parser/ast"
	"testing"
)

func parseValidProgram(t *testing.T, src string) *ast.Program {
	t.Helper()
	program, diags := parser.Parse(src)
	if len(diags) != 0 {
		t.Fatalf("unexpected parser diagnostics: %+v", diags)
	}
	return &program
}

func parsePoisonedProgram(t *testing.T, src string) *ast.Program {
	t.Helper()
	program, diags := parser.Parse(src)
	if len(diags) == 0 {
		t.Fatal("expected parser diagnostics for poisoned source")
	}
	return &program
}

func wantResolverTags(t *testing.T, reg TypeRegistry, want ...ResolverErrorTag) {
	t.Helper()
	diags := reg.Diagnostics()
	if len(diags) != len(want) {
		t.Fatalf("diagnostics = %d, want %d: %+v", len(diags), len(want), diags)
	}
	for i, diag := range diags {
		kind, ok := diag.Kind.(ResolverError)
		if !ok {
			t.Fatalf("diagnostic %d kind = %T, want ResolverError", i, diag.Kind)
		}
		if got := kind.Tag(); got != want[i] {
			t.Errorf("diagnostic %d tag = %v, want %v", i, got, want[i])
		}
	}
}

func TestResolveTypesPrimitives(t *testing.T) {
	reg := ResolveTypes(&ast.Program{}, "")

	if len(reg.Diagnostics()) != 0 {
		t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
	}
	if len(reg.Entries()) != 3 {
		t.Fatalf("entries = %d, want 3", len(reg.Entries()))
	}

	tests := []struct {
		name string
		id   TypeId
		kind PrimitiveKind
	}{
		{PrimitiveIntName, TypeIdInt, PrimitiveInt},
		{PrimitiveBoolName, TypeIdBool, PrimitiveBool},
		{PrimitiveStringName, TypeIdString, PrimitiveString},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ok := reg.Names()[tt.name]
			if !ok {
				t.Fatalf("name %q not registered", tt.name)
			}
			if id != tt.id {
				t.Errorf("id = %v, want %v", id, tt.id)
			}
			entry := reg.Entries()[id]
			if entry.Name != tt.name {
				t.Errorf("entry name = %q, want %q", entry.Name, tt.name)
			}
			prim, ok := entry.Value.(*PrimitiveType)
			if !ok {
				t.Fatalf("entry value = %T, want *PrimitiveType", entry.Value)
			}
			if prim.Kind != tt.kind {
				t.Errorf("primitive kind = %v, want %v", prim.Kind, tt.kind)
			}
		})
	}
}

func TestResolveTypesStructFields(t *testing.T) {
	src := "" +
		"def A {\n" +
		"    b B\n" +
		"}\n" +
		"def B {\n" +
		"    x Int\n" +
		"    flags Vec(String)\n" +
		"    nested Vec(Vec(String))\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	if len(reg.Diagnostics()) != 0 {
		t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
	}

	aID, ok := reg.Names()["A"]
	if !ok {
		t.Fatal("type A not registered")
	}
	bID, ok := reg.Names()["B"]
	if !ok {
		t.Fatal("type B not registered")
	}
	if aID == bID {
		t.Fatal("distinct struct types share an id")
	}

	a, ok := reg.Entries()[aID].Value.(*StructType)
	if !ok {
		t.Fatalf("A value = %T, want *StructType", reg.Entries()[aID].Value)
	}
	if len(a.Fields) != 1 || a.Fields[0].Name != "b" || a.Fields[0].Type != bID {
		t.Fatalf("A fields = %+v, want field b -> B (%v)", a.Fields, bID)
	}

	b, ok := reg.Entries()[bID].Value.(*StructType)
	if !ok {
		t.Fatalf("B value = %T, want *StructType", reg.Entries()[bID].Value)
	}
	if len(b.Fields) != 3 {
		t.Fatalf("B fields = %+v, want 3", b.Fields)
	}
	if b.Fields[0].Type != TypeIdInt {
		t.Errorf("field x type = %v, want Int (%v)", b.Fields[0].Type, TypeIdInt)
	}

	vecStringID := b.Fields[1].Type
	vecString, ok := reg.Entries()[vecStringID].Value.(*VecType)
	if !ok {
		t.Fatalf("flags type = %T, want *VecType", reg.Entries()[vecStringID].Value)
	}
	if vecString.Type != TypeIdString {
		t.Errorf("Vec(String) elem = %v, want String (%v)", vecString.Type, TypeIdString)
	}
	if got := reg.Entries()[vecStringID].Name; got != "Vec(String)" {
		t.Errorf("Vec(String) entry name = %q, want Vec(String)", got)
	}

	nestedID := b.Fields[2].Type
	nested, ok := reg.Entries()[nestedID].Value.(*VecType)
	if !ok {
		t.Fatalf("nested type = %T, want *VecType", reg.Entries()[nestedID].Value)
	}
	if nested.Type != vecStringID {
		t.Errorf("Vec(Vec(String)) elem = %v, want Vec(String) (%v)", nested.Type, vecStringID)
	}
}

func TestResolveTypesNominalIdentity(t *testing.T) {
	src := "" +
		"def A {\n" +
		"    x Int\n" +
		"}\n" +
		"def B {\n" +
		"    x Int\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	aID := reg.Names()["A"]
	bID := reg.Names()["B"]
	if aID == bID {
		t.Fatal("structurally identical structs share an id")
	}
}

func TestResolveTypesVecInterning(t *testing.T) {
	src := "" +
		"def A {\n" +
		"    xs Vec(String)\n" +
		"    ns Vec(Int)\n" +
		"}\n" +
		"def B {\n" +
		"    ys Vec(String)\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	if len(reg.Diagnostics()) != 0 {
		t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
	}

	a := reg.Entries()[reg.Names()["A"]].Value.(*StructType)
	b := reg.Entries()[reg.Names()["B"]].Value.(*StructType)

	if a.Fields[0].Type != b.Fields[0].Type {
		t.Fatalf("Vec(String) ids differ: %v vs %v", a.Fields[0].Type, b.Fields[0].Type)
	}
	if a.Fields[0].Type == a.Fields[1].Type {
		t.Fatalf("Vec(String) and Vec(Int) share id %v", a.Fields[0].Type)
	}
	if got := len(reg.Entries()); got != 7 {
		t.Errorf("entries = %d, want 7 (3 primitives, 2 structs, 2 vec types)", got)
	}
}

func TestResolveTypesDuplicateType(t *testing.T) {
	src := "" +
		"def Foo {\n" +
		"    x Int\n" +
		"}\n" +
		"def Foo {\n" +
		"    y Bool\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	wantResolverTags(t, reg, ResolverErrDuplicateType)

	diag := reg.Diagnostics()[0]
	if got := diag.Span.Text(src); got != "Foo" {
		t.Errorf("diagnostic span text = %q, want Foo", got)
	}
	if diag.Span.Line != 4 || diag.Span.Col != 5 {
		t.Errorf("diagnostic span = %d:%d, want 4:5", diag.Span.Line, diag.Span.Col)
	}
	if len(diag.Related) != 1 {
		t.Fatalf("related = %+v, want first declaration", diag.Related)
	}
	if diag.Related[0].Span.Line != 1 || diag.Related[0].Span.Col != 5 {
		t.Errorf("related span = %d:%d, want 1:5", diag.Related[0].Span.Line, diag.Related[0].Span.Col)
	}

	fooID := reg.Names()["Foo"]
	foo, ok := reg.Entries()[fooID].Value.(*StructType)
	if !ok {
		t.Fatalf("Foo value = %T, want *StructType", reg.Entries()[fooID].Value)
	}
	if len(foo.Fields) != 1 || foo.Fields[0].Name != "x" {
		t.Fatalf("Foo fields = %+v, want original field x", foo.Fields)
	}
	if got := len(reg.Entries()); got != 4 {
		t.Errorf("entries = %d, want 4 (duplicate not allocated)", got)
	}
}

func TestResolveTypesReservedBuiltinNames(t *testing.T) {
	src := "" +
		"def Int {\n" +
		"    x Int\n" +
		"}\n" +
		"def Vec {\n" +
		"    y Bool\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	wantResolverTags(t, reg, ResolverErrBuiltinTypeName, ResolverErrBuiltinTypeName)

	for i, wantText := range []string{"Int", "Vec"} {
		diag := reg.Diagnostics()[i]
		if got := diag.Span.Text(src); got != wantText {
			t.Errorf("diagnostic %d span text = %q, want %q", i, got, wantText)
		}
		if len(diag.Related) != 0 {
			t.Errorf("diagnostic %d related = %+v, want none", i, diag.Related)
		}
	}

	if got := len(reg.Entries()); got != 3 {
		t.Fatalf("entries = %d, want only the 3 primitives", got)
	}
	prim, ok := reg.Entries()[TypeIdInt].Value.(*PrimitiveType)
	if !ok || prim.Kind != PrimitiveInt {
		t.Fatalf("Int entry = %+v, want primitive Int", reg.Entries()[TypeIdInt].Value)
	}
}

func TestResolveTypesUnknownType(t *testing.T) {
	src := "" +
		"def S {\n" +
		"    a Missing\n" +
		"    b AlsoMissing\n" +
		"    c Vec(Nope)\n" +
		"    d Int\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	wantResolverTags(t, reg,
		ResolverErrUnknownType,
		ResolverErrUnknownType,
		ResolverErrUnknownType,
	)

	wantNames := []string{"Missing", "AlsoMissing", "Nope"}
	for i, want := range wantNames {
		if got := reg.Diagnostics()[i].Span.Text(src); got != want {
			t.Errorf("diagnostic %d span text = %q, want %q", i, got, want)
		}
	}

	sID := reg.Names()["S"]
	if _, ok := reg.Entries()[sID].Value.(*ErrorType); !ok {
		t.Fatalf("S value = %T, want *ErrorType", reg.Entries()[sID].Value)
	}
}

func TestResolveTypesDuplicateField(t *testing.T) {
	src := "" +
		"def S {\n" +
		"    x Int\n" +
		"    x Bool\n" +
		"    y String\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	wantResolverTags(t, reg, ResolverErrDuplicateField)

	diag := reg.Diagnostics()[0]
	if got := diag.Span.Text(src); got != "x" {
		t.Errorf("span text = %q, want x", got)
	}
	if diag.Span.Line != 3 {
		t.Errorf("span line = %d, want 3", diag.Span.Line)
	}
	if len(diag.Related) != 1 {
		t.Fatalf("related = %+v, want first field", diag.Related)
	}
	if diag.Related[0].Span.Line != 2 {
		t.Errorf("related line = %d, want 2", diag.Related[0].Span.Line)
	}

	kind, ok := diag.Kind.(ResolverError)
	if !ok {
		t.Fatalf("kind = %T, want ResolverError", diag.Kind)
	}
	if kind.owner != "S" {
		t.Errorf("owner = %q, want S", kind.owner)
	}

	sID := reg.Names()["S"]
	if _, ok := reg.Entries()[sID].Value.(*ErrorType); !ok {
		t.Fatalf("S value = %T, want *ErrorType", reg.Entries()[sID].Value)
	}
}

func TestResolveTypesDuplicateFieldAndUnknownTypeBothReported(t *testing.T) {
	src := "" +
		"def S {\n" +
		"    x Int\n" +
		"    x Missing\n" +
		"}\n"
	reg := ResolveTypes(parseValidProgram(t, src), src)

	wantResolverTags(t, reg, ResolverErrDuplicateField, ResolverErrUnknownType)
}

func TestResolveTypesPoisonedAST(t *testing.T) {
	t.Run("poisoned field type produces no resolver diagnostic", func(t *testing.T) {
		src := "" +
			"def S {\n" +
			"    x\n" +
			"    y Int\n" +
			"}\n"
		reg := ResolveTypes(parsePoisonedProgram(t, src), src)

		if len(reg.Diagnostics()) != 0 {
			t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
		}
		sID := reg.Names()["S"]
		if _, ok := reg.Entries()[sID].Value.(*ErrorType); !ok {
			t.Fatalf("S value = %T, want *ErrorType", reg.Entries()[sID].Value)
		}
	})

	t.Run("poisoned type declaration reserves name without cascading", func(t *testing.T) {
		src := "" +
			"def S {\n" +
			"    123\n" +
			"    y Int\n" +
			"}\n" +
			"def T {\n" +
			"    s S\n" +
			"}\n"
		reg := ResolveTypes(parsePoisonedProgram(t, src), src)

		if len(reg.Diagnostics()) != 0 {
			t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
		}

		sID, ok := reg.Names()["S"]
		if !ok {
			t.Fatal("poisoned type S was not reserved")
		}
		if _, ok := reg.Entries()[sID].Value.(*ErrorType); !ok {
			t.Fatalf("S value = %T, want *ErrorType", reg.Entries()[sID].Value)
		}

		tID := reg.Names()["T"]
		if _, ok := reg.Entries()[tID].Value.(*ErrorType); !ok {
			t.Fatalf("T value = %T, want *ErrorType propagated from S", reg.Entries()[tID].Value)
		}
	})
}

func TestResolveTypesReservedGlobalNames(t *testing.T) {
	tests := []struct {
		name        string
		wantDetails string
	}{
		{"print", "Type name 'print' is reserved for a built-in function"},
		{"cmd", "Type name 'cmd' is reserved for a built-in function"},
		{"env", "Type name 'env' is reserved for a built-in function"},
		{"set_env", "Type name 'set_env' is reserved for a built-in function"},
		{"args", "Type name 'args' is reserved for a built-in function"},
		{"exit", "Type name 'exit' is reserved for a built-in function"},
		{"fs", "Type name 'fs' is reserved for the built-in fs module"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "def " + tt.name + " {\n    x Int\n}\n"
			reg := ResolveTypes(parseValidProgram(t, src), src)

			wantResolverTags(t, reg, ResolverErrBuiltinTypeName)

			diag := reg.Diagnostics()[0]
			if got := diag.Span.Text(src); got != tt.name {
				t.Errorf("diagnostic span text = %q, want %q", got, tt.name)
			}
			if diag.Span.Line != 1 || diag.Span.Col != 5 {
				t.Errorf("diagnostic span = %d:%d, want 1:5", diag.Span.Line, diag.Span.Col)
			}
			if len(diag.Related) != 0 {
				t.Errorf("related = %+v, want none", diag.Related)
			}

			kind, ok := diag.Kind.(ResolverError)
			if !ok {
				t.Fatalf("kind = %T, want ResolverError", diag.Kind)
			}
			if got := kind.Details(src, diag.Span); got != tt.wantDetails {
				t.Errorf("details = %q, want %q", got, tt.wantDetails)
			}

			if _, ok := reg.Names()[tt.name]; ok {
				t.Errorf("reserved name %q was registered", tt.name)
			}
			if got := len(reg.Entries()); got != 3 {
				t.Errorf("entries = %d, want only the 3 primitives", got)
			}
		})
	}
}

func TestResolveTypesPoisonedReservedGlobalName(t *testing.T) {
	src := "" +
		"def print {\n" +
		"    123\n" +
		"}\n" +
		"def T {\n" +
		"    p print\n" +
		"}\n"
	reg := ResolveTypes(parsePoisonedProgram(t, src), src)

	if len(reg.Diagnostics()) != 0 {
		t.Fatalf("diagnostics = %+v, want none", reg.Diagnostics())
	}

	printID, ok := reg.Names()["print"]
	if !ok {
		t.Fatal("poisoned reserved name was not reserved")
	}
	if _, ok := reg.Entries()[printID].Value.(*ErrorType); !ok {
		t.Fatalf("print value = %T, want *ErrorType", reg.Entries()[printID].Value)
	}

	tID := reg.Names()["T"]
	if _, ok := reg.Entries()[tID].Value.(*ErrorType); !ok {
		t.Fatalf("T value = %T, want *ErrorType propagated from poisoned print", reg.Entries()[tID].Value)
	}
}

func TestDeclareDefineContracts(t *testing.T) {
	reg := TypeRegistry{}

	if reg.define(TypeIdError, &PrimitiveType{Kind: PrimitiveInt}) {
		t.Error("define(TypeIdError) = true, want false")
	}
	if reg.define(TypeId(0), &PrimitiveType{Kind: PrimitiveInt}) {
		t.Error("define on empty registry = true, want false")
	}

	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 3}
	id := reg.declare("Foo", span, span)
	if id == TypeIdError {
		t.Fatal("declare(Foo) = TypeIdError, want valid id")
	}
	if got := reg.Names()["Foo"]; got != id {
		t.Errorf("names[Foo] = %v, want %v", got, id)
	}
	if reg.Entries()[id].Value != nil {
		t.Errorf("value before define = %+v, want nil", reg.Entries()[id].Value)
	}
	if !reg.define(id, &StructType{}) {
		t.Fatal("define(Foo) = false, want true")
	}
	if _, ok := reg.Entries()[id].Value.(*StructType); !ok {
		t.Errorf("value after define = %T, want *StructType", reg.Entries()[id].Value)
	}
	if reg.define(id, &ErrorType{}) {
		t.Error("second define = true, want false")
	}
	if _, ok := reg.Entries()[id].Value.(*StructType); !ok {
		t.Errorf("value after rejected redefine = %T, want original *StructType", reg.Entries()[id].Value)
	}

	if got := reg.declare("Foo", span, span); got != TypeIdError {
		t.Errorf("duplicate declare = %v, want TypeIdError", got)
	}
	if got := len(reg.Diagnostics()); got != 1 {
		t.Errorf("diagnostics = %d, want 1", got)
	}
}
