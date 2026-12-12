package wasmer

import (
	"runtime"
)

func newName(str string) wasm_name_t {
	var name wasm_name_t

	wasm_name_new_from_string(&name, cString(str))

	runtime.KeepAlive(str)

	return name
}

func nameToString(name *wasm_name_t) string {
	if name.data == nil {
		return ""
	}

	return goStringN(name.data, name.size)
}
