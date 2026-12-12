package wasmer

import "syscall"

var getCurrentThreadId = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")

func currentThreadIDWindows() uint64 {
	id, _, _ := getCurrentThreadId.Call()
	return uint64(id)
}

var currentThreadID = currentThreadIDWindows
