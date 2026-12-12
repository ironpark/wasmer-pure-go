//go:build wasmer_noembed || !((darwin && arm64) || (linux && (amd64 || arm64)) || (windows && amd64))

package embedded

var compressed []byte

const digest = ""

// Name is empty when no Wasmer shared library is embedded for this platform.
const Name = ""
