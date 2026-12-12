package wasmer

import "runtime"

// TableType classifies tables over elements of element types within a size range.
//
// # See also
//
// Specification: https://webassembly.github.io/spec/core/syntax/types.html#table-types
type TableType struct {
	_inner   *wasm_tabletype_t
	_ownedBy interface{}
}

func newTableType(pointer *wasm_tabletype_t, ownedBy interface{}) *TableType {
	tableType := &TableType{_inner: pointer, _ownedBy: ownedBy}

	if ownedBy == nil {
		runtime.SetFinalizer(tableType, func(tableType *TableType) {
			wasm_tabletype_delete(tableType.inner())
		})
	}

	return tableType
}

// NewTableType instantiates a new TableType given a ValueType and some Limits.
//
//	valueType := NewValueType(I32)
//	limits := NewLimits(1, 4)
//	tableType := NewTableType(valueType, limits)
//	_ = tableType.IntoExternType()
func NewTableType(valueType *ValueType, limits *Limits) *TableType {
	mustLoad()

	// wasm_tabletype_new takes the value type: give it a copy.
	pointer := wasm_tabletype_new(wasm_valtype_new(wasm_valtype_kind(valueType.inner())), limits.inner())
	runtime.KeepAlive(valueType)
	runtime.KeepAlive(limits)

	return newTableType(pointer, nil)
}

func (self *TableType) inner() *wasm_tabletype_t {
	return self._inner
}

func (self *TableType) ownedBy() interface{} {
	if self._ownedBy == nil {
		return self
	}

	return self._ownedBy
}

// ValueType returns the TableType's ValueType.
//
//	valueType := NewValueType(I32)
//	limits := NewLimits(1, 4)
//	tableType := NewTableType(valueType, limits)
//	_ = tableType.ValueType()
func (self *TableType) ValueType() *ValueType {
	pointer := wasm_tabletype_element(self.inner())

	runtime.KeepAlive(self)

	return newValueType(pointer, self.ownedBy())
}

// Limits returns the TableType's Limits.
//
//	valueType := NewValueType(I32)
//	limits := NewLimits(1, 4)
//	tableType := NewTableType(valueType, limits)
//	_ = tableType.Limits()
func (self *TableType) Limits() *Limits {
	limits := newLimits(wasm_tabletype_limits(self.inner()), self.ownedBy())

	runtime.KeepAlive(self)

	return limits
}

// IntoExternType converts the TableType into an ExternType.
//
//	valueType := NewValueType(I32)
//	limits := NewLimits(1, 4)
//	tableType := NewTableType(valueType, limits)
//	_ = tableType.IntoExternType()
func (self *TableType) IntoExternType() *ExternType {
	pointer := wasm_tabletype_as_externtype_const(self.inner())

	return newExternType(pointer, self.ownedBy())
}
