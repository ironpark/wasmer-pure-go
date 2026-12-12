package wasmer

import "runtime"

// Engine is used by the Store to drive the compilation and the
// execution of a WebAssembly module.
type Engine struct {
	_inner *wasm_engine_t
}

func newEngine(engine *wasm_engine_t) *Engine {
	self := &Engine{
		_inner: engine,
	}

	runtime.SetFinalizer(self, func(self *Engine) {
		wasm_engine_delete(self.inner())
	})

	return self
}

// NewEngine instantiates and returns a new Engine with the default configuration.
//
//	engine := NewEngine()
func NewEngine() *Engine {
	mustLoad()

	return newEngine(wasm_engine_new())
}

// NewEngineWithConfig instantiates and returns a new Engine with the given configuration.
//
//	config := NewConfig()
//	engine := NewEngineWithConfig(config)
func NewEngineWithConfig(config *Config) *Engine {
	mustLoad()

	return newEngine(wasm_engine_new_with_config(config.inner()))
}

// NewUniversalEngine instantiates and returns a new Universal engine.
//
//	engine := NewUniversalEngine()
func NewUniversalEngine() *Engine {
	config := NewConfig()
	config.UseUniversalEngine()

	return NewEngineWithConfig(config)
}

func (self *Engine) inner() *wasm_engine_t {
	return self._inner
}

// NewJITEngine is a deprecated function. Please use NewUniversalEngine instead.
func NewJITEngine() *Engine {
	return NewUniversalEngine()
}
