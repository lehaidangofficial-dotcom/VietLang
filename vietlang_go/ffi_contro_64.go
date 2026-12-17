//go:build (windows || linux || darwin) && (amd64 || arm64 || loong64 || mips64 || mips64le || ppc64 || ppc64le || riscv64 || s390x)

package main

import "unsafe"

// Trên máy 64 bit, uintptr rộng đúng 8 byte (dòng dưới không biên dịch được nếu khác).
var _ [unsafe.Sizeof(uintptr(0)) - 8]struct{}
var _ [8 - unsafe.Sizeof(uintptr(0))]struct{}

// soThanhConTro đổi số nguyên thành địa chỉ trên máy 64 bit: mọi số đều vừa,
// nên giữ nguyên từng bit.
func soThanhConTro(n uint64) (uintptr, bool) { return *(*uintptr)(unsafe.Pointer(&n)), true }
