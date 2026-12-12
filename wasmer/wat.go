package wasmer

import (
	"unsafe"
)

// Wat2Wasm parses a string as either WAT code or a binary Wasm module.
//
// See https://webassembly.github.io/spec/core/text/index.html.
//
// Note: This is not part of the standard Wasm C API. It is Wasmer specific.
//
//	wat := "(module)"
//	wasm, _ := Wat2Wasm(wat)
//	engine := wasmer.NewEngine()
//	store := wasmer.NewStore(engine)
//	module, _ := wasmer.NewModule(store, wasmBytes)
func Wat2Wasm(wat string) ([]byte, error) {
	mustLoad()

	var watBytes wasm_byte_vec_t
	watLength := len(wat)

	wasm_byte_vec_new(&watBytes, uintptr(watLength), cString(wat))
	defer wasm_byte_vec_delete(&watBytes)

	var wasm wasm_byte_vec_t

	err := maybeNewErrorFromWasmer(func() bool {
		wat2wasm(&watBytes, &wasm)

		return wasm.data == nil
	})
	if err != nil {
		return nil, err
	}

	defer wasm_byte_vec_delete(&wasm)

	wasmBytes := goBytes(unsafe.Pointer(wasm.data), int(wasm.size))

	return wasmBytes, nil
}
