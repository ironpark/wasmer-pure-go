{#/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */#}

// The lowest level of the FFI: Go mirrors of the C types and functions of
// the Rust library, called through purego instead of cgo. A C type T is
// c_T, and a C function f is the function variable c_f, bound by UniffiInit.

type (
	c_int8_t   = int8
	c_uint8_t  = uint8
	c_int16_t  = int16
	c_uint16_t = uint16
	c_int32_t  = int32
	c_uint32_t = uint32
	c_int64_t  = int64
	c_uint64_t = uint64
	c_float    = float32
	c_double   = float64
	c_int      = int32
	c_uchar    = uint8
)

type c_RustBuffer struct {
	capacity uint64
	len      uint64
	data     *uint8
}

type c_ForeignBytes struct {
	len  int32
	data *uint8
}

type c_RustCallStatus struct {
	code     int8
	errorBuf c_RustBuffer
}

{%- for def in ci.ffi_definitions() %}
{%- match def %}
{%- when FfiDefinition::CallbackFunction(callback) %}
{%- let callback_type = callback.name()|ffi_callback_name %}

// c_{{ callback_type }} is a pointer to a C function.
type c_{{ callback_type }} = uintptr

// c_{{ callback.name()|ffi_callback_helper_name }} calls the C function cb.
func c_{{ callback.name()|ffi_callback_helper_name }}(cb c_{{ callback_type }}
	{%- for arg in callback.arguments() -%}
	, {{ arg.name()|var_name }} {{ arg.type_().borrow()|go_ffi_type }}
	{%- endfor -%}
	{%- if callback.has_rust_call_status_arg() %}, callStatus *c_RustCallStatus{% endif -%}
) {% match callback.return_type() %}{% when Some(return_type) %}{{ return_type|go_ffi_type }} {% when None %}{% endmatch %}{
	var fn func(
		{%- for arg in callback.arguments() -%}
		{{ arg.type_().borrow()|go_ffi_type }},
		{%- endfor -%}
		{%- if callback.has_rust_call_status_arg() %}*c_RustCallStatus{% endif -%}
	) {% match callback.return_type() %}{% when Some(return_type) %}{{ return_type|go_ffi_type }}{% when None %}{% endmatch %}
	purego.RegisterFunc(&fn, uintptr(cb))
	{% if callback.return_type().is_some() %}return {% endif %}fn(
		{%- for arg in callback.arguments() -%}
		{{ arg.name()|var_name }},
		{%- endfor -%}
		{%- if callback.has_rust_call_status_arg() %}callStatus{% endif -%}
	)
}
{%- when FfiDefinition::Struct(struct_) %}

type c_{{ struct_.name()|ffi_struct_name }} struct {
	{%- for field in struct_.fields() %}
	{{ field.name()|var_name }} {{ field.type_().borrow()|go_ffi_type }}
	{%- endfor %}
}
{%- when FfiDefinition::Function(func) %}

var c_{{ func.name() }} func(
	{%- for arg in func.arguments() -%}
	{{ arg.type_().borrow()|go_ffi_type }},
	{%- endfor -%}
	{%- if func.has_rust_call_status_arg() %}*c_RustCallStatus{% endif -%}
) {% match func.return_type() %}{% when Some(return_type) %}{{ return_type|go_ffi_type }}{% when None %}{% endmatch %}
{%- endmatch %}
{%- endfor %}

// The C functions that call the Go callbacks, made by UniffiInit.
var (
{%- for name in self.callback_fns() %}
	c_{{ name }} uintptr
{%- endfor %}
)

func uniffiBindFunctions(lookup func(name string) (uintptr, error)) error {
	for _, f := range []struct {
		fptr any
		name string
	}{
		{%- for def in ci.ffi_definitions() %}
		{%- if let FfiDefinition::Function(func) = def %}
		{&c_{{ func.name() }}, "{{ func.name() }}"},
		{%- endif %}
		{%- endfor %}
	} {
		addr, err := lookup(f.name)
		if err != nil {
			return err
		}
		if addr == 0 {
			return fmt.Errorf("symbol %s not found", f.name)
		}
		purego.RegisterFunc(f.fptr, addr)
	}
	return nil
}

func uniffiNewCallbacks() {
	{%- for name in self.callback_fns() %}
	c_{{ name }} = purego.NewCallback({{ name }})
	{%- endfor %}
	{%- if ci.has_async_fns() %}
	c_{{ config|future_continuation_name }} = purego.NewCallback({{ config|future_continuation_name }})
	c_{{ config|free_gorutine_callback }} = purego.NewCallback({{ config|free_gorutine_callback }})
	{%- endif %}
}
