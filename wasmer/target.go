package wasmer

import "runtime"

// Target represents a triple + CPU features pairs.
type Target struct {
	_inner *wasmer_target_t
}

func newTarget(target *wasmer_target_t) *Target {
	self := &Target{
		_inner: target,
	}

	runtime.SetFinalizer(self, func(self *Target) {
		wasmer_target_delete(self.inner())
	})

	return self
}

// NewTarget creates a new target.
//
//	triple, err := NewTriple("aarch64-unknown-linux-gnu")
//	cpuFeatures := NewCpuFeatures()
//	target := NewTarget(triple, cpuFeatures)
func NewTarget(triple *Triple, cpuFeatures *CpuFeatures) *Target {
	mustLoad()

	return newTarget(wasmer_target_new(triple.take(), cpuFeatures.take()))
}

func (self *Target) inner() *wasmer_target_t {
	return self._inner
}

// take transfers the ownership of the C target to the caller: C functions
// that take a target free it. A target can only be used once.
func (self *Target) take() *wasmer_target_t {
	if self._inner == nil {
		panic("wasmer: the target was already used")
	}
	runtime.SetFinalizer(self, nil)
	inner := self._inner
	self._inner = nil

	return inner
}

// Triple with historically such things had three fields, though they have
// added additional fields over time.
type Triple struct {
	_inner *wasmer_triple_t
}

func newTriple(triple *wasmer_triple_t) *Triple {
	self := &Triple{
		_inner: triple,
	}

	runtime.SetFinalizer(self, func(self *Triple) {
		wasmer_triple_delete(self.inner())
	})

	return self
}

// NewTriple creates a new triple, otherwise it returns an error
// specifying why the provided triple isn't valid.
//
//	triple, err := NewTriple("aarch64-unknown-linux-gnu")
func NewTriple(triple string) (*Triple, error) {
	mustLoad()

	cTripleName := newName(triple)
	defer wasm_name_delete(&cTripleName)

	var cTriple *wasmer_triple_t

	err := maybeNewErrorFromWasmer(func() bool {
		cTriple = wasmer_triple_new(&cTripleName)

		return cTriple == nil
	})
	if err != nil {
		return nil, err
	}

	return newTriple(cTriple), nil
}

// NewTripleFromHost creates a new triple from the current host.
func NewTripleFromHost() *Triple {
	mustLoad()

	return newTriple(wasmer_triple_new_from_host())
}

func (self *Triple) inner() *wasmer_triple_t {
	return self._inner
}

// take transfers the ownership of the C triple to the caller. A triple can
// only be used for one target.
func (self *Triple) take() *wasmer_triple_t {
	if self._inner == nil {
		panic("wasmer: the triple was already used")
	}
	runtime.SetFinalizer(self, nil)
	inner := self._inner
	self._inner = nil

	return inner
}

// CpuFeatures holds a set of CPU features. They are identified by
// their stringified names. The reference is the GCC options:
//
// • https://gcc.gnu.org/onlinedocs/gcc/x86-Options.html,
//
// • https://gcc.gnu.org/onlinedocs/gcc/ARM-Options.html,
//
// • https://gcc.gnu.org/onlinedocs/gcc/AArch64-Options.html.
//
// At the time of writing this documentation (it might be outdated in
// the future), the supported featurse are the following:
//
// • sse2,
//
// • sse3,
//
// • ssse3,
//
// • sse4.1,
//
// • sse4.2,
//
// • popcnt,
//
// • avx,
//
// • bmi,
//
// • bmi2,
//
// • avx2,
//
// • avx512dq,
//
// • avx512vl,
//
// • lzcnt.
type CpuFeatures struct {
	_inner *wasmer_cpu_features_t
}

func newCpuFeatures(cpu_features *wasmer_cpu_features_t) *CpuFeatures {
	self := &CpuFeatures{
		_inner: cpu_features,
	}

	runtime.SetFinalizer(self, func(self *CpuFeatures) {
		wasmer_cpu_features_delete(self.inner())
	})

	return self
}

// NewCpuFeatures creates a new CpuFeatures, which is a set of CPU
// features.
func NewCpuFeatures() *CpuFeatures {
	mustLoad()

	return newCpuFeatures(wasmer_cpu_features_new())
}

// Add adds a new CPU feature to the existing set.
func (self *CpuFeatures) Add(feature string) error {
	cFeature := newName(feature)
	defer wasm_name_delete(&cFeature)

	err := maybeNewErrorFromWasmer(func() bool {
		return !wasmer_cpu_features_add(self.inner(), &cFeature)
	})
	if err != nil {
		return err
	}

	return nil
}

func (self *CpuFeatures) inner() *wasmer_cpu_features_t {
	return self._inner
}

// take transfers the ownership of the C CPU features to the caller. CPU
// features can only be used for one target.
func (self *CpuFeatures) take() *wasmer_cpu_features_t {
	if self._inner == nil {
		panic("wasmer: the CPU features were already used")
	}
	runtime.SetFinalizer(self, nil)
	inner := self._inner
	self._inner = nil

	return inner
}
