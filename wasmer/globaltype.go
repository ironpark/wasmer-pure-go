package wasmer

import "runtime"

type GlobalMutability wasm_mutability_t

const (
	// Represents a global that is immutable.
	IMMUTABLE = GlobalMutability(c_WASM_CONST)

	// Represents a global that is mutable.
	MUTABLE = GlobalMutability(c_WASM_VAR)
)

// String returns the GlobalMutability as a string.
//
//	IMMUTABLE.String() // "const"
//	MUTABLE.String()   // "var"
func (self GlobalMutability) String() string {
	switch self {
	case IMMUTABLE:
		return "const"
	case MUTABLE:
		return "var"
	}
	panic("Unknown mutability") // unreachable
}

// GlobalType classifies global variables, which hold a value and can either be mutable or immutable.
//
// # See also
//
// Specification: https://webassembly.github.io/spec/core/syntax/types.html#global-types
type GlobalType struct {
	_inner   *wasm_globaltype_t
	_ownedBy interface{}
}

func newGlobalType(pointer *wasm_globaltype_t, ownedBy interface{}) *GlobalType {
	globalType := &GlobalType{_inner: pointer, _ownedBy: ownedBy}

	if ownedBy == nil {
		runtime.SetFinalizer(globalType, func(globalType *GlobalType) {
			wasm_globaltype_delete(globalType.inner())
		})
	}

	return globalType
}

// NewGlobalType instantiates a new GlobalType from a ValueType and a GlobalMutability
//
//	valueType := NewValueType(I32)
//	globalType := NewGlobalType(valueType, IMMUTABLE)
func NewGlobalType(valueType *ValueType, mutability GlobalMutability) *GlobalType {
	mustLoad()

	// wasm_globaltype_new takes the value type: give it a copy.
	pointer := wasm_globaltype_new(wasm_valtype_new(wasm_valtype_kind(valueType.inner())), wasm_mutability_t(mutability))
	runtime.KeepAlive(valueType)

	return newGlobalType(pointer, nil)
}

func (self *GlobalType) inner() *wasm_globaltype_t {
	return self._inner
}

func (self *GlobalType) ownedBy() interface{} {
	if self._ownedBy == nil {
		return self
	}

	return self._ownedBy
}

// ValueType returns the GlobalType's ValueType
//
//	valueType := NewValueType(I32)
//	globalType := NewGlobalType(valueType, IMMUTABLE)
//	globalType.ValueType().Kind().String() // "i32"
func (self *GlobalType) ValueType() *ValueType {
	pointer := wasm_globaltype_content(self.inner())

	runtime.KeepAlive(self)

	return newValueType(pointer, self.ownedBy())
}

// Mutability returns the GlobalType's GlobalMutability
//
//	valueType := NewValueType(I32)
//	globalType := NewGlobalType(valueType, IMMUTABLE)
//	globalType.Mutability().String() // "const"
func (self *GlobalType) Mutability() GlobalMutability {
	mutability := GlobalMutability(wasm_globaltype_mutability(self.inner()))

	runtime.KeepAlive(self)

	return mutability
}

// IntoExternType converts the GlobalType into an ExternType.
//
//	valueType := NewValueType(I32)
//	globalType := NewGlobalType(valueType, IMMUTABLE)
//	externType = globalType.IntoExternType()
func (self *GlobalType) IntoExternType() *ExternType {
	pointer := wasm_globaltype_as_externtype_const(self.inner())

	return newExternType(pointer, self.ownedBy())
}
