package wasmer

import (
	"sync/atomic"
	"unsafe"

	"github.com/ironpark/wasmer-pure-go/internal/purego"
)

// CompilerKind represents the possible compiler types. Since Wasmer 3 they
// are backends, of which CRANELIFT, LLVM and SINGLEPASS compile WebAssembly
// to native code.
type CompilerKind wasmer_backend_t

const (
	// Represents the Cranelift compiler.
	CRANELIFT = CompilerKind(c_CRANELIFT)

	// Represents the LLVM compiler.
	LLVM = CompilerKind(c_LLVM)

	// Represents the Singlepass compiler.
	SINGLEPASS = CompilerKind(c_SINGLEPASS)

	// HEADLESS is the backend without a compiler, which can only run modules
	// compiled ahead of time and deserialized with DeserializeModule.
	HEADLESS = CompilerKind(c_HEADLESS)

	// V8 runs WebAssembly with the V8 engine.
	V8 = CompilerKind(c_V8)
)

// String returns the CompilerKind as a string.
//
//	CRANELIFT.String() // "cranelift"
//	LLVM.String() // "llvm"
func (self CompilerKind) String() string {
	switch self {
	case CRANELIFT:
		return "cranelift"

	case LLVM:
		return "llvm"

	case SINGLEPASS:
		return "singlepass"

	case HEADLESS:
		return "headless"

	case V8:
		return "v8"
	}
	panic("Unknown compiler")
}

// IsCompilerAvailable checks that the given compiler is available
// in the loaded Wasmer library.
//
//	IsCompilerAvailable(CRANELIFT)
func IsCompilerAvailable(compiler CompilerKind) bool {
	mustLoad()

	return wasmer_is_backend_available(wasmer_backend_t(compiler))
}

// EngineKind represents the possible engine types.
//
// Deprecated: Wasmer 3 removed engines: every module is compiled by the
// universal engine. UNIVERSAL is the only engine available.
type EngineKind uint32

const (
	// Represents the Universal engine.
	UNIVERSAL = EngineKind(1)

	// Deprecated constant. Please use UNIVERSAL instead.
	JIT = UNIVERSAL
)

// String returns the EngineKind as a string.
//
//	UNIVERSAL.String() // "universal"
func (self EngineKind) String() string {
	switch self {
	case UNIVERSAL:
		return "universal"
	}
	panic("Unknown engine")
}

// IsEngineAvailable checks that the given engine is available. Only
// UNIVERSAL is, since Wasmer 3.
//
//	IsEngineAvailable(UNIVERSAL)
func IsEngineAvailable(engine EngineKind) bool {
	return engine == UNIVERSAL
}

// Config holds the compiler and the Engine used by the Store.
type Config struct {
	_inner *wasm_config_t
}

// NewConfig instantiates and returns a new Config.
//
//	config := NewConfig()
func NewConfig() *Config {
	mustLoad()

	config := wasm_config_new()

	return &Config{
		_inner: config,
	}
}

func (self *Config) inner() *wasm_config_t {
	return self._inner
}

// UseUniversalEngine sets the engine to Universal in the configuration,
// which is the only engine since Wasmer 3, so it does nothing.
//
//	config := NewConfig()
//	config.UseUniversalEngine()
func (self *Config) UseUniversalEngine() *Config {
	return self
}

// UseJITEngine is a deprecated method. Please use UseUniversalEngine
// instead.
func (self *Config) UseJITEngine() *Config {
	return self.UseUniversalEngine()
}

func (self *Config) useBackend(backend CompilerKind) *Config {
	if !IsCompilerAvailable(backend) {
		panic("The loaded Wasmer library doesn't include the " + backend.String() + " backend; use `IsCompilerAvailable` to avoid this panic")
	}

	wasm_config_set_backend(self.inner(), wasmer_backend_t(backend))

	return self
}

// UseCraneliftCompiler sets the compiler to Cranelift in the configuration.
//
//	config := NewConfig()
//	config.UseCraneliftCompiler()
//
// This method might fail if the Cranelift compiler isn't
// available. Check `IsCompilerAvailable` to learn more.
func (self *Config) UseCraneliftCompiler() *Config {
	return self.useBackend(CRANELIFT)
}

// UseLLVMCompiler sets the compiler to LLVM in the configuration.
//
//	config := NewConfig()
//	config.UseLLVMCompiler()
//
// This method might fail if the LLVM compiler isn't available. Check
// `IsCompilerAvailable` to learn more.
func (self *Config) UseLLVMCompiler() *Config {
	return self.useBackend(LLVM)
}

// UseSinglepassCompiler sets the compiler to Singlepass in the
// configuration.
//
//	config := NewConfig()
//	config.UseSinglepassCompiler()
//
// This method might fail if the Singlepass compiler isn't
// available. Check `IsCompilerAvailable` to learn more.
func (self *Config) UseSinglepassCompiler() *Config {
	return self.useBackend(SINGLEPASS)
}

// UseBackend sets the backend that compiles or runs WebAssembly. It panics
// if the backend isn't available; check IsCompilerAvailable first.
func (self *Config) UseBackend(backend CompilerKind) *Config {
	return self.useBackend(backend)
}

// UseTarget for doing cross-compilation.
//
//	triple, _ := NewTriple("aarch64-unknown-linux-gnu")
//	cpuFeatures := NewCpuFeatures()
//	target := NewTarget(triple, cpuFeatures)
//
//	config := NewConfig()
//	config.UseTarget(target)
func (self *Config) UseTarget(target *Target) *Config {
	wasm_config_set_target(self.inner(), target.take())

	return self
}

// UseFeatures sets the WebAssembly features modules may use. Changing
// features afterwards has no effect on the configuration.
//
//	features := NewFeatures()
//	features.SIMD(true).Threads(true)
//
//	config := NewConfig()
//	config.UseFeatures(features)
func (self *Config) UseFeatures(features *Features) *Config {
	wasm_config_set_features(self.inner(), features.new())

	return self
}

// CanonicalizeNaNs sets whether NaNs produced by floating-point operations
// are canonicalized, for deterministic execution. It panics with the V8
// backend, which the Windows library uses.
func (self *Config) CanonicalizeNaNs(enable bool) *Config {
	wasm_config_sys_canonicalize_nans(self.inner(), enable)

	return self
}

// IsMeteringAvailable reports whether the loaded Wasmer library has the
// metering middleware of PushMeteringMiddleware and GetRemainingPoints. The
// library of the V8 backend, used on Windows, has no middlewares.
func IsMeteringAvailable() bool {
	mustLoad()

	return hasSymbol("wasmer_metering_new")
}

// opCodeMap holds the costs of the first map passed to
// PushMeteringMiddleware: the C cost function receives no context, so all
// metering middlewares share it.
var opCodeMap atomic.Pointer[map[Opcode]uint32]

var meteringCallback = purego.NewCallback(func(op uintptr) uintptr {
	// a simple algorithm for now just map from opcode to cost directly
	// all the responsibility is placed on the caller of PushMeteringMiddleware
	m := opCodeMap.Load()
	if m == nil {
		return 0
	}

	return uintptr((*m)[Opcode(op)]) // no value means no cost
})

// PushMeteringMiddleware allows the middleware metering to be engaged on a map of opcode to cost
//
//	  config := NewConfig()
//		 opmap := map[Opcode]uint32{
//			End: 		1,
//			LocalGet: 	1,
//			I32Add: 	4,
//		 }
//	  config.PushMeteringMiddleware(7865444, opmap)
//
// Only the map of the first call is used, by every metering middleware.
func (self *Config) PushMeteringMiddleware(maxGasUsageAllowed uint64, opMap map[Opcode]uint32) *Config {
	opCodeMap.CompareAndSwap(nil, &opMap)

	return self.pushMetering(maxGasUsageAllowed, meteringCallback)
}

// PushMeteringMiddlewarePtr allows the middleware metering to be engaged on
// a C function pointer, with the signature
//
//	uint64_t cost_function(enum wasmer_parser_operator_t op);
//
// Without cgo, make one with purego:
//
//	cost := purego.NewCallback(func(op uintptr) uintptr {
//		return 1
//	})
//	config := NewConfig()
//	config.PushMeteringMiddlewarePtr(800000000, unsafe.Pointer(cost))
func (self *Config) PushMeteringMiddlewarePtr(maxGasUsageAllowed uint64, p unsafe.Pointer) *Config {
	return self.pushMetering(maxGasUsageAllowed, uintptr(p))
}

func (self *Config) pushMetering(maxGasUsageAllowed uint64, costFunction uintptr) *Config {
	metering := wasmer_metering_new(maxGasUsageAllowed, costFunction)
	wasm_config_push_middleware(self.inner(), wasmer_metering_as_middleware(metering))

	return self
}

// Opcode is a WebAssembly operator, as metering cost functions receive it.
type Opcode wasmer_parser_operator_t
