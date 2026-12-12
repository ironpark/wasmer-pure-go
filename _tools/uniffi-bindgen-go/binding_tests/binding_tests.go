/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

// binding_tests package must be defined and all the files inside the directory must be in the same
// go package
package binding_tests

import (
	"fmt"
	"os"

	"github.com/NordSecurity/uniffi-bindgen-go/binding_tests/generated/all"
	"github.com/ebitengine/purego"
)

// initGenerated binds the generated packages to the fixtures library at
// $UNIFFI_FIXTURES_LIB.
func initGenerated() error {
	path := os.Getenv("UNIFFI_FIXTURES_LIB")
	if path == "" {
		return fmt.Errorf("UNIFFI_FIXTURES_LIB is not set: run test_bindings.sh")
	}
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	return all.Init(func(name string) (uintptr, error) {
		return purego.Dlsym(handle, name)
	})
}
