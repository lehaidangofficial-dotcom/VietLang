//go:build !windows && !linux && !darwin

package main

func init() { extInstallers = append(extInstallers, installGUI) }

func guiPending() bool { return false }

func installGUI(it *Interp, reg regFn) {
	no := func(it *Interp, a []Value) Value {
		it.bfail("Giao diện cửa sổ hiện chỉ hỗ trợ trên Windows")
		return nil
	}
	for _, n := range []string{"cửa_sổ", "nút", "nhãn_chữ", "ô_nhập", "_gd_tạo", "_gd_tìm", "khi_bấm", "bấm",
		"chạy_giao_diện", "đóng_cửa_sổ", "đặt_chữ", "lấy_chữ", "đặt_màu", "đặt_màu_chữ", "đặt_viền",
		"đặt_cỡ_chữ", "đặt_vị_trí", "đặt_cỡ", "hiện", "ẩn", "hẹn_giờ", "hủy_hẹn_giờ", "hộp_thoại",
		"hỏi_có_không", "chụp_cửa_sổ", "phát_âm_thanh", "dừng_âm_thanh"} {
		reg(n, 0, -1, no)
	}
}
