//go:build (windows || linux || darwin) && !(amd64 || arm64 || loong64 || mips64 || mips64le || ppc64 || ppc64le || riscv64 || s390x)

package main

import "math"

// soThanhConTro đổi số nguyên thành địa chỉ trên máy 32 bit: số quá lớn thì báo không vừa.
func soThanhConTro(n uint64) (uintptr, bool) {
	if n > math.MaxUint32 {
		return 0, false
	}
	return uintptr(uint32(n)), true
}
