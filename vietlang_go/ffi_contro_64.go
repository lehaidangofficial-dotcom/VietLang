//go:build (windows || linux || darwin) && (amd64 || arm64 || loong64 || mips64 || mips64le || ppc64 || ppc64le || riscv64 || s390x)

package main

// soThanhConTro đổi số nguyên thành địa chỉ trên máy 64 bit: mọi số đều vừa.
func soThanhConTro(n uint64) (uintptr, bool) { return uintptr(n), true }
