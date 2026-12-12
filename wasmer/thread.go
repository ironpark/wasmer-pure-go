package wasmer

import (
	"reflect"
	"runtime"
	"sync"
)

// # Thread affinity
//
// A store of Wasmer's V8 backend, which the Windows library uses, must only
// be used from the OS thread that created it, and Go moves goroutines between
// OS threads. So when the library has the V8 backend, every C function is
// called on a single OS thread, owned by a goroutine locked to it: a call
// made on another thread is handed to that goroutine, and waits for it.
// Host functions, which C calls back, run on that thread, so the calls they
// make are made directly.
//
// This serializes the use of Wasmer across goroutines, and a host function
// must not wait on a goroutine that uses Wasmer.

var (
	pinOnce    sync.Once
	pinnedTID  uint64
	pinnedJobs chan func()
)

// pinnable reports whether C calls can be pinned to one thread on this
// platform, which takes knowing which thread code runs on.
func pinnable() bool { return currentThreadID != nil }

// startPinnedThread starts the goroutine that owns the pinned thread.
func startPinnedThread() {
	pinOnce.Do(func() {
		pinnedJobs = make(chan func())
		ready := make(chan uint64)
		go func() {
			runtime.LockOSThread()
			ready <- currentThreadID()
			for job := range pinnedJobs {
				job()
			}
		}()
		pinnedTID = <-ready
	})
}

// onPinnedThread runs f on the pinned thread and returns once it has run,
// panicking with its panic if it panics.
func onPinnedThread(f func()) {
	if currentThreadID() == pinnedTID {
		f()
		return
	}
	done := make(chan any, 1)
	pinnedJobs <- func() {
		defer func() { done <- recover() }()
		f()
	}
	if p := <-done; p != nil {
		panic(p)
	}
}

// pinSymbol makes the function variable of s, already bound, run its C
// function on the pinned thread.
func pinSymbol(s symbol) {
	fn := reflect.ValueOf(s.fptr).Elem()
	c := reflect.ValueOf(fn.Interface())
	fn.Set(reflect.MakeFunc(fn.Type(), func(args []reflect.Value) (out []reflect.Value) {
		onPinnedThread(func() { out = c.Call(args) })
		return out
	}))
}
