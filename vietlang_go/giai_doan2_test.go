package main

import (
	"strings"
	"testing"
)

// Giai đoạn 2: lỗi phải bị báo TRƯỚC khi chạy.
func TestGiaiDoan2BaoLoiTruocKhiChay(t *testing.T) {
	enum := "kiểu_liệt_kê Hình\n Tròn(r)\n Vuông(c)\n Trống\nhết\n"
	cases := []struct{ src, want string }{
		{"hằng N = 1\nN = 2", "'N' là hằng (khai báo ở dòng 1), không gán lại được"},
		{"hằng N = 1\nhàm f()\n N = 2\nhết", "không gán lại được"},
		{"hằng N = 1\nđặt N = 2", "không khai báo lại được"},
		{"hằng N = 1\nlặp mỗi N trong [1] làm\nhết", "không dùng làm biến lặp"},
		{"hang N = 1\nN = 2", "không gán lại được"}, // viết không dấu
		{enum + "đặt h = Hình.Tím", "không có trường hợp 'Tím'"},
		{enum + "đặt h = Hình.Tròn(1, 2)", "cần 1 dữ liệu nhưng được truyền 2"},
		{enum + "đặt h = Hình.Trống()", "không có dữ liệu"},
		{enum + "khớp Hình.Trống\n trường_hợp Hình.Tròn(r) thì in(r)\nhết", "còn thiếu: Vuông, Trống"},
		{enum + "đặt h = Hình.Trống\nkhớp h\n trường_hợp Hình.Tròn(a, b) thì in(1)\n trường_hợp _ thì in(2)\nhết", "có 1 dữ liệu nhưng mẫu ghi 2"},
		{"hàm f(): Kết_quả\n trả về thành_công(1)\nhết\nkhớp f()\n trường_hợp thành_công(v) thì in(v)\nhết", "còn thiếu: thất_bại"},
		{"hàm f(): số\n đặt x = thành_công(1)?\n trả về x\nhết", "dấu ? có thể trả về thất_bại"},
		{"hàm f(): nguyên\n trả về thành_công(1)\nhết", "phải trả về kiểu nguyên"},
	}
	for _, c := range cases {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

// Lỗi cú pháp.
func TestGiaiDoan2CuPhap(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"đặt x = 1?", "chỉ dùng được bên trong hàm"},
		{"đặt x: Kết_quả[số, chuỗi, logic] = rỗng", "tối đa hai kiểu"},
		{"kiểu_liệt_kê A\n B\n B\nhết", "B"},
	} {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã %q: cần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

// Mã cũ dùng hằng / khớp / kiểu_liệt_kê làm tên vẫn chạy y như trước, và không báo nhầm.
func TestGiaiDoan2KhongBaoNham(t *testing.T) {
	for _, src := range []string{
		"đặt khớp = 5\nkhớp = khớp + 1\nin(khớp)",
		"đặt hằng = 2\nhằng = 3",
		"hàm hang(x)\n trả về x\nhết\nin(hang(1))",
		"đặt kiểu_liệt_kê = [1]\nin(kiểu_liệt_kê)",
		"hằng N = 1\nhàm f()\n đặt N = 2\n N = 3\nhết", // N trong hàm là biến riêng của hàm
		"hàm f(N)\n N = 2\nhết\nhằng N = 1",            // tham số không phải hằng
		"lặp i từ 1 đến 3 làm\n hằng K = i\nhết",       // cùng một câu chạy lại trong vòng lặp
		"kiểu_liệt_kê A\n X\n Y\nhết\nkhớp A.X\n trường_hợp A.X thì in(1)\n khác in(2)\nhết",
		"kiểu_liệt_kê A\n X\n Y\nhết\nđặt v = A.X\nkhớp v\n trường_hợp A.X thì in(1)\n trường_hợp y thì in(y)\nhết",
		"khớp 3\n trường_hợp 1 thì in(1)\nhết", // không phải kiểu liệt kê: kiểm tra lúc chạy
		"hàm f(): Kết_quả[số, chuỗi]\n trả về thành_công(1)\nhết\nhàm g(): Kết_quả\n đặt x = f()?\n trả về thành_công(x)\nhết",
		"hàm f(x)\n trả về x?\nhết", // ? trên giá trị không rõ kiểu
	} {
		if _, err := parseSource(src); err != nil {
			t.Errorf("mã:\n%s\nkhông được báo lỗi, nhận: %v", src, err)
		}
	}
}

func TestGiaiDoan2LucChay(t *testing.T) {
	setup := `kiểu_liệt_kê Hình
    Tròn(r: số)
    Vuông(c: số)
    Trống
    hàm dt(): số
        khớp này
            trường_hợp Tròn(r) thì trả về 3 * r * r
            trường_hợp Vuông(c) thì trả về c * c
            trường_hợp Trống thì trả về 0
        hết
    hết
hết
hàm chia(a, b): Kết_quả[số, chuỗi]
    nếu b == 0 thì trả về thất_bại("chia 0") hết
    trả về thành_công(a / b)
hết
hàm tinh(a, b): Kết_quả
    đặt x = chia(a, b)?
    trả về thành_công(x * 10)
hết
hàm dau(x)
    đặt kq = ""
    khớp x
        trường_hợp 0 thì kq = "không"
        trường_hợp 1 đến 9 thì kq = "nhỏ"
        trường_hợp "a", "b" thì kq = "chữ"
        trường_hợp n nếu loại(n) != "chuỗi" và n < 0 thì kq = "âm"
        khác kq = "khác"
    hết
    trả về kq
hết`
	for _, c := range []struct{ expr, want string }{
		{"Hình.Tròn(2).dt()", "12"},
		{"Hình.Vuông(3).dt()", "9"},
		{"Hình.Trống.dt()", "0"},
		{"Hình.Tròn(2)", "Tròn(2)"},
		{"Hình.Tròn(2) == Hình.Tròn(2)", "đúng"},
		{"Hình.Tròn(2) == Hình.Vuông(2)", "sai"},
		{"Hình.Tron(1).r", "1"}, // tên trường hợp viết không dấu
		{"tinh(6, 3)", "thành_công(20)"},
		{"tinh(6, 0)", `thất_bại("chia 0")`},
		{"chia(1, 0) ?? -1", "-1"},
		{"chia(4, 2) ?? -1", "2"},
		{"rỗng ?? 7", "7"},
		{"0 ?? 7", "0"},
		{"giá_trị_hoặc(chia(1, 0), 5)", "5"},
		{"lấy_giá_trị(chia(9, 3))", "3"},
		{"là_thất_bại(chia(1, 0))", "đúng"},
		{"lấy_lỗi(chia(1, 0))", "chia 0"},
		{"thử_gọi(hàm() trả về [1][5] hết)", "thất_bại"},
		{"dau(0) + dau(5) + dau(-3) + dau(\"a\") + dau(20)", "khôngnhỏâmchữkhác"},
		{"loại(Hình.Trống)", "Hình"},
		{"{Hình.Trống: 1}[Hình.Trống]", "1"},
	} {
		if got := evalStr(t, setup, c.expr); !strings.Contains(got, c.want) {
			t.Errorf("%s = %q, cần %q", c.expr, got, c.want)
		}
	}
	for _, c := range []struct{ src, want string }{
		{"khớp 3\n trường_hợp 1 thì in(1)\nhết", "không có trường hợp nào hợp"},
		{"lấy_giá_trị(thất_bại(\"x\"))", "gặp thất_bại"},
		{"kiểu_liệt_kê A\n X(v: số)\nhết\nđặt s = \"a\"\nA.X(s)", "cần kiểu số"},
		{"hàm f(): số\n đặt v = rỗng\n đặt x = v?\n trả về 1\nhết\nf()", "dấu ? trả về"},
		{"hằng N = 1\nđặt t = [\"N\"]\nhàm g()\nhết\nđặt N = 2", "không khai báo lại được"},
	} {
		if err := runSrc(t, c.src); err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}
