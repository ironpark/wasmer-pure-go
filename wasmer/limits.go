package wasmer

import "runtime"

// LimitMaxUnbound returns the value used to represent an unbound
// limit, i.e. when a limit only has a min but not a max. See Limit.
func LimitMaxUnbound() uint32 {
	return 0xffffffff // wasm_limits_max_default
}

// Limits classify the size range of resizeable storage associated
// with memory types and table types.
//
// # See also
//
// Specification: https://webassembly.github.io/spec/core/syntax/types.html#limits
type Limits struct {
	_inner wasm_limits_t
}

func newLimits(pointer *wasm_limits_t, ownedBy interface{}) *Limits {
	limits, err := NewLimits(uint32(pointer.min), uint32(pointer.max))
	if err != nil {
		return nil
	}

	if ownedBy != nil {
		runtime.KeepAlive(ownedBy)
	}

	return limits
}

// NewLimits instantiates a new Limits which describes the Memory used.
// The minimum and maximum parameters are "number of memory pages".
//
// ️Note: Each page is 64 KiB in size.
//
// Note: You cannot Memory.Grow the Memory beyond the maximum defined here.
func NewLimits(minimum uint32, maximum uint32) (*Limits, error) {
	mustLoad()

	if minimum > maximum {
		return nil, newErrorWith("The minimum limit is greater than the maximum one")
	}

	return &Limits{
		_inner: wasm_limits_t{
			min: uint32(minimum),
			max: uint32(maximum),
		},
	}, nil
}

func (self *Limits) inner() *wasm_limits_t {
	return &self._inner
}

// Minimum returns the minimum size of the Memory allocated in "number of pages".
//
// Note:️ Each page is 64 KiB in size.
func (self *Limits) Minimum() uint32 {
	return uint32(self.inner().min)
}

// Maximum returns the maximum size of the Memory allocated in "number of pages".
//
// Each page is 64 KiB in size.
//
// Note: You cannot Memory.Grow beyond this defined maximum size.
func (self *Limits) Maximum() uint32 {
	return uint32(self.inner().max)
}
