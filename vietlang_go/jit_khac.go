//go:build !(amd64 && (linux || windows))

package main

// Máy khác (arm64, macOS, 32 bit...): chưa có bộ sinh mã máy, hàm chạy bằng bộ thông dịch.

const jitCoMay = false

func jitDich(u *jitDonVi, nhatKy bool) *jitMa { return nil }

func jitCapVung(n int) []byte { return nil }
func jitBoVung(b []byte)      {}
