//go:build !linux && !windows

package wasmer

// currentThreadID is nil where this package doesn't know which thread code
// runs on, and doesn't pin C calls to one thread: a V8 library must then be
// used from a goroutine locked to its OS thread with runtime.LockOSThread.
var currentThreadID func() uint64
