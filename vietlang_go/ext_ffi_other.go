//go:build !windows

package main

func init() { extInstallers = append(extInstallers, installFFI) }

func installFFI(it *Interp, reg regFn) {
	no := func(it *Interp, a []Value) Value {
		it.bfail("Gọi DLL (FFI) hiện chỉ hỗ trợ trên Windows")
		return nil
	}
	reg("nạp_dll", 1, 1, no)
	reg("gọi_dll", 2, -1, no)
	reg("lỗi_hệ_thống", 0, 0, no)
	reg("utf16_thành_chuỗi", 1, 1, no)
	reg("đọc_chuỗi_con_trỏ", 1, 2, no)
}
