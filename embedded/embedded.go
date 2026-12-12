// Package embedded carries a zstd-compressed Wasmer C API shared library for
// the target platform so the wasmer bindings work without a system install.
//
// Build with the `wasmer_noembed` tag to leave the library out of the binary;
// the bindings then have to be pointed at a library on disk instead.
package embedded

// Version is the Wasmer release the embedded libraries were taken from.
const Version = "v7.6.0"

// Digest returns a short hex prefix of the SHA-256 of the compressed library,
// precomputed by `go run ./gen update` so it doesn't have to be hashed at
// startup.
func Digest() string {
	return digest
}

// Omitted reports whether the library was left out of the build with the
// `wasmer_noembed` tag, as opposed to there being none for the platform.
func Omitted() bool {
	return omitted
}

// Compressed returns the zstd-compressed shared library, or nil when none is
// embedded for this platform.
func Compressed() []byte {
	return compressed
}
