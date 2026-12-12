package main

// The package the generator writes bindings for, relative to the module root,
// and the header that includes the whole C API.
const (
	pkgName     = "wasmer"
	entryHeader = "wasmer.h"
)

// platform is a platform the Wasmer shared library is embedded for.
type platform struct {
	release string // target in the names of Wasmer's release archives
	goos    string
	goarch  string
	lib     string // file name of the shared library
}

func (p platform) name() string { return p.goos + "_" + p.goarch }

// Wasmer publishes no darwin/amd64 or windows/arm64 build, and its windows
// builds have only the headless library, which can't compile wasm.
var platforms = []platform{
	{"darwin-arm64", "darwin", "arm64", "libwasmer.dylib"},
	{"linux-aarch64", "linux", "arm64", "libwasmer.so"},
	{"linux-amd64", "linux", "amd64", "libwasmer.so"},
}

// layoutTargets are the clang targets C layouts and constants are evaluated
// for: those of platforms, and the other platforms the package builds for,
// with a library loaded from disk.
var layoutTargets = []string{
	"aarch64-apple-macos", "x86_64-apple-macos",
	"aarch64-unknown-linux-gnu", "x86_64-unknown-linux-gnu",
	"x86_64-pc-windows-msvc", "aarch64-pc-windows-msvc",
}

// headersFrom is the platform whose archive the C headers are taken from.
// They are identical in every archive.
const headersFrom = "linux_amd64"
