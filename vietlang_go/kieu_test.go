package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Lỗi kiểu chắc chắn phải bị báo TRƯỚC khi chạy (không dòng nào được chạy).
func TestKieuBaoLoiTruocKhiChay(t *testing.T) {
	cases := []struct{ src, want string }{
		{`đặt x: số = "abc"`, "biến 'x' khai báo kiểu số"},
		{"đặt x: nguyên = 1\nx = 2.5", "không gán được số thực"},
		{"đặt x: chuỗi = \"a\"\nhàm f()\n x = 1\nhết", "biến 'x' có kiểu chuỗi"},
		{"hàm f(a: chuỗi): nguyên\n trả về 1\nhết\nf(3)", "tham số 'a' của hàm 'f'"},
		{"hàm f(a: chuỗi)\nhết\nf(\"a\", 2)", "cần 1 tham số nhưng được truyền 2"},
		{"hàm f(): nguyên\n trả về \"x\"\nhết", "phải trả về kiểu nguyên"},
		{"hàm f(): nguyên\n trả về\nhết", "trả về rỗng"},
		{`đặt ds: danh_sách[chuỗi] = ["a", 2]`, "danh_sách[chuỗi]"},
		{"đặt ds: danh_sách[chuỗi] = []\nds[0] = 1", "phần tử của 'ds'"},
		{"đặt d: từ_điển[chuỗi, số] = {}\nd[1] = 2", "khóa của 'd'"},
		{"lớp A\n đặt n: nguyên = \"x\"\nhết", "thuộc tính 'n'"},
		{"lớp A\nhết\nđặt a: số = A()", "đối tượng A"},
		{"đặt f = hàm(): logic trả về 1 hết", "phải trả về kiểu logic"},
		{"đặt x: chuỗi = 1 + 2", "khai báo kiểu chuỗi"},
		{"dat x: so = \"a\"", "khai báo kiểu số"}, // viết không dấu
	}
	for _, c := range cases {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, "Sai kiểu") || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

// Không được báo nhầm: các chỗ có thể đúng lúc chạy thì để kiểm tra lúc chạy.
func TestKieuKhongBaoNham(t *testing.T) {
	for _, src := range []string{
		"đặt x: nguyên = 6 / 3",                        // chia hết vẫn là số nguyên
		"đặt x: thực = 5",                              // thực nhận cả số nguyên
		"đặt x: thực = 5\nhàm f(n: nguyên)\nhết\nf(x)", // giá trị của biến 'thực' có thể là nguyên
		"đặt x: số? = rỗng\nx = 1\nx = rỗng",
		"đặt x: số | chuỗi = 1\nx = \"a\"",
		"đặt x: nguyên = 1\nđặt x = \"khai báo lại không kiểu\"\nx = \"a\"",
		"hàm f(a: số)\nhết\nđặt v = \"a\"\nnếu sai thì f(v) hết", // không biết kiểu của v
		"lớp A\nhết\nlớp B kế_thừa A\nhết\nđặt a: A = B()",
		"đặt ds: danh_sách = [1, \"a\"]",
		"đặt d: từ_điển[chuỗi, danh_sách[số]] = {\"a\": [1, 2.5]}",
		"đặt k: kênh = kênh()",
		"hàm f(x)\n trả về x\nhết\nf(1, 2, 3)", // hàm không khai báo kiểu: giữ nguyên cách cũ (lỗi lúc chạy)
		"đặt x: bất_kỳ = 1\nx = [1]",
	} {
		if _, err := parseSource(src); err != nil {
			t.Errorf("mã:\n%s\nkhông được báo lỗi, nhận: %v", src, err)
		}
	}
}

// Mọi ví dụ và bài kiểm tra có sẵn (không khai báo kiểu) đều qua bộ kiểm tra kiểu.
func TestKieuMaCuKhongBiAnhHuong(t *testing.T) {
	files, _ := filepath.Glob("../vi_du/*.viet")
	more, _ := filepath.Glob("../tests/*.viet")
	files = append(files, more...)
	if len(files) == 0 {
		t.Skip("không tìm thấy file ví dụ")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, loi := phanTichVaKiemTra(decodeSource(data)); len(loi) > 0 {
			t.Errorf("%s: %v", f, loi[0])
		}
	}
}

// Kiểm tra lúc chạy: lỗi bắt được bằng thử ... bắt.
func TestKieuLucChay(t *testing.T) {
	cases := []struct{ src, want string }{
		{"hàm f(a: số)\nhết\nđặt v = \"x\"\nf(v)", "Tham số 'a' của hàm 'f' cần kiểu số nhưng nhận chuỗi"},
		{"hàm f(a: nguyên): nguyên\n trả về a / 2\nhết\nf(3)", "phải trả về kiểu nguyên nhưng trả về số 1.5"},
		{"đặt x: nguyên = 1\nhàm g(v)\n x = v\nhết\ng(\"a\")", "Biến 'x' có kiểu nguyên"},
		{"lớp A\n đặt n: nguyên = 0\nhết\nđặt a = A()\nđặt v = 1.5\na.n = v", "Thuộc tính 'n' của lớp 'A'"},
		{"đặt ds: danh_sách[số] = [1]\nđặt v = \"a\"\nds[0] = v", "Phần tử của danh sách"},
		{"hàm f(ds: danh_sách[nguyên])\nhết\nđặt v = [1, 2.5]\nf(v)", "danh_sách[nguyên]"},
	}
	for _, c := range cases {
		err := runSrc(t, c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
	// bắt được bằng thử ... bắt
	if err := runSrc(t, "hàm f(a: số)\nhết\nđặt v = \"x\"\nthử\n f(v)\nbắt e\nhết"); err != nil {
		t.Fatalf("lỗi kiểu phải bắt được: %v", err)
	}
}

func TestKieuCuPhapSai(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"đặt x: = 1", "Cần tên kiểu"},
		{"đặt x: số[nguyên] = 1", "không nhận kiểu con"},
		{"đặt x: từ_điển[chuỗi] = {}", "cần hai kiểu"},
		{"đặt x: danh_sách[số, số] = []", "chỉ nhận một kiểu"},
	} {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã %q: cần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}
