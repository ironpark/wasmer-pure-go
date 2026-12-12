package wasmer

import (
	"regexp"
	"runtime"
	"unsafe"
)

// Trap stores trace message with backtrace when an error happened.
type Trap struct {
	_inner   *wasm_trap_t
	_ownedBy interface{}
}

// newWasmTrap creates C wasm_trap structure and returns it's pointer
func newWasmTrap(store *Store, message string) *wasm_trap_t {
	// wasm_trap_new copies the message, which must be NUL-terminated.
	messageBytes := append([]byte(message), 0)
	messageVec := byteVec(messageBytes)

	trap := wasm_trap_new(store.inner(), &messageVec)

	runtime.KeepAlive(store)
	runtime.KeepAlive(messageBytes)

	return trap
}

// newTrapFromPonter creates Trap from wasm_trap structure and attaches GC finalizer for it
func newTrapFromPointer(pointer *wasm_trap_t, ownedBy interface{}) *Trap {
	trap := &Trap{
		_inner:   pointer,
		_ownedBy: ownedBy,
	}

	return trapWithFinalizer(trap, ownedBy)
}

// trapWithFinalizer attaches GC finalizer to the trap
func trapWithFinalizer(trap *Trap, ownedBy interface{}) *Trap {
	if ownedBy == nil {
		runtime.SetFinalizer(trap, func(trap *Trap) {
			inner := trap.inner()

			if inner != nil {
				wasm_trap_delete(inner)
			}
		})
	}

	return trap
}

// NewTrap with a message.
//
//	engine := wasmer.NewEngine()
//	store := wasmer.NewStore(engine)
//	trap := NewTrap(store, "oops")
func NewTrap(store *Store, message string) *Trap {
	pointer := newWasmTrap(store, message)
	trap := &Trap{_inner: pointer}
	return trapWithFinalizer(trap, nil)
}

func (self *Trap) inner() *wasm_trap_t {
	return self._inner
}

func (self *Trap) ownedBy() interface{} {
	if self._ownedBy == nil {
		return self
	}

	return self._ownedBy
}

// Message returns the message attached to the current Trap.
func (self *Trap) Message() string {
	var bytes wasm_byte_vec_t
	wasm_trap_message(self.inner(), &bytes)

	runtime.KeepAlive(self)

	goBytes := goBytes(unsafe.Pointer(bytes.data), int(bytes.size)-1)
	wasm_byte_vec_delete(&bytes)

	return v8TrapPrefix.ReplaceAllString(string(goBytes), "")
}

// v8TrapPrefix matches what Wasmer's V8 backend puts before the message of a
// trap, as in "wasm-c-api trap: Uncaught RuntimeError: unreachable", which
// other backends report as "unreachable".
var v8TrapPrefix = regexp.MustCompile(`^wasm-c-api trap: (Uncaught \w+: )?`)

// Origin returns the top frame of WebAssembly stack responsible for
// this trap.
//
//	frame := trap.Origin()
func (self *Trap) Origin() *Frame {
	frame := wasm_trap_origin(self.inner())

	runtime.KeepAlive(self)

	if frame == nil {
		return nil
	}

	return newFrame(frame, self.ownedBy())
}

// Trace returns the trace of WebAssembly frames for this trap.
func (self *Trap) Trace() *Trace {
	return newTrace(self)
}

// Frame represents a frame of a WebAssembly stack trace.
type Frame struct {
	_inner   *wasm_frame_t
	_ownedBy interface{}
}

func newFrame(pointer *wasm_frame_t, ownedBy interface{}) *Frame {
	frame := &Frame{
		_inner:   pointer,
		_ownedBy: ownedBy,
	}

	if ownedBy == nil {
		runtime.SetFinalizer(frame, func(frame *Frame) {
			wasm_frame_delete(frame.inner())
		})
	}

	return frame
}

func (self *Frame) inner() *wasm_frame_t {
	return self._inner
}

// FunctionIndex returns the function index in the original
// WebAssembly module that this frame corresponds to.
func (self *Frame) FunctionIndex() uint32 {
	index := wasm_frame_func_index(self.inner())

	runtime.KeepAlive(self)

	return uint32(index)
}

// FunctionOffset returns the byte offset from the beginning of the
// function in the original WebAssembly file to the instruction this
// frame points to.
func (self *Frame) FunctionOffset() uint {
	index := wasm_frame_func_offset(self.inner())

	runtime.KeepAlive(self)

	return uint(index)
}

func (self *Frame) Instance() {
	// TODO: See https://github.com/wasmerio/wasmer/blob/6fbc903ea32774c830fd9ee86140d1406ac5d745/lib/c-api/src/wasm_c_api/types/frame.rs#L31-L34
	panic("to do!")
}

// ModuleOffset returns the byte offset from the beginning of the
// original WebAssembly file to the instruction this frame points to.
func (self *Frame) ModuleOffset() uint {
	index := wasm_frame_module_offset(self.inner())

	runtime.KeepAlive(self)

	return uint(index)
}

// Trace represents a WebAssembly trap.
type Trace struct {
	_inner wasm_frame_vec_t
	frames []*Frame
}

func newTrace(trap *Trap) *Trace {
	self := &Trace{}
	wasm_trap_trace(trap.inner(), self.inner())

	runtime.KeepAlive(trap)
	runtime.SetFinalizer(self, func(self *Trace) {
		wasm_frame_vec_delete(self.inner())
	})

	numberOfFrames := int(self.inner().size)
	frames := make([]*Frame, numberOfFrames)
	firstFrame := unsafe.Pointer(self.inner().data)
	sizeOfFramePointer := unsafe.Sizeof(firstFrame)

	var currentFramePointer **wasm_frame_t

	for nth := 0; nth < numberOfFrames; nth++ {
		currentFramePointer = (**wasm_frame_t)(unsafe.Pointer(uintptr(firstFrame) + uintptr(nth)*sizeOfFramePointer))
		frames[nth] = newFrame(*currentFramePointer, self)
	}

	self.frames = frames

	return self
}

func (self *Trace) inner() *wasm_frame_vec_t {
	return &self._inner
}
