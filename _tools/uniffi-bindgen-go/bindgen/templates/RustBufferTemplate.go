{#/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */#}

// GoRustBuffer wraps the FFI RustBuffer struct, c_RustBuffer.
{#- See go::remap_ffi_val and go::ffi_invoke, these places
	handle all of the wrapping logic
#}
type GoRustBuffer struct {
	inner c_RustBuffer
}

type RustBufferI interface {
	AsReader() *bytes.Reader
	Free()
	ToGoBytes() []byte
	Data() unsafe.Pointer
	Len() uint64
	Capacity() uint64
}

// c_RustBuffer fields exposed as an interface so they can be accessed in different Go packages.
// See https://github.com/golang/go/issues/13467
type ExternalCRustBuffer interface {
	Data() unsafe.Pointer
	Len() uint64
	Capacity() uint64
}

func RustBufferFromC(b c_RustBuffer) ExternalCRustBuffer {
	return GoRustBuffer {
		inner: b,
	}
}

func CFromRustBuffer(b ExternalCRustBuffer) c_RustBuffer {
	return c_RustBuffer {
		capacity: c_uint64_t(b.Capacity()),
		len: c_uint64_t(b.Len()),
		data: (*c_uchar)(b.Data()),
	}
}

func RustBufferFromExternal(b ExternalCRustBuffer) GoRustBuffer {
	return GoRustBuffer {
		inner: c_RustBuffer {
			capacity: c_uint64_t(b.Capacity()),
			len: c_uint64_t(b.Len()),
			data: (*c_uchar)(b.Data()),
		},
	}
}

func (cb GoRustBuffer) Capacity() uint64 {
	return uint64(cb.inner.capacity)
}

func (cb GoRustBuffer) Len() uint64 {
	return uint64(cb.inner.len)
}

func (cb GoRustBuffer) Data() unsafe.Pointer {
	return unsafe.Pointer(cb.inner.data)
}

func (cb GoRustBuffer) AsReader() *bytes.Reader {
	b := unsafe.Slice(cb.inner.data, cb.inner.len)
	return bytes.NewReader(b)
}

func (cb GoRustBuffer) Free() {
	rustCall(func( status *c_RustCallStatus) bool {
		c_{{ ci.ffi_rustbuffer_free().name() }}(cb.inner, status)
		return false
	})
}

func (cb GoRustBuffer) ToGoBytes() []byte {
	// Like cgo's C.GoBytes, a copy that is never nil.
	b := make([]byte, cb.inner.len)
	copy(b, unsafe.Slice(cb.inner.data, cb.inner.len))
	return b
}


func stringToRustBuffer(str string) c_RustBuffer {
	return bytesToRustBuffer([]byte(str))
}

func bytesToRustBuffer(b []byte) c_RustBuffer {
	if len(b) == 0 {
		return c_RustBuffer{}
	}
	// We can pass the pointer along here, as it is pinned
	// for the duration of this call
	foreign := c_ForeignBytes {
		len: c_int(len(b)),
		data: (*c_uchar)(unsafe.Pointer(&b[0])),
	}
	
	return rustCall(func( status *c_RustCallStatus) c_RustBuffer {
		return c_{{ ci.ffi_rustbuffer_from_bytes().name() }}(foreign, status)
	})
}
