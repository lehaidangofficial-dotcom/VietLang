//go:build linux || darwin

package main

import (
	"runtime"
	"strings"

	"github.com/ebitengine/purego"
)

// ffiMo nạp thư viện .so / .dylib. Tên ngắn như "m", "c", "sqlite3" được thử
// thành libm.so.6, libsqlite3.so, libsqlite3.dylib...
func ffiMo(name string) (uintptr, error) {
	var thu []string
	ngan := boDau(strings.ToLower(name))
	if ngan == "c" || ngan == "m" || ngan == "libc" || ngan == "libm" {
		if runtime.GOOS == "darwin" {
			thu = []string{"/usr/lib/libSystem.B.dylib"}
		} else {
			thu = []string{"lib" + strings.TrimPrefix(ngan, "lib") + ".so.6"}
		}
	}
	thu = append(thu, name)
	if !strings.Contains(name, "/") && !strings.Contains(name, ".") {
		goc := strings.TrimPrefix(name, "lib")
		if runtime.GOOS == "darwin" {
			thu = append(thu, "lib"+goc+".dylib", "/usr/local/lib/lib"+goc+".dylib", "/opt/homebrew/lib/lib"+goc+".dylib")
		} else {
			thu = append(thu, "lib"+goc+".so", "lib"+goc+".so.0", "lib"+goc+".so.1", "lib"+goc+".so.6")
		}
	}
	var loiDau error
	for _, t := range thu {
		h, err := purego.Dlopen(t, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		if loiDau == nil {
			loiDau = err
		}
	}
	return 0, loiDau
}

func ffiTim(h uintptr, name string) (uintptr, error) {
	return purego.Dlsym(h, name)
}

func ffiGoiThuong(p uintptr, args []uintptr) uintptr {
	r, _, _ := purego.SyscallN(p, args...)
	return r
}

func ffiLoiHeThong(it *Interp) Value {
	it.bfail("'lỗi_hệ_thống' chỉ dùng trên Windows")
	return nil
}
