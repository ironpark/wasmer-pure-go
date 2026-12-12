package wasmer

import "syscall"

func currentThreadIDLinux() uint64 { return uint64(syscall.Gettid()) }

var currentThreadID = currentThreadIDLinux
