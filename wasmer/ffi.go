package wasmer

//go:generate go run ../gen -include ../gen/include -pkg .

import (
	"unsafe"
)

// # Naming
//
// This package is a purego port of github.com/wasmerio/wasmer-go. To keep
// the port close to the original cgo code, C types and functions keep their
// C names: `C.wasm_engine_t` became `wasm_engine_t`, `C.wasm_func_call(...)`
// became `wasm_func_call(...)` and so on. C functions are Go function
// variables bound in load.go, declared in ffi_bindings.go, which `go
// generate` writes from the headers in gen/include. C constants are c_NAME,
// with values generated into ffi_consts.go.
//
// C scalar types map as follows: size_t => uintptr, bool => bool,
// int => int32, uint32_t => uint32, float => float32, double => float64,
// enums => uint32 (wasi_version_t => int32).
//
// Pointers to the opaque types below always point at memory owned by Wasmer
// and are never dereferenced from Go. Value types (vectors, `wasm_val_t`,
// `wasm_limits_t`) mirror the C layout exactly, which ffi_layout.go checks at
// compile time, and may live in Go memory; only pass pointers to them to C
// for the duration of a call.

// Opaque C types.
type (
	wasm_config_t         struct{ _ [0]byte }
	wasm_engine_t         struct{ _ [0]byte }
	wasm_store_t          struct{ _ [0]byte }
	wasm_module_t         struct{ _ [0]byte }
	wasm_instance_t       struct{ _ [0]byte }
	wasm_extern_t         struct{ _ [0]byte }
	wasm_func_t           struct{ _ [0]byte }
	wasm_global_t         struct{ _ [0]byte }
	wasm_memory_t         struct{ _ [0]byte }
	wasm_table_t          struct{ _ [0]byte }
	wasm_trap_t           struct{ _ [0]byte }
	wasm_frame_t          struct{ _ [0]byte }
	wasm_valtype_t        struct{ _ [0]byte }
	wasm_functype_t       struct{ _ [0]byte }
	wasm_globaltype_t     struct{ _ [0]byte }
	wasm_memorytype_t     struct{ _ [0]byte }
	wasm_tabletype_t      struct{ _ [0]byte }
	wasm_externtype_t     struct{ _ [0]byte }
	wasm_importtype_t     struct{ _ [0]byte }
	wasm_exporttype_t     struct{ _ [0]byte }
	wasi_config_t         struct{ _ [0]byte }
	wasi_env_t            struct{ _ [0]byte }
	wasmer_cpu_features_t struct{ _ [0]byte }
	wasmer_features_t     struct{ _ [0]byte }
	wasmer_metering_t     struct{ _ [0]byte }
	wasmer_middleware_t   struct{ _ [0]byte }
	wasmer_named_extern_t struct{ _ [0]byte }
	wasmer_target_t       struct{ _ [0]byte }
	wasmer_triple_t       struct{ _ [0]byte }
)

// C scalar typedefs and enums. Their sizes are checked in ffi_layout.go.
type (
	wasm_valkind_t           = uint8
	wasm_mutability_t        = uint8
	wasm_externkind_t        = uint8
	wasm_memory_pages_t      = uint32
	wasm_table_size_t        = uint32
	wasmer_backend_t         = uint32
	wasmer_parser_operator_t = uint32
	wasi_version_t           = int32
)

// Vector types, all laid out as `{ size_t size; T *data; }`.
type (
	wasm_byte_vec_t struct {
		size uintptr
		data *byte
	}
	wasm_val_vec_t struct {
		size uintptr
		data *wasm_val_t
	}
	wasm_valtype_vec_t struct {
		size uintptr
		data **wasm_valtype_t
	}
	wasm_extern_vec_t struct {
		size uintptr
		data **wasm_extern_t
	}
	wasm_frame_vec_t struct {
		size uintptr
		data **wasm_frame_t
	}
	wasm_importtype_vec_t struct {
		size uintptr
		data **wasm_importtype_t
	}
	wasm_exporttype_vec_t struct {
		size uintptr
		data **wasm_exporttype_t
	}
	wasmer_named_extern_vec_t struct {
		size uintptr
		data **wasmer_named_extern_t
	}
)

// wasm_name_t and wasm_message_t are aliases of wasm_byte_vec_t in C.
type (
	wasm_name_t    = wasm_byte_vec_t
	wasm_message_t = wasm_byte_vec_t
)

type wasm_limits_t struct {
	min uint32
	max uint32
}

// wasm_val_t is `{ wasm_valkind_t kind; union { int32_t i32; int64_t i64;
// float32_t f32; float64_t f64; wasm_ref_t *ref; } of; }`.
type wasm_val_t struct {
	kind wasm_valkind_t
	_    [7]byte
	of   uint64
}

// Replacements for the union accessors of the original cgo preamble.
func (v *wasm_val_t) i32() int32   { return *(*int32)(unsafe.Pointer(&v.of)) }
func (v *wasm_val_t) i64() int64   { return *(*int64)(unsafe.Pointer(&v.of)) }
func (v *wasm_val_t) f32() float32 { return *(*float32)(unsafe.Pointer(&v.of)) }
func (v *wasm_val_t) f64() float64 { return *(*float64)(unsafe.Pointer(&v.of)) }

// cString returns a NUL-terminated copy of s, for C parameters that are not
// bound as Go strings. This replaces cgo's `C.CString`; the copy lives in Go
// memory, so there is nothing to free.
func cString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

// goStringN copies n bytes at p into a Go string, replacing `C.GoStringN`.
func goStringN[N ~int | ~int32 | ~uintptr](p *byte, n N) string {
	if p == nil || n <= 0 {
		return ""
	}
	return string(unsafe.Slice(p, n))
}

// goBytes copies n bytes at p into a Go slice, replacing `C.GoBytes`.
func goBytes(p unsafe.Pointer, n int) []byte {
	if p == nil || n <= 0 {
		return []byte{}
	}
	return append([]byte(nil), unsafe.Slice((*byte)(p), n)...)
}

// cPtr converts a pointer received from C as a uintptr, as in callbacks, to
// a typed pointer, in a way go vet accepts.
func cPtr[T any](p uintptr) *T {
	return *(**T)(unsafe.Pointer(&p))
}

// cAddr returns the address of the C object p points to.
func cAddr[T any](p *T) uintptr {
	return uintptr(unsafe.Pointer(p))
}

// cSlice returns the n elements of type T at p, in C memory.
func cSlice[T any](p *T, n uintptr) []T {
	if p == nil || n == 0 {
		return nil
	}
	return unsafe.Slice(p, n)
}

// byteVec returns a wasm_byte_vec_t borrowing b, for C parameters that only
// read the vector during the call. Keep b alive until the call returns.
func byteVec(b []byte) wasm_byte_vec_t {
	if len(b) == 0 {
		return wasm_byte_vec_t{}
	}
	return wasm_byte_vec_t{size: uintptr(len(b)), data: &b[0]}
}

// wasm_name_delete is a macro of wasm_byte_vec_delete in C.
func wasm_name_delete(name *wasm_name_t) {
	wasm_byte_vec_delete(name)
}

// wasm_name_new_from_string is a static inline function in C: it copies the
// NUL-terminated string s into a new name, without the NUL.
func wasm_name_new_from_string(out *wasm_name_t, s *byte) {
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(s), n)) != 0 {
		n++
	}
	wasm_byte_vec_new(out, uintptr(n), s)
}
