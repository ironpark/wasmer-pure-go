package wasmer

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ironpark/wasmer-pure-go/internal/purego"
	"github.com/stretchr/testify/assert"
)

func TestCompilerKind(t *testing.T) {
	assert.Equal(t, CRANELIFT.String(), "cranelift")
	assert.Equal(t, LLVM.String(), "llvm")
	assert.Equal(t, SINGLEPASS.String(), "singlepass")
}

func TestEngineKind(t *testing.T) {
	assert.Equal(t, UNIVERSAL.String(), "universal")

	// Deprecated.
	assert.Equal(t, JIT.String(), "universal")
}

func TestConfig(t *testing.T) {
	config := NewConfig()

	engine := NewEngineWithConfig(config)
	store := NewStore(engine)
	module, err := NewModule(store, testGetBytes("tests.wasm"))
	assert.NoError(t, err)

	instance, err := NewInstance(module, NewImportObject())
	assert.NoError(t, err)

	sum, err := instance.Exports.GetFunction("sum")
	assert.NoError(t, err)

	result, err := sum(37, 5)
	assert.NoError(t, err)
	assert.Equal(t, result, int32(42))
}

func TestConfigForMetering(t *testing.T) {
	if !IsMeteringAvailable() {
		t.Skip("the library has no metering")
	}
	opmap := map[Opcode]uint32{
		End:      1,
		LocalGet: 1,
		I32Add:   4,
	}
	config := NewConfig().PushMeteringMiddleware(800000000, opmap)
	engine := NewEngineWithConfig(config)
	store := NewStore(engine)
	module, err := NewModule(store, testGetBytes("tests.wasm"))
	assert.NoError(t, err)

	instance, err := NewInstance(module, NewImportObject())
	assert.NoError(t, err)

	sum, err := instance.Exports.GetFunction("sum")
	assert.NoError(t, err)

	result, err := sum(37, 5)
	assert.NoError(t, err)
	assert.Equal(t, result, int32(42))
	rp := instance.GetRemainingPoints()
	assert.Equal(t, int(rp), 800000000-7)
	// total instruction count should be 27
}

// meteringCost is a C cost function made with purego, the cgo-free way to
// call PushMeteringMiddlewarePtr.
var meteringCost = purego.NewCallback(func(op uintptr) uintptr {
	switch Opcode(op) {
	case End, LocalGet:
		return 1
	case I32Add:
		return 4
	}
	return 0
})

func TestConfigForMeteringFn(t *testing.T) {
	if !IsMeteringAvailable() {
		t.Skip("the library has no metering")
	}
	config := NewConfig().PushMeteringMiddlewarePtr(800000000, *(*unsafe.Pointer)(unsafe.Pointer(&meteringCost)))
	engine := NewEngineWithConfig(config)
	store := NewStore(engine)
	module, err := NewModule(store, testGetBytes("tests.wasm"))
	assert.NoError(t, err)

	instance, err := NewInstance(module, NewImportObject())
	assert.NoError(t, err)

	sum, err := instance.Exports.GetFunction("sum")
	assert.NoError(t, err)

	result, err := sum(37, 5)
	assert.NoError(t, err)
	assert.Equal(t, result, int32(42))
	rp := instance.GetRemainingPoints()
	assert.Equal(t, int(rp), 800000000-7)
	// total instruction count should be 27
}

func TestConfig_AllCombinations(t *testing.T) {
	type Test struct {
		compilerName string
		engineName   string
		config       *Config
	}
	configs := []Test{}

	is_amd64 := runtime.GOARCH == "amd64"
	// is_aarch64 := runtime.GOARCH == "arm64"
	is_linux := runtime.GOOS == "linux"
	is_darwin := runtime.GOOS == "darwin"
	// is_windows := runtime.GOOS == "windows"
	has_universal := IsEngineAvailable(UNIVERSAL)

	if IsCompilerAvailable(CRANELIFT) {
		// Cranelift with the Universal engine works everywhere
		if has_universal {
			configs = append(configs, Test{"Cranelift", "Universal", NewConfig().UseCraneliftCompiler().UseUniversalEngine()})
		}
	}

	if IsCompilerAvailable(LLVM) {
		// LLVM with the Universal engine works on Linux+Darwin/amd64.
		if has_universal && is_amd64 && (is_linux || is_darwin) {
			configs = append(configs, Test{"LLVM", "Universal", NewConfig().UseLLVMCompiler().UseUniversalEngine()})
		}
	}

	if IsCompilerAvailable(SINGLEPASS) {
		// Singlepass with the Universal engine works on Linux+Darwin/amd64.
		if has_universal && is_amd64 && (is_linux || is_darwin) {
			configs = append(configs, Test{"Singlepass", "Universal", NewConfig().UseSinglepassCompiler().UseUniversalEngine()})
		}
	}

	for _, test := range configs {
		t.Run(
			fmt.Sprintf("compiler=%s, engine=%s", test.compilerName, test.engineName),
			func(t *testing.T) {
				engine := NewEngineWithConfig(test.config)
				store := NewStore(engine)
				module, err := NewModule(store, testGetBytes("tests.wasm"))
				assert.NoError(t, err)

				instance, err := NewInstance(module, NewImportObject())
				assert.NoError(t, err)

				sum, err := instance.Exports.GetFunction("sum")
				assert.NoError(t, err)

				result, err := sum(37, 5)
				assert.NoError(t, err)
				assert.Equal(t, result, int32(42))
			},
		)
	}
}
