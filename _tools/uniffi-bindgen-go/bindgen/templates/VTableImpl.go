{% if self.include_once_check("VTableRuntime.go") %}{% include "VTableRuntime.go" %}{% endif %}
{{- self.add_import("sync") }}

{%- for (ffi_callback, meth) in vtable_methods.iter() %}

{% let callback_name = ffi_callback|cgo_callback_fn_name(module_path) -%}

// {{ callback_name }} is called by Rust, as the C function c_{{ callback_name }}.
func {{ callback_name }}(
	    {%- for arg in ffi_callback.arguments() -%}
	    {{- arg.name().borrow()|var_name }} {{ arg.type_().borrow()|ffi_type_name_cgo_safe }},
	    {%- endfor -%}
	    {%- if ffi_callback.has_rust_call_status_arg() -%}
	    callStatus *c_RustCallStatus,
	    {%- endif -%}	
	) {
	handle := uint64(uniffiHandle)
	uniffiObj, ok := {{ ffi_converter_instance }}.handleMap.tryGet(handle)
	if !ok {
		panic(fmt.Errorf("no callback in handle map: %d", handle))
	}
	
	{% if meth.is_async() %}
	{%- let result_struct = meth.foreign_future_ffi_result_struct().name()|ffi_struct_name %}
	result := make(chan c_{{ result_struct }}, 1)
	cancel := make(chan struct{}, 1)
	guardHandle := uniffiNewGoHandle(cancel)
	*uniffiOutDroppedCallback = c_UniffiForeignFutureDroppedCallbackStruct {
		handle: c_uint64_t(guardHandle),
		free: c_UniffiForeignFutureDroppedCallback(c_{{ config|free_gorutine_callback }}),
	}
	
	// Wait for compleation or cancel
	go func() {
		select {
			case <-cancel:
			case res := <-result:
				{{ ffi_callback|find_ffi_callback_helper -}}
					(uniffiFutureCallback, uniffiCallbackData, res)
		}
	}()

	// Eval callback asynchroniously
	go func() {
        asyncResult := &c_{{ result_struct }}{};
    	{%- if meth.return_type().is_some() %}
    	uniffiOutReturn := &asyncResult.returnValue
    	{%- endif %}
    	{%- if meth.throws_type().is_some() %}
    	callStatus := &asyncResult.callStatus
    	{%- endif %}
    	defer func() {
    		result <- *asyncResult
    	}()
	{% endif %}

	{% call go::func_return_vars(meth, suffix = ":=") %}
    uniffiObj.{{ meth.name()|fn_name }}(
        {%- for arg in meth.arguments() %}
        {%- let var = arg.name()|var_name %}
        {{ arg|lift_fn(ci) }}({% call go::remap_ffi_val(arg.as_type(), var) %}),
        {%- endfor %}
    )
	
    {% if let Some(error_type) = meth.throws_type() -%}
	{{- self.add_import("errors") }}
	if err != nil {
		var actualError {{ error_type|type_name(ci) }}
		if errors.As(err, &actualError) {
			*callStatus = c_RustCallStatus {
				code: c_int8_t(uniffiCallbackResultError),
				errorBuf: {{ error_type|lower_fn(ci) }}(actualError),
			}
		} else {
			*callStatus = c_RustCallStatus {
				code: c_int8_t(uniffiCallbackUnexpectedResultError),
			}
		}
		return
	}
    {%- endif %}


	{% if let Some(return_type) = meth.return_type() -%}
	*uniffiOutReturn = {{ return_type|lower_fn(ci) }}(res)
	{%- endif %}

	{%- if meth.is_async() %}
	}()
	{%- endif %}
}

{% endfor %}

{%- let free_callback = self::oracle().cgo_vtable_free_fn_name(name, module_path) %}
{%- let free_type = "CallbackInterfaceFree"|ffi_callback_name %}
{%- let clone_callback = self::oracle().cgo_vtable_clone_fn_name(name, module_path) %}
{%- let clone_type = "CallbackInterfaceClone"|ffi_callback_name %}

{%- let vtable_name = vtable|cgo_ffi_type -%}
{%- let vtable_name = format!("{vtable_name}INSTANCE") -%}

// {{ vtable_name }} is the vtable Rust calls the Go implementations through. Rust
// keeps a pointer to it: it must not move or be collected.
var {{ vtable_name }} {{ vtable|ffi_type_name_cgo_safe }}

// {{ free_callback }} is called by Rust, as the C function c_{{ free_callback }}.
func {{ free_callback }}(handle c_uint64_t) {
	{{ ffi_converter_instance }}.handleMap.remove(uint64(handle))
}

// {{ clone_callback }} is called by Rust, as the C function c_{{ clone_callback }}.
func {{ clone_callback }}(handle c_uint64_t) c_uint64_t {
	val, ok := {{ ffi_converter_instance }}.handleMap.tryGet(uint64(handle))
	if !ok {
		panic(fmt.Errorf("no callback in handle map: %d", handle))
	}
	return c_uint64_t({{ ffi_converter_instance }}.handleMap.insert(val))
}

// register gives Rust the vtable. It runs in UniffiInit, once the C functions
// of the callbacks exist.
func (c {{ ffi_converter_name }}) register() {
	{{ vtable_name }} = {{ vtable|ffi_type_name_cgo_safe }} {
		uniffiFree: (c_{{ free_type }})(c_{{ free_callback }}),
		uniffiClone: (c_{{ clone_type }})(c_{{ clone_callback }}),
		{%- for (ffi_callback, meth) in vtable_methods.iter() %}
		{% let callback_name = ffi_callback|cgo_callback_fn_name(module_path) -%}
		{% let callback_type = ffi_callback.name()|ffi_callback_name -%}
		{{ meth.name()|var_name }}: (c_{{ callback_type }})(c_{{ callback_name }}),
		{%- endfor %}
	}
	c_{{ ffi_init_callback.name() }}(&{{ vtable_name }})
}

