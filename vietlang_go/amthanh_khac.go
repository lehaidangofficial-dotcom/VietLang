//go:build !windows && !linux

package main

import "errors"

// amThanhPhat: trên hệ điều hành này chưa phát được âm thanh (đọc, ghi WAV vẫn dùng được).
func amThanhPhat(it *Interp, mau []int16, ch, tanSo int) error {
	return errors.New("phát âm thanh hiện chỉ có trên Windows và Linux")
}
