package wasmer

// Features are the WebAssembly proposals modules may use, for
// Config.UseFeatures. Those not set keep Wasmer's defaults.
//
//	features := NewFeatures().SIMD(true).Threads(true)
type Features struct {
	set []featureSetting
}

type featureSetting struct {
	apply  func(*wasmer_features_t, bool) bool
	enable bool
}

// NewFeatures returns features with Wasmer's defaults.
func NewFeatures() *Features {
	return &Features{}
}

func (self *Features) with(apply func(*wasmer_features_t, bool) bool, enable bool) *Features {
	self.set = append(self.set, featureSetting{apply, enable})

	return self
}

// new returns a new wasmer_features_t, owned by the caller, with the
// features set.
func (self *Features) new() *wasmer_features_t {
	mustLoad()

	features := wasmer_features_new()
	for _, s := range self.set {
		s.apply(features, s.enable)
	}

	return features
}

// BulkMemory sets the bulk memory operations proposal.
func (self *Features) BulkMemory(enable bool) *Features {
	return self.with(wasmer_features_bulk_memory, enable)
}

// Exceptions sets the exception handling proposal.
func (self *Features) Exceptions(enable bool) *Features {
	return self.with(wasmer_features_exceptions, enable)
}

// ExtendedConst sets the extended constant expressions proposal.
func (self *Features) ExtendedConst(enable bool) *Features {
	return self.with(wasmer_features_extended_const, enable)
}

// ModuleLinking sets the module linking proposal.
func (self *Features) ModuleLinking(enable bool) *Features {
	return self.with(wasmer_features_module_linking, enable)
}

// MultiMemory sets the multi-memory proposal.
func (self *Features) MultiMemory(enable bool) *Features {
	return self.with(wasmer_features_multi_memory, enable)
}

// MultiValue sets the multi-value proposal.
func (self *Features) MultiValue(enable bool) *Features {
	return self.with(wasmer_features_multi_value, enable)
}

// ReferenceTypes sets the reference types proposal.
func (self *Features) ReferenceTypes(enable bool) *Features {
	return self.with(wasmer_features_reference_types, enable)
}

// RelaxedSIMD sets the relaxed SIMD proposal.
func (self *Features) RelaxedSIMD(enable bool) *Features {
	return self.with(wasmer_features_relaxed_simd, enable)
}

// SIMD sets the fixed-width SIMD proposal.
func (self *Features) SIMD(enable bool) *Features {
	return self.with(wasmer_features_simd, enable)
}

// TailCall sets the tail call proposal.
func (self *Features) TailCall(enable bool) *Features {
	return self.with(wasmer_features_tail_call, enable)
}

// Threads sets the threads proposal.
func (self *Features) Threads(enable bool) *Features {
	return self.with(wasmer_features_threads, enable)
}

// WideArithmetic sets the wide arithmetic proposal.
func (self *Features) WideArithmetic(enable bool) *Features {
	return self.with(wasmer_features_wide_arithmetic, enable)
}
