package wasmer

import (
	"testing"

	"github.com/ebitengine/purego"
)

// TestUpstreamPurego checks that the package links and works in a program
// that also uses purego itself: the copy in internal/purego must not define
// global symbols purego defines too.
func TestUpstreamPurego(t *testing.T) {
	cb := purego.NewCallback(func(a, b uintptr) uintptr { return a + b })
	var add func(a, b uintptr) uintptr
	purego.RegisterFunc(&add, cb)
	if got := add(2, 3); got != 5 {
		t.Fatalf("purego callback returned %d, want 5", got)
	}

	store := NewStore(NewEngine())
	module, err := NewModule(store, []byte(`
		(module
		  (import "env" "add" (func $add (param i32 i32) (result i32)))
		  (func (export "run") (param i32) (result i32)
		    local.get 0
		    i32.const 1
		    call $add))`))
	if err != nil {
		t.Fatal(err)
	}
	host := NewFunction(store, NewFunctionType(NewValueTypes(I32, I32), NewValueTypes(I32)),
		func(args []Value) ([]Value, error) {
			return []Value{NewI32(int32(add(uintptr(args[0].I32()), uintptr(args[1].I32()))))}, nil
		})
	imports := NewImportObject()
	imports.Register("env", map[string]IntoExtern{"add": host})
	instance, err := NewInstance(module, imports)
	if err != nil {
		t.Fatal(err)
	}
	run, err := instance.Exports.GetFunction("run")
	if err != nil {
		t.Fatal(err)
	}
	got, err := run(41)
	if err != nil {
		t.Fatal(err)
	}
	if got != int32(42) {
		t.Fatalf("run(41) = %v, want 42", got)
	}
}
