package wasmer

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ironpark/wasmer-pure-go/internal/purego"
)

// NativeFunction is a type alias representing a host function that
// can be called as any Go function.
type NativeFunction = func(...interface{}) (interface{}, error)

// Function is a WebAssembly function instance.
type Function struct {
	_inner     *wasm_func_t
	_ownedBy   interface{}
	lazyNative NativeFunction
}

func newFunction(pointer *wasm_func_t, ownedBy interface{}) *Function {
	function := &Function{
		_inner:     pointer,
		_ownedBy:   ownedBy,
		lazyNative: nil,
	}

	if ownedBy == nil {
		runtime.SetFinalizer(function, func(self *Function) {
			wasm_func_delete(self.inner())
		})
	}

	return function
}

// NewFunction instantiates a new Function in the given Store.
//
// It takes three arguments, the Store, the FunctionType and the
// definition for the Function.
//
// The function definition must be a native Go function with a Value
// array as its single argument.  The function must return a Value
// array or an error.
//
// Note:️ Even if the function does not take any argument (or use any
// argument) it must receive a Value array as its single argument. At
// runtime, this array will be empty.  The same applies to the result.
//
//	hostFunction := wasmer.NewFunction(
//		store,
//		wasmer.NewFunctionType(
//			wasmer.NewValueTypes(), // zero argument
//			wasmer.NewValueTypes(wasmer.I32), // one i32 result
//		),
//		func(args []wasmer.Value) ([]wasmer.Value, error) {
//			return []wasmer.Value{wasmer.NewI32(42)}, nil
//		},
//	)
func NewFunction(store *Store, ty *FunctionType, function func([]Value) ([]Value, error)) *Function {
	return newHostFunction(store, ty, &hostFunction{
		store:    store,
		function: function,
	})
}

// NewFunctionWithEnvironment is similar to NewFunction except that
// the user-defined host function (in Go) accepts an additional first
// parameter which is an environment. This environment can be
// anything. It is typed as interface{}.
//
//	type MyEnvironment struct {
//		foo int32
//	}
//
//	environment := &MyEnvironment {
//		foo: 42,
//	}
//
//	hostFunction := wasmer.NewFunction(
//		store,
//		wasmer.NewFunctionType(
//			wasmer.NewValueTypes(), // zero argument
//			wasmer.NewValueTypes(wasmer.I32), // one i32 result
//		),
//		environment,
//		func(environment interface{}, args []wasmer.Value) ([]wasmer.Value, error) {
//			_ := environment.(*MyEnvironment)
//
//			return []wasmer.Value{wasmer.NewI32(42)}, nil
//		},
//	)
func NewFunctionWithEnvironment(store *Store, ty *FunctionType, userEnvironment interface{}, functionWithEnv func(interface{}, []Value) ([]Value, error)) *Function {
	return newHostFunction(store, ty, &hostFunction{
		store:           store,
		functionWithEnv: functionWithEnv,
		userEnvironment: userEnvironment,
	})
}

// newHostFunction creates a function calling hostFunction. The index of
// hostFunction in hostFunctions, plus one since Wasmer rejects a NULL
// environment, is the function's C environment, which Wasmer finalizes,
// removing hostFunction, once nothing can call the function anymore.
func newHostFunction(store *Store, ty *FunctionType, hostFunction *hostFunction) *Function {
	pointer := wasm_func_new_with_env(
		store.inner(),
		ty.inner(),
		functionTrampolineCallback,
		hostFunctions.add(hostFunction)+1,
		functionEnvironmentFinalizerCallback,
	)

	runtime.KeepAlive(store)
	runtime.KeepAlive(ty)

	return newFunction(pointer, nil)
}

var (
	// functionTrampolineCallback is the wasm_func_callback_with_env_t of
	// every host function.
	functionTrampolineCallback = purego.NewCallback(func(env, args, results uintptr) uintptr {
		return cAddr(functionTrampoline(env, cPtr[wasm_val_vec_t](args), cPtr[wasm_val_vec_t](results)))
	})

	functionEnvironmentFinalizerCallback = purego.NewCallback(func(env uintptr) uintptr {
		hostFunctions.remove(env - 1)
		return 0
	})
)

func functionTrampoline(env uintptr, args *wasm_val_vec_t, res *wasm_val_vec_t) (trap *wasm_trap_t) {
	hostFunction := hostFunctions.get(env - 1)
	if hostFunction == nil {
		panic(newErrorWith(fmt.Sprintf("Host function `%d` does not exist", env-1)))
	}

	// A panic must not unwind through Wasmer's frames: it becomes a trap.
	defer func() {
		if r := recover(); r != nil {
			trap = newWasmTrap(hostFunction.store, fmt.Sprintf("panic in a host function: %v", r))
		}
	}()

	arguments := toValueList(args)
	var results []Value
	var err error
	if hostFunction.functionWithEnv != nil {
		results, err = hostFunction.functionWithEnv(hostFunction.userEnvironment, arguments)
	} else {
		results, err = hostFunction.function(arguments)
	}
	if err != nil {
		return newWasmTrap(hostFunction.store, err.Error())
	}

	toValueVec(results, res)

	return nil
}

func (self *Function) inner() *wasm_func_t {
	return self._inner
}

func (self *Function) ownedBy() interface{} {
	if self._ownedBy == nil {
		return self
	}

	return self._ownedBy
}

// IntoExtern converts the Function into an Extern.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	extern := function.IntoExtern()
func (self *Function) IntoExtern() *Extern {
	pointer := wasm_func_as_extern(self.inner())

	return newExtern(pointer, self.ownedBy())
}

// Type returns the Function's FunctionType.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	ty := function.Type()
func (self *Function) Type() *FunctionType {
	ty := wasm_func_type(self.inner())

	runtime.KeepAlive(self)

	return newFunctionType(ty, self.ownedBy())
}

// ParameterArity returns the number of arguments the Function expects as per its definition.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	arity := function.ParameterArity()
func (self *Function) ParameterArity() uint {
	return uint(wasm_func_param_arity(self.inner()))
}

// ResultArity returns the number of results the Function will return.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	arity := function.ResultArity()
func (self *Function) ResultArity() uint {
	return uint(wasm_func_result_arity(self.inner()))
}

// Call will call the Function and return its results as native Go values.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	_ = function.Call(1, 2, 3)
func (self *Function) Call(parameters ...interface{}) (interface{}, error) {
	return self.Native()(parameters...)
}

// Native will turn the Function into a native Go function that can be then called.
//
//	function, _ := instance.Exports.GetFunction("exported_function")
//	nativeFunction = function.Native()
//	_ = nativeFunction(1, 2, 3)
func (self *Function) Native() NativeFunction {
	if self.lazyNative != nil {
		return self.lazyNative
	}

	ty := self.Type()
	expectedParameters := ty.Params()

	self.lazyNative = func(receivedParameters ...interface{}) (interface{}, error) {
		numberOfReceivedParameters := len(receivedParameters)
		numberOfExpectedParameters := len(expectedParameters)
		diff := numberOfExpectedParameters - numberOfReceivedParameters

		if diff > 0 {
			return nil, newErrorWith(fmt.Sprintf("Missing %d argument(s) when calling the function; Expected %d argument(s), received %d", diff, numberOfExpectedParameters, numberOfReceivedParameters))
		} else if diff < 0 {
			return nil, newErrorWith(fmt.Sprintf("Given %d extra argument(s) when calling the function; Expected %d argument(s), received %d", -diff, numberOfExpectedParameters, numberOfReceivedParameters))
		}

		allArguments := make([]wasm_val_t, numberOfReceivedParameters)

		for nth, receivedParameter := range receivedParameters {
			argument, err := fromGoValue(receivedParameter, expectedParameters[nth].Kind())
			if err != nil {
				return nil, newErrorWith(fmt.Sprintf("Argument %d of the function must of of type `%s`, cannot cast value to this type.", nth+1, err))
			}

			allArguments[nth] = argument
		}

		results := wasm_val_vec_t{}
		wasm_val_vec_new_uninitialized(&results, uintptr(len(ty.Results())))
		defer wasm_val_vec_delete(&results)

		arguments := wasm_val_vec_t{}
		defer wasm_val_vec_delete(&arguments)

		if numberOfReceivedParameters > 0 {
			wasm_val_vec_new(&arguments, uintptr(numberOfReceivedParameters), (*wasm_val_t)(unsafe.Pointer(&allArguments[0])))
		}

		trap := wasm_func_call(self.inner(), &arguments, &results)

		runtime.KeepAlive(arguments)
		runtime.KeepAlive(results)

		if trap != nil {
			return nil, newErrorFromTrap(trap)
		}

		switch results.size {
		case 0:
			return nil, nil
		case 1:
			return toGoValue(results.data), nil
		default:
			numberOfValues := int(results.size)
			allResults := make([]interface{}, numberOfValues)
			firstValue := unsafe.Pointer(results.data)
			sizeOfValuePointer := unsafe.Sizeof(wasm_val_t{})

			var currentValuePointer *wasm_val_t

			for nth := 0; nth < numberOfValues; nth++ {
				currentValuePointer = (*wasm_val_t)(unsafe.Pointer(uintptr(firstValue) + uintptr(nth)*sizeOfValuePointer))
				value := toGoValue(currentValuePointer)
				allResults[nth] = value
			}

			return allResults, nil
		}
	}

	return self.lazyNative
}

type hostFunction struct {
	store           *Store
	function        func([]Value) ([]Value, error)
	functionWithEnv func(interface{}, []Value) ([]Value, error)
	userEnvironment interface{} // if the host function has an environment
}

// hostFunctions holds the host functions, by the index their C environment
// is.
var hostFunctions handleTable[*hostFunction]
