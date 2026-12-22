package resolver

import (
	"maki/internal/common"
	"testing"
)

func wantSymbolResolverTags(t *testing.T, reg SymbolRegistry, want ...ResolverErrorTag) {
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

func TestSymbolRegistryRegisterAndGet(t *testing.T) {
	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 1}
	reg := SymbolRegistry{}

	id := reg.register(Symbol{
		Name:     "x",
		NameSpan: span,
		Kind: &LocalVarSymbol{
			Type: TypeIdInt,
		},
	})
	if id != 0 {
		t.Errorf("first symbol id = %v, want 0", id)
	}
	if got := len(reg.Symbols()); got != 1 {
		t.Fatalf("symbols = %d, want 1", got)
	}

	sym, ok := reg.Get(id)
	if !ok {
		t.Fatal("Get(valid id) = false, want true")
	}
	if sym.Name != "x" || sym.NameSpan != span {
		t.Errorf("symbol = %+v, want name x at %+v", sym, span)
	}
	local, ok := sym.AsLocal()
	if !ok {
		t.Fatalf("symbol kind = %T, want *LocalVarSymbol", sym.Kind)
	}
	if local.Type != TypeIdInt {
		t.Errorf("local type = %v, want Int (%v)", local.Type, TypeIdInt)
	}
	if _, ok := sym.AsFunction(); ok {
		t.Error("local symbol reported AsFunction = true, want false")
	}

	if _, ok := reg.Get(SymbolIdError); ok {
		t.Error("Get(SymbolIdError) = true, want false")
	}
	if _, ok := reg.Get(SymbolId(-1)); ok {
		t.Error("Get(-1) = true, want false")
	}
	if _, ok := reg.Get(SymbolId(1)); ok {
		t.Error("Get(out of range) = true, want false")
	}

	if got, ok := reg.LookupGlobal("x"); ok || got != SymbolIdError {
		t.Errorf("LookupGlobal(x) = %v, %v; want SymbolIdError, false", got, ok)
	}
}

func TestResolveFunctionsRegistersSignatures(t *testing.T) {
	src := "" +
		"def Config {\n" +
		"    out String\n" +
		"}\n" +
		"def build(compiler String, cfg Config, files Vec(String)) Config {\n" +
		"    return cfg\n" +
		"}\n" +
		"def run() {\n" +
		"}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)

	if len(types.Diagnostics()) != 0 {
		t.Fatalf("type diagnostics = %+v, want none", types.Diagnostics())
	}
	wantSymbolResolverTags(t, symbols)

	configID := types.Names()["Config"]
	buildID, ok := symbols.LookupGlobal("build")
	if !ok {
		t.Fatal("function build not registered")
	}
	runID, ok := symbols.LookupGlobal("run")
	if !ok {
		t.Fatal("function run not registered")
	}
	if buildID == runID {
		t.Fatal("distinct functions share a symbol id")
	}

	buildSym, ok := symbols.Get(buildID)
	if !ok {
		t.Fatal("Get(build) = false")
	}
	if buildSym.Name != "build" || buildSym.NameSpan.Text(src) != "build" {
		t.Errorf("build symbol = %+v, want name span 'build'", buildSym)
	}
	buildFn, ok := buildSym.AsFunction()
	if !ok {
		t.Fatalf("build kind = %T, want *FunctionSymbol", buildSym.Kind)
	}
	if len(buildFn.Params) != 3 {
		t.Fatalf("build params = %d, want 3", len(buildFn.Params))
	}
	if buildFn.ReturnType == nil {
		t.Fatal("build return type = nil, want Config")
	}
	if *buildFn.ReturnType != configID {
		t.Errorf("build return type = %v, want Config (%v)", *buildFn.ReturnType, configID)
	}

	wantParams := []struct {
		name string
		typ  TypeId
	}{
		{"compiler", TypeIdString},
		{"cfg", configID},
		{"files", TypeId(0)}, // checked via the VecType below
	}
	for i, want := range wantParams {
		paramSym, ok := symbols.Get(buildFn.Params[i])
		if !ok {
			t.Fatalf("Get(param %d) = false", i)
		}
		if paramSym.Name != want.name || paramSym.NameSpan.Text(src) != want.name {
			t.Errorf("param %d = %q at %q, want %q", i, paramSym.Name, paramSym.NameSpan.Text(src), want.name)
		}
		local, ok := paramSym.AsLocal()
		if !ok {
			t.Fatalf("param %d kind = %T, want *LocalVarSymbol", i, paramSym.Kind)
		}
		if i < 2 && local.Type != want.typ {
			t.Errorf("param %d type = %v, want %v", i, local.Type, want.typ)
		}
		if i == 2 {
			vec, ok := types.Entries()[local.Type].Value.(*VecType)
			if !ok {
				t.Fatalf("files type = %T, want *VecType", types.Entries()[local.Type].Value)
			}
			if vec.Type != TypeIdString {
				t.Errorf("files Vec elem = %v, want String (%v)", vec.Type, TypeIdString)
			}
		}
	}

	runSym, ok := symbols.Get(runID)
	if !ok {
		t.Fatal("Get(run) = false")
	}
	runFn, ok := runSym.AsFunction()
	if !ok {
		t.Fatalf("run kind = %T, want *FunctionSymbol", runSym.Kind)
	}
	if len(runFn.Params) != 0 {
		t.Errorf("run params = %d, want 0", len(runFn.Params))
	}
	if runFn.ReturnType != nil {
		t.Errorf("run return type = %v, want nil", *runFn.ReturnType)
	}
}

func TestResolveFunctionsSeparateTypeAndFunctionNamespaces(t *testing.T) {
	src := "" +
		"def Foo {\n" +
		"    x Int\n" +
		"}\n" +
		"def Foo() {\n" +
		"}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)

	if len(types.Diagnostics()) != 0 {
		t.Fatalf("type diagnostics = %+v, want none", types.Diagnostics())
	}
	wantSymbolResolverTags(t, symbols)

	if _, ok := types.Names()["Foo"]; !ok {
		t.Fatal("type Foo not registered")
	}
	if id, ok := symbols.LookupGlobal("Foo"); !ok {
		t.Fatal("function Foo not registered")
	} else if sym, ok := symbols.Get(id); !ok {
		t.Fatal("Get(function Foo) = false")
	} else if _, ok := sym.AsFunction(); !ok {
		t.Fatalf("Foo kind = %T, want *FunctionSymbol", sym.Kind)
	}
}

func TestResolveFunctionsDuplicateFunction(t *testing.T) {
	src := "" +
		"def f(x Int) Int {\n" +
		"    return x\n" +
		"}\n" +
		"def f(y String) String {\n" +
		"    return y\n" +
		"}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)

	wantSymbolResolverTags(t, symbols, ResolverErrDuplicateFunction)

	diag := symbols.Diagnostics()[0]
	if got := diag.Span.Text(src); got != "f" {
		t.Errorf("diagnostic span text = %q, want f", got)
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

	if got := len(symbols.Symbols()); got != 2 {
		t.Errorf("symbols = %d, want 2 (first param and first function)", got)
	}
	fID, ok := symbols.LookupGlobal("f")
	if !ok {
		t.Fatal("function f not registered")
	}
	fSym, ok := symbols.Get(fID)
	if !ok {
		t.Fatal("Get(f) = false")
	}
	fFn, ok := fSym.AsFunction()
	if !ok {
		t.Fatalf("f kind = %T, want *FunctionSymbol", fSym.Kind)
	}
	if len(fFn.Params) != 1 {
		t.Fatalf("f params = %d, want 1 from first declaration", len(fFn.Params))
	}
	param, ok := symbols.Get(fFn.Params[0])
	if !ok {
		t.Fatal("Get(first param) = false")
	}
	if param.Name != "x" {
		t.Errorf("first param = %q, want x", param.Name)
	}
}

func TestResolveFunctionsDuplicateParameter(t *testing.T) {
	src := "def f(x Int, x Missing, y Bool) Bool {\n    return y\n}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)

	wantSymbolResolverTags(t, symbols, ResolverErrDuplicateParameter)

	diag := symbols.Diagnostics()[0]
	if got := diag.Span.Text(src); got != "x" {
		t.Errorf("diagnostic span text = %q, want x", got)
	}
	if diag.Span.Line != 1 || diag.Span.Col != 14 {
		t.Errorf("diagnostic span = %d:%d, want 1:14", diag.Span.Line, diag.Span.Col)
	}
	if len(diag.Related) != 1 {
		t.Fatalf("related = %+v, want first parameter", diag.Related)
	}
	if diag.Related[0].Span.Line != 1 || diag.Related[0].Span.Col != 7 {
		t.Errorf("related span = %d:%d, want 1:7", diag.Related[0].Span.Line, diag.Related[0].Span.Col)
	}
	kind, ok := diag.Kind.(ResolverError)
	if !ok {
		t.Fatalf("kind = %T, want ResolverError", diag.Kind)
	}
	if kind.owner != "f" {
		t.Errorf("owner = %q, want f", kind.owner)
	}

	// The duplicate parameter's type is still resolved independently.
	if len(types.Diagnostics()) != 1 {
		t.Fatalf("type diagnostics = %d, want 1: %+v", len(types.Diagnostics()), types.Diagnostics())
	}
	unknown := types.Diagnostics()[0]
	if got := unknown.Span.Text(src); got != "Missing" {
		t.Errorf("unknown type span text = %q, want Missing", got)
	}
	if kind, ok := unknown.Kind.(ResolverError); !ok || kind.Tag() != ResolverErrUnknownType {
		t.Errorf("unknown type kind = %#v, want ResolverErrUnknownType", unknown.Kind)
	}

	fID, ok := symbols.LookupGlobal("f")
	if !ok {
		t.Fatal("function f not registered")
	}
	fSym, ok := symbols.Get(fID)
	if !ok {
		t.Fatal("Get(f) = false")
	}
	fFn, ok := fSym.AsFunction()
	if !ok {
		t.Fatalf("f kind = %T, want *FunctionSymbol", fSym.Kind)
	}
	if len(fFn.Params) != 2 {
		t.Fatalf("f params = %d, want 2 (duplicate skipped)", len(fFn.Params))
	}
	first, _ := symbols.Get(fFn.Params[0])
	second, _ := symbols.Get(fFn.Params[1])
	if first.Name != "x" || second.Name != "y" {
		t.Errorf("params = %q, %q; want x, y", first.Name, second.Name)
	}
}

func TestResolveFunctionsReservedGlobalNames(t *testing.T) {
	tests := []struct {
		name        string
		wantDetails string
	}{
		{"print", "Name 'print' is reserved for a built-in function"},
		{"cmd", "Name 'cmd' is reserved for a built-in function"},
		{"env", "Name 'env' is reserved for a built-in function"},
		{"set_env", "Name 'set_env' is reserved for a built-in function"},
		{"args", "Name 'args' is reserved for a built-in function"},
		{"exit", "Name 'exit' is reserved for a built-in function"},
		{"fs", "Name 'fs' is reserved for the built-in fs module"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "def " + tt.name + "(x Int) {\n}\n"
			program := parseValidProgram(t, src)
			types := ResolveTypes(program, src)
			symbols := ResolveFunctions(program, src, &types)

			wantSymbolResolverTags(t, symbols, ResolverErrBuiltinGlobalName)

			diag := symbols.Diagnostics()[0]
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

			if len(symbols.Symbols()) != 0 {
				t.Errorf("symbols = %d, want none", len(symbols.Symbols()))
			}
			if _, ok := symbols.LookupGlobal(tt.name); ok {
				t.Errorf("reserved global %q was registered", tt.name)
			}
		})
	}
}

func TestResolveFunctionsUnknownTypes(t *testing.T) {
	src := "def f(x Missing) Nope {\n}\n"
	program := parseValidProgram(t, src)
	types := ResolveTypes(program, src)
	symbols := ResolveFunctions(program, src, &types)

	wantSymbolResolverTags(t, symbols)

	if len(types.Diagnostics()) != 2 {
		t.Fatalf("type diagnostics = %d, want 2: %+v", len(types.Diagnostics()), types.Diagnostics())
	}
	for i, want := range []string{"Missing", "Nope"} {
		diag := types.Diagnostics()[i]
		if got := diag.Span.Text(src); got != want {
			t.Errorf("diagnostic %d span text = %q, want %q", i, got, want)
		}
		kind, ok := diag.Kind.(ResolverError)
		if !ok || kind.Tag() != ResolverErrUnknownType {
			t.Errorf("diagnostic %d kind = %#v, want ResolverErrUnknownType", i, diag.Kind)
		}
	}

	fID, ok := symbols.LookupGlobal("f")
	if !ok {
		t.Fatal("function f not registered")
	}
	fSym, _ := symbols.Get(fID)
	fFn, ok := fSym.AsFunction()
	if !ok {
		t.Fatalf("f kind = %T, want *FunctionSymbol", fSym.Kind)
	}
	param, _ := symbols.Get(fFn.Params[0])
	local, ok := param.AsLocal()
	if !ok {
		t.Fatalf("parameter kind = %T, want *LocalVarSymbol", param.Kind)
	}
	if local.Type != TypeIdError {
		t.Errorf("poisoned parameter type = %v, want TypeIdError", local.Type)
	}
	if fFn.ReturnType == nil {
		t.Fatal("poisoned return type = nil, want *TypeIdError")
	}
	if *fFn.ReturnType != TypeIdError {
		t.Errorf("poisoned return type = %v, want TypeIdError", *fFn.ReturnType)
	}
}

func TestResolveFunctionsPoisonedAST(t *testing.T) {
	t.Run("missing parameter type and malformed return annotation produce no resolver diagnostic", func(t *testing.T) {
		src := "def f(x) Vec {\n}\n"
		program := parsePoisonedProgram(t, src)
		types := ResolveTypes(program, src)
		symbols := ResolveFunctions(program, src, &types)

		if len(types.Diagnostics()) != 0 {
			t.Fatalf("type diagnostics = %+v, want none", types.Diagnostics())
		}
		wantSymbolResolverTags(t, symbols)

		fID, ok := symbols.LookupGlobal("f")
		if !ok {
			t.Fatal("poisoned function f not registered")
		}
		fSym, _ := symbols.Get(fID)
		fFn, ok := fSym.AsFunction()
		if !ok {
			t.Fatalf("f kind = %T, want *FunctionSymbol", fSym.Kind)
		}
		if len(fFn.Params) != 1 {
			t.Fatalf("f params = %d, want 1", len(fFn.Params))
		}
		param, _ := symbols.Get(fFn.Params[0])
		local, _ := param.AsLocal()
		if local.Type != TypeIdError {
			t.Errorf("poisoned parameter type = %v, want TypeIdError", local.Type)
		}
		if fFn.ReturnType == nil || *fFn.ReturnType != TypeIdError {
			t.Errorf("poisoned return type = %v, want *TypeIdError", fFn.ReturnType)
		}
	})

	t.Run("signature referencing poisoned type produces no cascade", func(t *testing.T) {
		src := "" +
			"def S {\n" +
			"    123\n" +
			"}\n" +
			"def f(s S) S {\n" +
			"}\n"
		program := parsePoisonedProgram(t, src)
		types := ResolveTypes(program, src)
		symbols := ResolveFunctions(program, src, &types)

		if len(types.Diagnostics()) != 0 {
			t.Fatalf("type diagnostics = %+v, want none", types.Diagnostics())
		}
		wantSymbolResolverTags(t, symbols)

		fID, ok := symbols.LookupGlobal("f")
		if !ok {
			t.Fatal("function f not registered")
		}
		fSym, _ := symbols.Get(fID)
		fFn, ok := fSym.AsFunction()
		if !ok {
			t.Fatalf("f kind = %T, want *FunctionSymbol", fSym.Kind)
		}
		param, _ := symbols.Get(fFn.Params[0])
		local, _ := param.AsLocal()
		if local.Type != TypeIdError {
			t.Errorf("propagated parameter type = %v, want TypeIdError", local.Type)
		}
		if fFn.ReturnType == nil || *fFn.ReturnType != TypeIdError {
			t.Errorf("propagated return type = %v, want *TypeIdError", fFn.ReturnType)
		}
	})
}
