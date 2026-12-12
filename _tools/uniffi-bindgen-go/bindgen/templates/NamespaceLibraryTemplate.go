var (
	uniffiInitOnce sync.Once
	uniffiInitErr  error
)

// UniffiInit binds the package to the Rust library it was generated for, and
// checks that the library matches. lookup returns the address of a symbol of
// the library, as purego.Dlsym does. Call UniffiInit before anything else in
// the package; later calls return the result of the first one.
func UniffiInit(lookup func(name string) (uintptr, error)) error {
	uniffiInitOnce.Do(func() {
		uniffiInitErr = uniffiInit(lookup)
	})
	return uniffiInitErr
}

func uniffiInit(lookup func(name string) (uintptr, error)) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("{{ ci.namespace() }}: %v", r)
		}
	}()

	if err := uniffiBindFunctions(lookup); err != nil {
		return fmt.Errorf("{{ ci.namespace() }}: %w", err)
	}
	uniffiNewCallbacks()

	{% let initialization_fns = self.initialization_fns() %}
	{%- for func in initialization_fns -%}
	{{ func }}()
	{% endfor -%}

	uniffiCheckChecksums()
	return nil
}

func uniffiCheckChecksums() {
	// Get the bindings contract version from our ComponentInterface
	bindingsContractVersion := {{ ci.uniffi_contract_version() }}
	// Get the scaffolding contract version by calling the into the dylib
	scaffoldingContractVersion := rustCall(func(_uniffiStatus *c_RustCallStatus) c_uint32_t {
		return c_{{ ci.ffi_uniffi_contract_version().name() }}()
	})
	if bindingsContractVersion != int(scaffoldingContractVersion) {
		// If this happens try cleaning and rebuilding your project
		panic("{{ ci.namespace() }}: UniFFI contract version mismatch")
	}
	
	{%- for (name, expected_checksum) in ci.iter_checksums() %}
	{
	checksum := rustCall(func(_uniffiStatus *c_RustCallStatus) c_uint16_t {
		return c_{{ name }}()
	})
	if checksum != {{ expected_checksum }} {
		// If this happens try cleaning and rebuilding your project
		panic("{{ ci.namespace() }}: {{ name }}: UniFFI API checksum mismatch")
	}
	}
	{%- endfor %}
}
