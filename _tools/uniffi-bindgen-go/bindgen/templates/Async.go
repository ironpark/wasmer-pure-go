{#/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */#}

const (
	uniffiRustFuturePollReady      int8 = 0
	uniffiRustFuturePollMaybeReady int8 = 1
)

type rustFuturePollFunc func(c_uint64_t, c_UniffiRustFutureContinuationCallback, c_uint64_t)
type rustFutureCompleteFunc[T any] func(c_uint64_t, *c_RustCallStatus) T
type rustFutureFreeFunc func(c_uint64_t)

// uniffiGoHandles maps the handles that C keeps for Go values, like
// runtime/cgo.Handle does with cgo.
var (
	uniffiGoHandles    sync.Map
	uniffiGoHandleNext atomic.Uint64
)

func uniffiNewGoHandle(value any) uint64 {
	handle := uniffiGoHandleNext.Add(1)
	uniffiGoHandles.Store(handle, value)
	return handle
}

func uniffiGoHandleValue(handle uint64) any {
	value, ok := uniffiGoHandles.Load(handle)
	if !ok {
		panic(fmt.Errorf("no Go value for handle %d", handle))
	}
	return value
}

func uniffiDeleteGoHandle(handle uint64) {
	uniffiGoHandles.Delete(handle)
}

// {{ config|future_continuation_name }} is called by Rust, as the C function
// c_{{ config|future_continuation_name }}, when a future can make progress.
func {{ config|future_continuation_name }}(data c_uint64_t, pollResult c_int8_t) {
	waiter := uniffiGoHandleValue(uint64(data)).(chan int8)
	waiter <- int8(pollResult)
}

var c_{{ config|future_continuation_name }} uintptr

func uniffiRustCallAsync[E any, T any, F any](
	errConverter BufReader[E],
	completeFunc rustFutureCompleteFunc[F],
	liftFunc func(F) T,
	rustFuture c_uint64_t,
	pollFunc rustFuturePollFunc,
	freeFunc rustFutureFreeFunc,
) (T, E) {
	defer freeFunc(rustFuture)

	pollResult := int8(-1)
	waiter := make(chan int8, 1)

	chanHandle := uniffiNewGoHandle(waiter)
	defer uniffiDeleteGoHandle(chanHandle)

	for pollResult != uniffiRustFuturePollReady {
		pollFunc(
			rustFuture,
			c_UniffiRustFutureContinuationCallback(c_{{ config|future_continuation_name }}),
			c_uint64_t(chanHandle),
		)
		pollResult = <-waiter
	}

	var goValue T
	ffiValue, err := rustCallWithError(errConverter, func(status *c_RustCallStatus) F {
		return completeFunc(rustFuture, status)
	})
	if value := reflect.ValueOf(err); value.IsValid() && !value.IsZero() {
		return goValue, err
	}
	return liftFunc(ffiValue), err
}

// {{ config|free_gorutine_callback }} is called by Rust, as the C function
// c_{{ config|free_gorutine_callback }}, when it drops a future of a Go
// callback.
func {{ config|free_gorutine_callback }}(data c_uint64_t) {
	handle := uint64(data)
	defer uniffiDeleteGoHandle(handle)

	guard := uniffiGoHandleValue(handle).(chan struct{})
	guard <- struct{}{}
}

var c_{{ config|free_gorutine_callback }} uintptr
