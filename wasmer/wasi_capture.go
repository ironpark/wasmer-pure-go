package wasmer

import (
	"encoding/binary"
	"sync"
	"sync/atomic"
)

// capture captures what a WASI program writes to stdout and stderr.
//
// Wasmer's C API captures them into pipes whose other ends it drops, so
// the program's writes fail (wasmerio/wasmer#4524). Instead, the fd_write
// import is wrapped: writes to a captured descriptor are read from the
// instance's memory into a buffer here, and the others are passed on.
type capture struct {
	stdout, stderr bool // whether to capture them

	memory atomic.Pointer[Memory] // the instance's, once instantiated

	mu           sync.Mutex
	stdoutBuffer []byte
	stderrBuffer []byte
}

// The WASI errno values fd_write returns here.
const (
	wasiErrnoSuccess = 0
	wasiErrnoFault   = 21
)

// wrap replaces the fd_write imports of importObject with ones that capture
// the descriptors to capture.
func (self *capture) wrap(store *Store, importObject *ImportObject) {
	if !self.stdout && !self.stderr {
		return
	}

	for _, namespace := range []string{"wasi_snapshot_preview1", "wasi_unstable"} {
		extern, ok := importObject.externs[namespace]["fd_write"].(*Extern)
		if !ok {
			continue
		}
		original := extern.IntoFunction()
		if original == nil {
			continue
		}

		importObject.externs[namespace]["fd_write"] = NewFunction(store, original.Type(), func(args []Value) ([]Value, error) {
			fd := args[0].I32()
			if (fd == 1 && self.stdout) || (fd == 2 && self.stderr) {
				return []Value{NewI32(self.write(fd, uint32(args[1].I32()), uint32(args[2].I32()), uint32(args[3].I32())))}, nil
			}

			result, err := original.Call(args[0].I32(), args[1].I32(), args[2].I32(), args[3].I32())
			if err != nil {
				return nil, err
			}

			return []Value{NewI32(result)}, nil
		})
	}
}

// write implements fd_write(fd, iovs, iovsLen, nwritten) for a captured fd,
// returning the errno.
func (self *capture) write(fd int32, iovs, iovsLen, nwritten uint32) int32 {
	memory := self.memory.Load()
	if memory == nil {
		return wasiErrnoFault
	}
	data := memory.Data()

	in := func(offset, length uint32) bool {
		return uint64(offset)+uint64(length) <= uint64(len(data))
	}
	if !in(iovs, iovsLen*8) || !in(nwritten, 4) {
		return wasiErrnoFault
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	buffer := &self.stdoutBuffer
	if fd == 2 {
		buffer = &self.stderrBuffer
	}

	var written uint32
	for i := range iovsLen {
		iov := data[iovs+i*8:]
		ptr := binary.LittleEndian.Uint32(iov)
		length := binary.LittleEndian.Uint32(iov[4:])
		if !in(ptr, length) {
			return wasiErrnoFault
		}
		*buffer = append(*buffer, data[ptr:ptr+length]...)
		written += length
	}
	binary.LittleEndian.PutUint32(data[nwritten:], written)

	return wasiErrnoSuccess
}

// read returns and drains what was captured from fd.
func (self *capture) read(fd int32) []byte {
	self.mu.Lock()
	defer self.mu.Unlock()

	buffer := &self.stdoutBuffer
	if fd == 2 {
		buffer = &self.stderrBuffer
	}
	out := *buffer
	*buffer = nil
	if out == nil {
		out = []byte{}
	}

	return out
}
