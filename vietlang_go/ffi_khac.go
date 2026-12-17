//go:build !windows && !linux && !darwin

package main

func init() { extInstallers = append(extInstallers, installFFI) }

func installFFI(it *Interp, reg regFn) {
	no := func(it *Interp, a []Value) Value {
		it.bfail("Gọi thư viện C (FFI) chỉ hỗ trợ trên Windows, Linux và macOS")
		return nil
	}
	for _, t := range []string{"nạp_dll", "nạp_thư_viện", "gọi_dll", "hàm_c", "gọi_lại", "cấu_trúc_c", "cỡ_c", "địa_chỉ", "đọc_cấu_trúc", "đọc_bộ_nhớ", "ghi_bộ_nhớ", "lỗi_hệ_thống", "utf16_thành_chuỗi", "đọc_chuỗi_con_trỏ"} {
		reg(t, 0, -1, no)
	}
}
