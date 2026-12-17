package main

import (
	"strings"
	"testing"
)

const gd3Hinh = `giao_diện Hình_học
    hàm dt(): số
    hàm tên(): chuỗi
    hàm mô_tả()
        trả về này.tên() + ":" + chuỗi(này.dt())
    hết
hết
lớp Tròn thực_hiện Hình_học
    hàm khởi_tạo(r)
        này.r = r
    hết
    hàm dt() trả về 3 * này.r * này.r hết
    hàm tên() trả về "tròn" hết
hết
lớp Vuông thực_hiện Hình_học
    hàm khởi_tạo(c)
        này.c = c
    hết
    hàm dt() trả về này.c * này.c hết
    hàm tên() trả về "vuông" hết
    hàm mô_tả() trả về "V" + chuỗi(này.c) hết
hết
`

// Giai đoạn 3: lỗi chắc chắn phải bị báo TRƯỚC khi chạy.
func TestGiaiDoan3BaoLoiTruocKhiChay(t *testing.T) {
	tq := "hàm lớn[T](a: T, b: T): T\n nếu a > b thì trả về a hết\n trả về b\nhết\n"
	cases := []struct{ src, want string }{
		{gd3Hinh + "lớp X thực_hiện Hình_học\n hàm tên() trả về \"x\" hết\nhết", "thiếu hàm 'dt'"},
		{gd3Hinh + "lớp X thực_hiện Hình_học\n hàm tên(a) trả về \"x\" hết\n hàm dt() trả về 1 hết\nhết", "cần 0 tham số như giao diện 'Hình_học', nhưng có 1"},
		{gd3Hinh + "lớp Cha\n hàm dt() trả về 1 hết\nhết\nlớp X kế_thừa Cha thực_hiện Hình_học\nhết", "thiếu hàm 'tên'"},
		{gd3Hinh + "kiểu_liệt_kê M thực_hiện Hình_học\n A\n hàm tên() trả về \"a\" hết\nhết", "Kiểu liệt kê 'M' thực hiện giao diện 'Hình_học' nhưng thiếu hàm 'dt'"},
		{"giao_diện A\n hàm a()\nhết\ngiao_diện B kế_thừa A\n hàm b()\nhết\nlớp X thực_hiện B\n hàm b() trả về 1 hết\nhết", "thiếu hàm 'a'"},
		{tq + "lớn(1, \"a\")", "biến kiểu T không thể vừa là số vừa là chuỗi"},
		{tq + "lớn([1], [\"a\"])", "không thể vừa là"},
		{"hàm f[T](ds: danh_sách[T]): T\n trả về ds[0]\nhết\nf([1, \"a\"])", "không thể vừa là số vừa là chuỗi"},
		{tq + "đặt s: chuỗi = lớn(1, 2)", "khai báo kiểu chuỗi nhưng được gán số"},
		{gd3Hinh + "hàm tổng[T: Hình_học](ds: danh_sách[T]): số\n trả về 0\nhết\ntổng([1, 2])", "T là số, không thỏa ràng buộc Hình_học"},
		{gd3Hinh + "lớp K\nhết\nhàm g[T: Hình_học](x: T)\nhết\ng(K())", "lớp K không thực hiện giao diện Hình_học"},
		{"đặt ds: danh_sách[số] = [1]\nthêm(ds, \"a\")", "'ds' là danh_sách[số], không thêm được chuỗi"},
		{"đặt ds: danh_sách[số] = [1]\nds.thêm(\"a\")", "không thêm được chuỗi"},
		{"đặt ds: danh_sách[chuỗi] = []\nchèn(ds, 0, 5)", "không thêm được số nguyên"},
	}
	for _, c := range cases {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

func TestGiaiDoan3CuPhap(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"hàm f[T, T](a: T)\nhết", "T"},
		{"hàm f[số](a)\nhết", "số"},
		{"giao_diện A\n hàm a()\n hàm a()\nhết", "a"},
	} {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã %q: cần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

// Mã cũ dùng giao_diện / thực_hiện làm tên vẫn chạy, và không báo nhầm.
func TestGiaiDoan3KhongBaoNham(t *testing.T) {
	for _, src := range []string{
		"đặt giao_diện = 1\ngiao_diện = giao_diện + 1\nin(giao_diện)",
		"đặt thực_hiện = 2\nin(thực_hiện)",
		"hàm giao_dien(x)\n trả về x\nhết\nin(giao_dien(1))",
		"hàm f[T](a: T, b: T)\nhết\nf(1, 2.5)",                   // nguyên và thực đều là số
		"hàm f[T](a: T, b: T)\nhết\nhàm g(x)\n f(x, \"a\")\nhết", // không rõ kiểu: kiểm tra lúc chạy
		"hàm f[T](ds: danh_sách[T])\nhết\nđặt x = [1]\nf(x)",
		gd3Hinh + "hàm tổng[T: Hình_học](ds: danh_sách[T])\nhết\ntổng([Tròn(1), Vuông(2)])",
		gd3Hinh + "đặt C = Tròn\nlớp X kế_thừa C thực_hiện Hình_học\nhết", // lớp cha không rõ: kiểm tra lúc chạy
		gd3Hinh + "lớp X kế_thừa Tròn thực_hiện Hình_học\nhết",            // hàm có từ lớp cha
		"đặt ds: danh_sách[số] = [1]\nthêm(ds, 2.5)",
		"đặt ds = [1]\nthêm(ds, \"a\")",
		"hàm thêm(a, b)\nhết\nđặt ds: danh_sách[số] = [1]\nthêm(ds, \"a\")", // thêm do người dùng viết
	} {
		if _, err := parseSource(src); err != nil {
			t.Errorf("mã:\n%s\nkhông được báo lỗi, nhận: %v", src, err)
		}
	}
}

func TestGiaiDoan3LucChay(t *testing.T) {
	setup := gd3Hinh + `
lớp Vuông_to kế_thừa Vuông
hết
hàm lớn_nhất[T](ds: danh_sách[T]): T
    đặt m: T = ds[0]
    lặp mỗi x trong ds làm
        nếu x > m thì m = x hết
    hết
    trả về m
hết
hàm tổng[T: Hình_học](ds: danh_sách[T]): số
    đặt t = 0
    lặp mỗi h trong ds làm t = t + h.dt() hết
    trả về t
hết
hàm đầu[T](ds: danh_sách[T]): T?
    nếu độ_dài(ds) == 0 thì trả về rỗng hết
    trả về ds[0]
hết
kiểu_liệt_kê Màu thực_hiện Hình_học
    Đỏ
    hàm dt() trả về 0 hết
    hàm tên() trả về "đỏ" hết
hết`
	for _, c := range []struct{ expr, want string }{
		{"Tròn(2).mô_tả()", "tròn:12"},
		{"Vuông(3).mô_tả()", "V3"},
		{"Vuông_to(2).mô_tả()", "V2"},
		{"Màu.Đỏ.mô_tả()", "đỏ:0"},
		{"thuộc_lớp(Vuông_to(1), Hình_học)", "đúng"},
		{"thuộc_lớp(Màu.Đỏ, Hình_học)", "đúng"},
		{"thuộc_lớp(\"a\", Hình_học)", "sai"},
		{"lớn_nhất([3, 9.5, 2])", "9.5"},
		{"lớn_nhất([\"b\", \"c\"])", "c"},
		{"tổng([Tròn(1), Vuông(2), Vuông_to(1)])", "8"},
		{"đầu([])", "rỗng"},
		{"đầu([4])", "4"},
		{"loại(Hình_học)", "giao_diện"},
	} {
		if got := evalStr(t, setup, c.expr); !strings.Contains(got, c.want) {
			t.Errorf("%s = %q, cần %q", c.expr, got, c.want)
		}
	}
	for _, c := range []struct{ src, want string }{
		{"đặt x = [1]\nthêm(x, \"a\")\nlớn_nhất(x)", "T là số"},
		{"đặt x = [1]\ntổng(x)", "T phải là Hình_học"},
		{"đặt ds: danh_sách[số] = [1]\nđặt s = \"a\"\nđặt v = s\nthêm(ds, v)", "chỉ chứa phần tử kiểu số"},
		{"đặt ds: danh_sách[số] = [1]\nđặt v = [\"a\"][0]\nds.chèn(0, v)", "chỉ chứa phần tử kiểu số"},
		{"đặt C = Tròn\nlớp X kế_thừa C thực_hiện Hình_học\n hàm dt(a) trả về 1 hết\nhết", "cần 0 tham số"},
		{"đặt G = 5\nlớp X thực_hiện G\nhết", "phải là một giao_diện"},
	} {
		if err := runSrc(t, setup+"\n"+c.src); err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("mã:\n%s\ncần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}
