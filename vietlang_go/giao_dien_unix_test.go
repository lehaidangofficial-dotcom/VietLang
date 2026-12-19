//go:build linux || darwin

package main

import (
	"context"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Giai đoạn 16: giao diện cửa sổ trên Linux và macOS. Chạy tests/t6_giaodien.viet (bài kiểm
// tra giao diện của bản Windows), so kết quả in ra và màu trong ảnh chụp cửa sổ.

func TestMain(m *testing.M) {
	// chạy lại chính file kiểm thử như chương trình vietlang (giao diện phải ở luồng chính)
	if f := os.Getenv("VIETLANG_THU_CHAY"); f != "" {
		flushOut()
		code := chayFile(f, strings.Fields(os.Getenv("VIETLANG_THU_DOI_SO")))
		flushOut()
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// chayGiaoDienThu: chạy t6_giaodien.viet trong tiến trình con với các biến môi trường env.
func chayGiaoDienThu(t *testing.T, env ...string) {
	t.Helper()
	anh := filepath.Join(t.TempDir(), "cua_so.png")
	ctx, huy := context.WithTimeout(context.Background(), 90*time.Second)
	defer huy()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(append(os.Environ(), env...), "VIETLANG_THU_CHAY="+filepath.Join("..", "tests", "t6_giaodien.viet"),
		"VIETLANG_THU_DOI_SO="+anh)
	var loiRa strings.Builder
	cmd.Stderr = &loiRa
	out, err := cmd.Output()
	if strings.Contains(string(out)+loiRa.String(), "Không mở được giao diện cửa sổ") {
		if os.Getenv("CI") != "" {
			// máy CI có màn hình (Xvfb hoặc phiên đồ họa của macOS): phải mở được
			t.Fatalf("máy CI không mở được giao diện: %s%s", out, loiRa.String())
		}
		t.Skipf("máy không mở được giao diện: %s%s", out, loiRa.String())
	}
	if err != nil {
		t.Fatalf("chạy lỗi: %v\n%s%s", err, out, loiRa.String())
	}
	// thư viện đồ họa có thể ghi cảnh báo riêng của nó ra stderr (vd GTK không thấy dịch vụ
	// trợ năng trên máy không có phiên đồ họa thật); chỉ so phần chương trình in ra
	if loiRa.Len() > 0 {
		t.Logf("stderr: %s", loiRa.String())
	}
	can, _ := os.ReadFile(filepath.Join("..", "tests", "t6_giaodien.expected"))
	if string(out) != string(can) {
		t.Fatalf("kết quả khác bản Windows:\n%s\ncần:\n%s", out, can)
	}
	f, err := os.Open(anh)
	if err != nil {
		t.Fatalf("không có ảnh chụp cửa sổ: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	// nút "Phát" màu đỏ (220, 38, 38), nhãn "Nhãn có nền" màu vàng (250, 204, 21): đếm điểm
	// ảnh gần đúng màu (macOS có thể đổi hệ màu một chút)
	gan := func(a, b uint32) bool { return a+6 >= b && b+6 >= a }
	dem := map[string]int{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bb, _ := img.At(x, y).RGBA()
			r, g, bb = r>>8, g>>8, bb>>8
			switch {
			case gan(r, 220) && gan(g, 38) && gan(bb, 38):
				dem["đỏ"]++
			case gan(r, 250) && gan(g, 204) && gan(bb, 21):
				dem["vàng"]++
			}
		}
	}
	tile := float64(b.Dx()) / 360 // ảnh trên màn hình độ phân giải cao lớn gấp đôi
	if tile < 1 || dem["đỏ"] < int(2000*tile*tile) || dem["vàng"] < int(4000*tile*tile) {
		t.Fatalf("ảnh chụp cửa sổ không đúng: rộng %d, %v", b.Dx(), dem)
	}
}
