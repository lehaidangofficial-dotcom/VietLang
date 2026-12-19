//go:build amd64 && windows

package main

import (
	"syscall"
	"unsafe"
)

const jitThanhCtx = rCX // Windows x64: đối số đầu tiên nằm trong rcx

var (
	jitK32             = syscall.NewLazyDLL("kernel32.dll")
	procVirtualAlloc   = jitK32.NewProc("VirtualAlloc")
	procVirtualProtect = jitK32.NewProc("VirtualProtect")
	procVirtualFree    = jitK32.NewProc("VirtualFree")
)

// jitCapVung: cấp vùng nhớ đọc/ghi ngoài bộ nhớ của Go (không bị dời, không bị thu gom).
func jitCapVung(n int) []byte {
	const memCommitReserve, pageReadWrite = 0x3000, 0x04
	p, _, _ := procVirtualAlloc.Call(0, uintptr(n), memCommitReserve, pageReadWrite)
	if p == 0 {
		return nil
	}
	// đổi số nguyên thành con trỏ (vùng nhớ của hệ điều hành, Go không quản lý)
	return unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), n)
}

// jitBoVung: trả vùng nhớ cấp bằng jitCapVung cho hệ điều hành.
func jitBoVung(b []byte) {
	const memRelease = 0x8000
	procVirtualFree.Call(uintptr(unsafe.Pointer(&b[0])), 0, memRelease)
}

func jitTaoMa(ma []byte) *jitMa {
	b := jitCapVung(len(ma))
	if b == nil {
		return nil
	}
	copy(b, ma)
	const pageExecuteRead = 0x20
	var cu uint32
	r, _, _ := procVirtualProtect.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), pageExecuteRead, uintptr(unsafe.Pointer(&cu)))
	if r == 0 {
		return nil
	}
	return &jitMa{b: b, dau: uintptr(unsafe.Pointer(&b[0]))}
}
