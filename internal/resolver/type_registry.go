package resolver

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"math"
)

type TypeRegistry struct {
	names map[string]TypeId
	entries []TypeEntry
	diagnostics []common.Diag
}

// ==========================================
// Type Registry Methods
// ==========================================

func ResolveTypes(program *ast.Program, src string) TypeRegistry {
	reg := TypeRegistry{}

	// declare and register primitves
	reg.declare(PrimitiveIntName)
	entry := TypeEntry{
		Name: PrimitiveIntName,
		NameSpan: common.Span{},
		Declaration: common.Span{},
		Value: &PrimitiveType{Kind: PrimitiveInt},
	}
	reg.define(entry)

	reg.declare(PrimitiveBoolName)
	entry = TypeEntry{
		Name: PrimitiveBoolName,
		NameSpan: common.Span{},
		Declaration: common.Span{},
		Value: &PrimitiveType{Kind: PrimitiveBool},
	}
	reg.define(entry)

	reg.declare(PrimitiveStringName)
	entry = TypeEntry{
		Name: PrimitiveStringName,
		NameSpan: common.Span{},
		Declaration: common.Span{},
		Value: &PrimitiveType{Kind: PrimitiveString},
	}
	reg.define(entry)

	// pass 1: declare types
	for _, typeDef := range program.Types {
		name := typeDef.GetName().Text(src)
		id := reg.declare(name)

		var typeValue TypeValue = nil
		if id == TypeIdError {
			typeValue = &ErrorType{}
		}

		entry := TypeEntry{
			Name: name,
			NameSpan: typeDef.GetName(),
			Declaration: typeDef.GetDeclaration(),
			Value: typeValue,
		}
		reg.define(entry)
	}

	// pass 2: define declared types
	for _, typeDef := range program.Types {
		switch t := typeDef.(type) {
			case *ast.StructTypeDef:
				var fields []StructField
				for _, field := range t.Fields {
					fieldName := field.NameSpan.Text(src)
					fieldType, ok := reg.names[fieldName]
					if !ok {
						// TODO: report an error
						panic("")
					}

					field := StructField{Name: fieldName, Type: fieldType}
					fields = append(fields, field)
				}

				var value TypeValue
				if len(fields) < len(t.Fields) {
					// at least one field was an error
					value = &ErrorType{}
				} else {
					value = &StructType{Fields: fields}
				}

				id := reg.names[t.GetName().Text(src)]
				entry := reg.entries[id]
				entry.Value = value
			case *ast.ErrorTypeDef:
				id := reg.names[t.GetName().Text(src)]
				reg.entries[id].Value = &ErrorType{}
		}
	}

	return reg
}

func (r *TypeRegistry) declare(name string) TypeId {
	panic("")
}

func (r *TypeRegistry) define(entry TypeEntry) TypeId {
	panic("")
}

func (r *TypeRegistry) Names() map[string]TypeId {
	return r.names
}

func (r *TypeRegistry) Entries() []TypeEntry {
	return r.entries
}

func (r *TypeRegistry) Diagnostics() []common.Diag {
	return r.diagnostics
}

// ==========================================
// TypeId & TypeEntry
// ==========================================

type TypeEntry struct {
	Name string

	// precise name span for diagnostics.
	NameSpan common.Span

	// full declaration for diagnostics.
	Declaration common.Span

	Value TypeValue
}

type TypeId int

const TypeIdError TypeId = math.MaxInt

const (
	TypeIdInt TypeId = iota
	TypeIdBool
	TypeIdString
)

// ==========================================
// TypeValue
// ==========================================

type TypeValue interface {
	isTypeValue()
}

// ==========================================
// Primitive Types
// ==========================================

type PrimitiveKind uint8

const (
	PrimitiveInt PrimitiveKind = iota
	PrimitiveBool
	PrimitiveString
)

type PrimitiveType struct {
	Kind PrimitiveKind
}

func (*PrimitiveType) isTypeValue() {}

const (
	PrimitiveIntName = "Int"
	PrimitiveBoolName = "Bool"
	PrimitiveStringName = "String"
)

// ==========================================
// Struct Types
// ==========================================

type StructType struct {
	Fields []StructField
}

type StructField struct {
	Name string
	Type TypeId
}

func (s *StructType) isTypeValue() {}

// ==========================================
// Vec(T) Types
// ==========================================

type VecType struct {
	Type TypeId
}

func (v *VecType) isTypeValue() {}

// ==========================================
// Error Types
// ==========================================

type ErrorType struct {}
func (e *ErrorType) isTypeValue() {}
