//go:build windows

package main

import (
	"strings"
	"syscall"
)

func ffiMo(name string) (uintptr, error) {
	switch boDau(strings.ToLower(name)) {
	case "c", "m", "libc", "libm":
		name = "msvcrt.dll"
	}
	h, err := syscall.LoadLibrary(name)
	if err != nil && !strings.Contains(name, ".") {
		if h2, err2 := syscall.LoadLibrary(name + ".dll"); err2 == nil {
			return uintptr(h2), nil
		}
	}
	return uintptr(h), err
}

func ffiTim(h uintptr, name string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(h), name)
}

func ffiGoiThuong(p uintptr, args []uintptr) uintptr {
	r, _, _ := syscall.SyscallN(p, args...)
	return r
}

var procGetLastError = syscall.NewLazyDLL("kernel32.dll").NewProc("GetLastError")

func ffiLoiHeThong(it *Interp) Value {
	r, _, _ := syscall.SyscallN(procGetLastError.Addr())
	return int64(r)
}
