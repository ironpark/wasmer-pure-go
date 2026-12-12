// The Wasmer SDK library exists for darwin and linux only.

//go:build darwin || linux

package wasmer_sdk_uniffi

import (
	"os"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego"
)

func load(t *testing.T) {
	t.Helper()
	path := os.Getenv("WASMER_SDK_LIB")
	if path == "" {
		t.Skip("WASMER_SDK_LIB is not set")
	}
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	if err := UniffiInit(func(name string) (uintptr, error) { return purego.Dlsym(handle, name) }); err != nil {
		t.Fatal(err)
	}
}

type observer struct{ calls atomic.Int32 }

func (o *observer) OnProgress(p PackageLoadProgress) {
	if o.calls.Add(1) <= 3 {
		println("progress:", p.Phase, len(p.Packages), p.Download.DownloadedBytes)
	}
}

func TestPoC(t *testing.T) {
	load(t)

	// Sync.
	NewPackageLoadCancellation().Cancel()

	cache := t.TempDir()
	core, err := NewWasmerCore(ClientOptions{CacheRoot: &cache})
	if err != nil {
		t.Fatal(err)
	}
	defer core.Close()

	// Async, with a Go callback that takes a RustBuffer by value.
	obs := &observer{}
	var o PackageLoadObserver = obs
	pkgs, err := core.LoadPackages([]PackageLoadSource{PackageLoadSourceRegistry{Specifier: "sharrattj/coreutils"}}, &o, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("loaded %s, commands %v, progress calls %d", pkgs[0].Id(), pkgs[0].Commands()[:3], obs.calls.Load())

	sandbox, err := core.CreateSandbox(pkgs, map[string][]byte{"/workspace/hello.txt": []byte("hi from Go\n")}, nil, NetworkModeDisabled)
	if err != nil {
		t.Fatal(err)
	}
	defer sandbox.Close()

	out, err := sandbox.CommandName("cat", []string{"/workspace/hello.txt"}, nil, nil).Run(RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("exit %d stdout %q stderr %q", out.ExitCode, out.Stdout, out.Stderr)
	if string(out.Stdout) != "hi from Go\n" {
		t.Fatalf("stdout = %q", out.Stdout)
	}
}
