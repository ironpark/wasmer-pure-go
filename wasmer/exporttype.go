package wasmer

import (
	"runtime"
	"unsafe"
)

type exportTypes struct {
	_inner      wasm_exporttype_vec_t
	exportTypes []*ExportType
}

func newExportTypes(module *Module) *exportTypes {
	self := &exportTypes{}
	wasm_module_exports(module.inner(), &self._inner)

	runtime.SetFinalizer(self, func(self *exportTypes) {
		self.close()
	})

	numberOfExportTypes := int(self.inner().size)
	types := make([]*ExportType, numberOfExportTypes)
	firstExportType := unsafe.Pointer(self.inner().data)
	sizeOfExportTypePointer := unsafe.Sizeof(firstExportType)

	var currentTypePointer *wasm_exporttype_t

	for nth := 0; nth < numberOfExportTypes; nth++ {
		currentTypePointer = *(**wasm_exporttype_t)(unsafe.Pointer(uintptr(firstExportType) + uintptr(nth)*sizeOfExportTypePointer))
		exportType := newExportType(currentTypePointer, self)
		types[nth] = exportType
	}

	self.exportTypes = types

	return self
}

func (self *exportTypes) inner() *wasm_exporttype_vec_t {
	return &self._inner
}

func (self *exportTypes) close() {
	runtime.SetFinalizer(self, nil)
	wasm_exporttype_vec_delete(&self._inner)
}

// ExportType is a descriptor for an exported WebAssembly value.
type ExportType struct {
	_inner   *wasm_exporttype_t
	_ownedBy interface{}
}

func newExportType(pointer *wasm_exporttype_t, ownedBy interface{}) *ExportType {
	exportType := &ExportType{_inner: pointer, _ownedBy: ownedBy}

	if ownedBy == nil {
		runtime.SetFinalizer(exportType, func(self *ExportType) {
			self.Close()
		})
	}

	return exportType
}

// NewExportType instantiates a new ExportType with a name and an extern type.
//
// Note: An extern type is anything implementing IntoExternType: FunctionType, GlobalType, MemoryType, TableType.
//
//	valueType := NewValueType(I32)
//	globalType := NewGlobalType(valueType, CONST)
//	exportType := NewExportType("a_global", globalType)
func NewExportType(name string, ty IntoExternType) *ExportType {
	mustLoad()

	nameName := newName(name)
	externType := ty.IntoExternType().inner()
	externTypeCopy := wasm_externtype_copy(externType)

	runtime.KeepAlive(ty)

	exportType := wasm_exporttype_new(&nameName, externTypeCopy)

	return newExportType(exportType, nil)
}

func (self *ExportType) inner() *wasm_exporttype_t {
	return self._inner
}

func (self *ExportType) ownedBy() interface{} {
	if self._ownedBy == nil {
		return self
	}

	return self._ownedBy
}

// Name returns the name of the export type.
//
//	exportType := NewExportType("a_global", globalType)
//	exportType.Name() // "global"
func (self *ExportType) Name() string {
	byteVec := wasm_exporttype_name(self.inner())
	name := goStringN(byteVec.data, byteVec.size)

	runtime.KeepAlive(self)

	return name
}

// Type returns the type of the export type.
//
//	exportType := NewExportType("a_global", globalType)
//	exportType.Type() // ExternType
func (self *ExportType) Type() *ExternType {
	ty := wasm_exporttype_type(self.inner())

	runtime.KeepAlive(self)

	return newExternType(ty, self.ownedBy())
}

// Close the ExportType
//
// A runtime finalizer is registered on the ExportType, but it is
// possible to force the destruction of the ExportType by calling
// Close manually.
func (self *ExportType) Close() {
	runtime.SetFinalizer(self, nil)
	wasm_exporttype_delete(self.inner())
}
