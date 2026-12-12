package wasmer

import (
	"runtime"
)

// WasiVersion represents the possible WASI versions.
type WasiVersion wasi_version_t

const (
	// Latest version. It's a “floating” version, i.e. it's an
	// alias to the latest version. Using this version is a way to
	// ensure that modules will run only if they come with the
	// latest WASI version (in case of security issues for
	// instance), by just updating the runtime.
	WASI_VERSION_LATEST = WasiVersion(c_LATEST)

	// Represents the wasi_unstable version.
	WASI_VERSION_SNAPSHOT0 = WasiVersion(c_SNAPSHOT0)

	// Represents the wasi_snapshot_preview1 version.
	WASI_VERSION_SNAPSHOT1 = WasiVersion(c_SNAPSHOT1)

	// Represents an invalid version.
	WASI_VERSION_INVALID = WasiVersion(c_INVALID_VERSION)
)

// String returns the WasiVersion as a string.
//
//	WASI_VERSION_SNAPSHOT0.String() //  "wasi_unstable"
//	WASI_VERSION_SNAPSHOT1.String() // "wasi_snapshot_preview1"
func (self WasiVersion) String() string {
	switch self {
	case WASI_VERSION_LATEST:
		return "__latest__"
	case WASI_VERSION_SNAPSHOT0:
		return "wasi_unstable"
	case WASI_VERSION_SNAPSHOT1:
		return "wasi_snapshot_preview1"
	case WASI_VERSION_INVALID:
		return "__unknown__"
	}
	panic("Unknown WASI version")
}

// GetWasiVersion returns the WASI version of the given Module if any,
// WASI_VERSION_INVALID otherwise.
//
//	wasiVersion := GetWasiVersion(module)
func GetWasiVersion(module *Module) WasiVersion {
	return WasiVersion(wasi_get_wasi_version(module.inner()))
}

// WasiStateBuilder is a convenient API for configuring WASI.
type WasiStateBuilder struct {
	_inner *wasi_config_t

	captureStdout, captureStderr bool
}

// NewWasiStateBuilder creates a new WASI state builder, starting by
// configuring the WASI program name.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program")
func NewWasiStateBuilder(programName string) *WasiStateBuilder {
	mustLoad()

	wasiConfig := wasi_config_new(programName)

	stateBuilder := &WasiStateBuilder{
		_inner: wasiConfig,
	}

	return stateBuilder
}

// Argument configures a new argument to the WASI module.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program").
//		Argument("--foo")
func (self *WasiStateBuilder) Argument(argument string) *WasiStateBuilder {
	wasi_config_arg(self.inner(), argument)

	return self
}

// Environment configures a new environment variable for the WASI module.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("KEY", "VALUE")
func (self *WasiStateBuilder) Environment(key string, value string) *WasiStateBuilder {
	wasi_config_env(self.inner(), key, value)

	return self
}

// PreopenDirectory configures a new directory to pre-open.
//
// This opens the given directory at the virtual root /, and allows
// the WASI module to read and write to the given directory.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("KEY", "VALUE").
//		PreopenDirectory("bar")
func (self *WasiStateBuilder) PreopenDirectory(preopenDirectory string) *WasiStateBuilder {
	wasi_config_preopen_dir(self.inner(), preopenDirectory)

	return self
}

// MapDirectory configures a new directory to pre-open with a
// different name exposed to the WASI module.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("KEY", "VALUE").
//		MapDirectory("the_host_current_directory", ".")
func (self *WasiStateBuilder) MapDirectory(alias string, directory string) *WasiStateBuilder {
	wasi_config_mapdir(self.inner(), alias, directory)

	return self
}

// InheritStdin configures the WASI module to inherit the stdin from
// the host.
func (self *WasiStateBuilder) InheritStdin() *WasiStateBuilder {
	wasi_config_inherit_stdin(self.inner())

	return self
}

// CaptureStdout configures the WASI module to capture its stdout.
//
//	wasiStateBuilder := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("KEY", "VALUE").
//		MapDirectory("the_host_current_directory", ".")
//		CaptureStdout()
func (self *WasiStateBuilder) CaptureStdout() *WasiStateBuilder {
	wasi_config_capture_stdout(self.inner())
	self.captureStdout = true

	return self
}

// InheritStdout configures the WASI module to inherit the stdout from
// the host.
func (self *WasiStateBuilder) InheritStdout() *WasiStateBuilder {
	wasi_config_inherit_stdout(self.inner())
	self.captureStdout = false

	return self
}

// CaptureStderr configures the WASI module to capture its stderr.
func (self *WasiStateBuilder) CaptureStderr() *WasiStateBuilder {
	wasi_config_capture_stderr(self.inner())
	self.captureStderr = true

	return self
}

// InheritStderr configures the WASI module to inherit the stderr from
// the host.
func (self *WasiStateBuilder) InheritStderr() *WasiStateBuilder {
	wasi_config_inherit_stderr(self.inner())
	self.captureStderr = false

	return self
}

// Finalize tells the state builder to produce a WasiEnvironment. It
// consumes the current WasiStateBuilder.
//
// It can return an error if the state builder contains invalid
// configuration.
//
//	wasiEnvironment, err := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("KEY", "VALUE").
//		MapDirectory("the_host_current_directory", ".")
//		CaptureStdout().
//	  Finalize()
func (self *WasiStateBuilder) Finalize() (*WasiEnvironment, error) {
	return newWasiEnvironment(self)
}

func (self *WasiStateBuilder) inner() *wasi_config_t {
	return self._inner
}

// WasiEnvironment represents the environment provided to the WASI
// imports (see NewFunctionWithEnvironment which is designed for
// user-defined host function; that's the same idea here but applied
// to WASI functions and other imports).
type WasiEnvironment struct {
	config *wasi_config_t // until _inner is created
	_inner *wasi_env_t

	capture capture
}

func newWasiEnvironment(stateBuilder *WasiStateBuilder) (*WasiEnvironment, error) {
	if stateBuilder._inner == nil {
		return nil, newErrorWith("the WASI state builder was already finalized")
	}

	self := &WasiEnvironment{config: stateBuilder._inner}
	self.capture.stdout = stateBuilder.captureStdout
	self.capture.stderr = stateBuilder.captureStderr
	stateBuilder._inner = nil

	runtime.SetFinalizer(self, func(environment *WasiEnvironment) {
		if environment._inner != nil {
			wasi_env_delete(environment._inner)
		}
	})

	return self, nil
}

// create creates the C environment in store, from the configuration, which
// it consumes. A WASI environment belongs to the first store it is used
// with.
func (self *WasiEnvironment) create(store *Store) error {
	if self._inner != nil {
		return nil
	}

	if self.config == nil {
		return newErrorWith("the WASI environment could not be created")
	}

	config := self.config
	self.config = nil

	if err := maybeNewErrorFromWasmer(func() bool {
		self._inner = wasi_env_new(store.inner(), config)
		runtime.KeepAlive(store)

		return self._inner == nil
	}); err != nil {
		return err
	}

	return nil
}

func (self *WasiEnvironment) inner() *wasi_env_t {
	return self._inner
}

// ReadStdout reads the WASI module stdout if captured with
// WasiStateBuilder.CaptureStdout
//
//	wasiEnv, _ := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("ABC", "DEF").
//		Environment("X", "ZY").
//		MapDirectory("the_host_current_directory", ".").
//		CaptureStdout().
//		Finalize()
//
//	importObject, _ := wasiEnv.GenerateImportObject(store, module)
//	instance, _ := NewInstance(module, importObject)
//	start, _ := instance.Exports.GetWasiStartFunction()
//
//	start()
//
//	stdout := string(wasiEnv.ReadStdout())
func (self *WasiEnvironment) ReadStdout() []byte {
	return self.capture.read(1)
}

// ReadStderr reads the WASI module stderr if captured with
// WasiStateBuilder.CaptureStderr. See ReadStdout to see an example.
func (self *WasiEnvironment) ReadStderr() []byte {
	return self.capture.read(2)
}

// GenerateImportObject generates an import object, that can be
// extended and passed to NewInstance.
//
//	wasiEnv, _ := NewWasiStateBuilder("test-program").
//		Argument("--foo").
//		Environment("ABC", "DEF").
//		Environment("X", "ZY").
//		MapDirectory("the_host_current_directory", ".").
//		Finalize()
//
//	importObject, _ := wasiEnv.GenerateImportObject(store, module)
//	instance, _ := NewInstance(module, importObject)
//	start, _ := instance.Exports.GetWasiStartFunction()
//
//	start()
func (self *WasiEnvironment) GenerateImportObject(store *Store, module *Module) (*ImportObject, error) {
	if err := self.create(store); err != nil {
		return nil, err
	}

	var wasiNamedExterns wasmer_named_extern_vec_t
	wasmer_named_extern_vec_new_empty(&wasiNamedExterns)

	err := maybeNewErrorFromWasmer(func() bool {
		ok := wasi_get_unordered_imports(self.inner(), module.inner(), &wasiNamedExterns)
		runtime.KeepAlive(module)

		return !ok
	})
	if err != nil {
		return nil, err
	}

	importObject := NewImportObject()
	importObject.wasiEnvironment = self

	for _, currentNamedExtern := range cSlice(wasiNamedExterns.data, wasiNamedExterns.size) {
		module := nameToString(wasmer_named_extern_module(currentNamedExtern))
		name := nameToString(wasmer_named_extern_name(currentNamedExtern))
		extern := newExtern(wasm_extern_copy(wasmer_named_extern_unwrap(currentNamedExtern)), nil)

		_, exists := importObject.externs[module]

		if !exists {
			importObject.externs[module] = make(map[string]IntoExtern)
		}

		importObject.externs[module][name] = extern
	}

	wasmer_named_extern_vec_delete(&wasiNamedExterns)

	self.capture.wrap(store, importObject)

	return importObject, nil
}
