//go:build amd64 && linux

package main

import (
	"syscall"
	"unsafe"
)

const jitThanhCtx = rDI // System V: đối số đầu tiên nằm trong rdi

// jitCapVung: cấp vùng nhớ đọc/ghi ngoài bộ nhớ của Go (không bị dời, không bị thu gom).
func jitCapVung(n int) []byte {
	b, err := syscall.Mmap(-1, 0, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return nil
	}
	return b
}

// jitBoVung: trả vùng nhớ cấp bằng jitCapVung cho hệ điều hành.
func jitBoVung(b []byte) {
	syscall.Munmap(b)
}

// jitTaoMa: chép mã vào vùng nhớ mới rồi chuyển vùng đó sang chỉ đọc + chạy được.
func jitTaoMa(ma []byte) *jitMa {
	b := jitCapVung(len(ma))
	if b == nil {
		return nil
	}
	copy(b, ma)
	if syscall.Mprotect(b, syscall.PROT_READ|syscall.PROT_EXEC) != nil {
		return nil
	}
	return &jitMa{b: b, dau: uintptr(unsafe.Pointer(&b[0]))}
}
