# wasmer-pure-go

A fork of [wasmer-go](https://github.com/wasmerio/wasmer-go), which has not been maintained
since 2023, that:

- runs on **Wasmer 7.6.0** instead of Wasmer 2.0.0-rc2, and
- calls the Wasmer C API through [purego](https://github.com/ebitengine/purego) instead of
  cgo, so it builds with `CGO_ENABLED=0` and cross-compiles without a C toolchain.

The API is that of wasmer-go, with a few [differences](#differences-from-wasmer-go). To move
from wasmer-go, change the import path:

```diff
-import "github.com/wasmerio/wasmer-go/wasmer"
+import "github.com/ironpark/wasmer-pure-go/wasmer"
```

```sh
go get github.com/ironpark/wasmer-pure-go
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/ironpark/wasmer-pure-go/wasmer"
)

func main() {
	// Optional: report why the Wasmer library can't be loaded, instead of
	// panicking in the first constructor that needs it.
	if err := wasmer.LoadError(); err != nil {
		log.Fatal(err)
	}

	store := wasmer.NewStore(wasmer.NewEngine())
	module, err := wasmer.NewModule(store, []byte(`
		(module
		  (func (export "sum") (param i32 i32) (result i32)
		    local.get 0
		    local.get 1
		    i32.add))`))
	if err != nil {
		log.Fatal(err)
	}

	instance, err := wasmer.NewInstance(module, wasmer.NewImportObject())
	if err != nil {
		log.Fatal(err)
	}

	sum, err := instance.Exports.GetFunction("sum")
	if err != nil {
		log.Fatal(err)
	}
	result, err := sum(5, 37)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result) // 42
}
```

See the [package documentation](https://pkg.go.dev/github.com/ironpark/wasmer-pure-go/wasmer)
and the [examples](examples), including [WASI](examples/wasi).

## The Wasmer library

### Embedded (default)

The Wasmer C API shared library of the
[Wasmer 7.6.0 release](https://github.com/wasmerio/wasmer/releases/tag/v7.6.0) is embedded,
zstd-compressed, for these platforms:

| | amd64 | arm64 |
|---|---|---|
| darwin | | ✓ |
| linux (glibc) | ✓ | ✓ |
| windows | ✓ (V8) | |

Wasmer no longer publishes a library for Intel Macs: there, use a library of your own, as
below.

#### Windows

Since Wasmer 7.3 Wasmer's compilers (Cranelift, Singlepass, LLVM) don't support Windows, and
Wasmer releases only headless Windows libraries, which run precompiled modules but cannot
compile. The windows/amd64 library embedded here is built instead with Wasmer's **V8** backend
by [`.github/workflows/libraries.yml`](.github/workflows/libraries.yml) and published as the
[`lib-wasmer-v7.6.0`](https://github.com/ironpark/wasmer-pure-go/releases/tag/lib-wasmer-v7.6.0)
release. Compared with the other platforms:

- There is no metering middleware (`IsMeteringAvailable` reports false, and
  `PushMeteringMiddleware` panics) and no `Config.CanonicalizeNaNs`.
- A V8 store may only be used from the OS thread that created it, so the package calls Wasmer
  on one OS thread of its own: calls from other goroutines wait for it. Use of Wasmer is
  therefore serialized across goroutines, and a host function must not wait on another
  goroutine that uses Wasmer.
- Trap messages are worded by V8: `divide by zero` rather than `integer divide by zero`.

On first use the library is extracted to `<user cache dir>/wasmer-pure-go/<version>-<digest>/`
(see [`os.UserCacheDir`](https://pkg.go.dev/os#UserCacheDir); the system temp directory if
that isn't writable) and reused from there by later runs. Extraction is atomic, so concurrent
processes are safe. `wasmer.LibraryPath()` returns the path that was loaded.

Only the library for the target platform is embedded, which adds about 11MB to a binary (18MB on Windows).

### Without the embedded library

To ship the library separately, use a system install or a build of your own, or run on a
platform with no embedded library, point the package at a library on disk with
`wasmer.SetLibraryPath` or the `WASMER_PURE_GO_LIB` environment variable
(`wasmer.LibraryPathEnv`). When either is set, the embedded library is not used;
`SetLibraryPath` takes precedence over the environment. The package builds for darwin, linux
and windows on amd64 and arm64.

1. Get the library: download the archive for your platform from the
   [Wasmer release](https://github.com/wasmerio/wasmer/releases/tag/v7.6.0) that matches
   `embedded.Version`, such as `wasmer-linux-amd64.tar.gz`, and take `libwasmer.so`,
   `libwasmer.dylib` or `wasmer.dll` from its `lib` directory; or build it from the Wasmer
   repository with `make build-capi`. The version must match: a library from another release
   fails to load or misbehaves.
2. Build with the `wasmer_noembed` tag to leave the embedded library out of the binary:

   ```sh
   go build -tags wasmer_noembed ./...
   ```

3. Point the package at the library before using it, either in the environment:

   ```sh
   WASMER_PURE_GO_LIB=/opt/wasmer/lib/libwasmer.so ./app
   ```

   or from the program:

   ```go
   if err := wasmer.SetLibraryPath("/opt/wasmer/lib/libwasmer.so"); err != nil {
   	log.Fatal(err)
   }
   if err := wasmer.LoadError(); err != nil {
   	log.Fatal(err)
   }
   ```

## Differences from wasmer-go

- **Loading.** `LoadError`, `LibraryPath`, `SetLibraryPath`, `ErrLibraryLoaded` and
  `LibraryPathEnv` are new. Constructors load the library on first use and panic if it can't
  be loaded; call `LoadError` first to handle that error.
- **Engines.** Wasmer has a single engine now, `UNIVERSAL` (`JIT`). The Dylib engine is gone:
  `DYLIB`, `NATIVE`, `Config.UseDylibEngine`, `UseNativeEngine`, `NewDylibEngine` and
  `NewNativeEngine` are removed.
- **Compilers.** The embedded libraries have Cranelift (the default) and Singlepass, not LLVM:
  check with `IsCompilerAvailable`. `HEADLESS` and `Config.UseBackend` are new.
- **WASI.** Wasmer creates a WASI environment for a store, so `WasiEnvironment` creates its
  environment in the first `GenerateImportObject` call, and must be used with that store only.
  Wasmer's own capture of stdout and stderr loses the output
  ([wasmerio/wasmer#4524](https://github.com/wasmerio/wasmer/issues/4524)), so `CaptureStdout`
  and `CaptureStderr` capture writes to them in the package instead; `ReadStdout` and
  `ReadStderr` work as before.
- **Wasm features.** The text format no longer accepts `anyfunc`: write `funcref`. `ExternRef`
  is new, an alias of `AnyRef`, which is now `externref`.
- **Additions.** `Features` and `Config.UseFeatures` to enable or disable proposals (SIMD,
  threads, exceptions, tail calls, multi-memory and others), and `Config.CanonicalizeNaNs`.
- **Metering.** `PushMeteringMiddlewarePtr` takes a C function pointer
  `uint64_t (*)(enum wasmer_parser_operator_t)`. Make one with `purego.NewCallback`.
- **Fixes.**
  - `NewTriple` returned nil for every triple.
  - `Target`, `Triple` and `CpuFeatures` were freed twice once given to a config.
  - `NewGlobalType` and `NewTableType` left their `ValueType` to be freed twice.
  - A host function could be freed while an instance still called it, when the Go `Function`
    was collected.

## Calls from wasm into Go

Host functions are purego callbacks. Released purego makes them through reflection, after
taking a process-wide lock. So the package uses its own copy of purego, in
[internal/purego](internal/purego), patched with
[ebitengine/purego#562](https://github.com/ebitengine/purego/pull/562), which calls callbacks
whose arguments and result are all `uintptr`, the shape of every callback of this package,
without reflection or locks.

The copy has only purego's calls and callbacks, under names of its own. It depends on
`github.com/ebitengine/purego` for the rest, which there must be one of in a program: setting
up the runtime for C calls without cgo, and `dlopen`. So a program can use this package
together with purego, or with other packages built on it, such as
[wasmtime-pure-go](https://github.com/ironpark/wasmtime-pure-go).

## Development

Test with and without cgo:

```sh
go test -race ./... && CGO_ENABLED=0 go test ./...
```

CI tests on Linux. Test on macOS locally.

The purego bindings are generated from the Wasmer C API headers pinned in
[gen/include](gen/include). `go generate ./wasmer` (or `go run ./gen`) regenerates, in
[wasmer](wasmer):

- `ffi_bindings.go`: the C functions the package calls.
- `ffi_consts.go`: the C constants it uses.
- `ffi_opcodes.go`: the `Opcode` constants, from `enum wasmer_parser_operator_t`.
- `ffi_layout.go`: compile-time checks that every Go mirror of a C struct in `ffi.go` has the
  size, alignment and field offsets of the C struct on every supported platform, so a layout
  change fails the build instead of corrupting memory.

To move to another Wasmer release:

```sh
go run ./gen update v7.7.0
git diff gen/include   # review the C API changes
go test ./...
```

This downloads the release's archives, replaces the embedded libraries and the headers, bumps
`embedded.Version` and regenerates the bindings. Generating requires `clang`; updating also
requires `zstd`.

To move the copy of purego in [internal/purego](internal/purego) to another purego commit or
tag, run `go run ./gen purego <ref>`; see its [README](internal/purego/README.md).

## License

- wasmer-go and this fork - MIT ([LICENSE](LICENSE))
- purego - Apache-2.0 ([internal/purego/LICENSE](internal/purego/LICENSE))
- Wasmer shared libraries - MIT ([embedded/LICENSE-wasmer](embedded/LICENSE-wasmer))
