package main

import (
	"bufio"
	"bytes"
	"runtime"
	"strings"
	"testing"
)

// chayRa chạy mã và trả về những gì chương trình in ra.
func chayRa(t *testing.T, src string) (string, *VietError) {
	t.Helper()
	prog, perr := parseSource(src)
	if perr != nil {
		return "", perr
	}
	var buf bytes.Buffer
	flushOut()
	cu := stdout
	stdout = bufio.NewWriterSize(&buf, 64*1024)
	defer func() { flushOut(); stdout = cu }()
	it := newInterp()
	verr, _ := it.runProgram(prog, false)
	flushOut()
	return buf.String(), verr
}

func coFFI() bool {
	return runtime.GOOS == "windows" || runtime.GOOS == "linux" || runtime.GOOS == "darwin"
}

// Bố cục cấu trúc phải giống trình biên dịch C (căn lề tự nhiên).
func TestGiaiDoan5BoCucCauTruc(t *testing.T) {
	if !coFFI() {
		t.Skip()
	}
	cases := []struct{ khai, want string }{
		{`["a: nguyên8", "b: thực64", "c: nguyên16"]`, "24 0 8 16"},
		{`["a: nguyên8", "b: nguyên8", "c: nguyên32"]`, "8 0 1 4"},
		{`["a: nguyen16", "b: nguyên8[3]", "c: thực32"]`, "12 0 2 8"},
		{`["a: nguyên64", "b: logic", "c: không_dấu8"]`, "16 0 8 9"},
	}
	for _, c := range cases {
		prog := `đặt S = cấu_trúc_c("S", ` + c.khai + `)
đặt s = S()
đặt kq = [S.cỡ]
lặp mỗi tên trong ["a", "b", "c"] làm
    đặt s2 = S()
    đặt p = địa_chỉ(s2)
    đặt vt = -1
    # đánh dấu từng byte, xem trường nào đổi
    lặp mỗi i trong dải(S.cỡ) làm
        nếu vt < 0 thì
            ghi_bộ_nhớ(p, "không_dấu8", 1, i)
            đặt g = rỗng
            nếu tên == "a" thì g = s2.a hết
            nếu tên == "b" thì g = s2.b hết
            nếu tên == "c" thì g = s2.c hết
            nếu loại(g) == "mảng_c" thì g = g[0] hết
            nếu g != 0 và g != sai và g != 0.0 thì vt = i hết
            ghi_bộ_nhớ(p, "không_dấu8", 0, i)
        hết
    hết
    thêm(kq, vt)
hết
in(nối(ánh_xạ(kq, chuỗi), " "))
`
		out, err := chayRa(t, prog)
		if err != nil {
			t.Fatalf("%s: %v", c.khai, err)
		}
		if strings.TrimSpace(out) != c.want {
			t.Errorf("%s: nhận %q, cần %q", c.khai, strings.TrimSpace(out), c.want)
		}
	}
}

func TestGiaiDoan5BaoLoi(t *testing.T) {
	if !coFFI() {
		t.Skip()
	}
	cases := []struct{ src, want string }{
		{`cấu_trúc_c("S", ["a nguyên32"])`, `phải viết dạng "tên: kiểu"`},
		{`cấu_trúc_c("S", ["a: nguyên32", "a: thực"])`, "bị trùng"},
		{`cấu_trúc_c("S", ["a: rỗng"])`, "không thể có kiểu rỗng"},
		{`cấu_trúc_c("S", ["a: nguyên8[0]"])`, "độ dài mảng không hợp lệ"},
		{`đặt S = cấu_trúc_c("S", ["a: nguyên32"])` + "\nS().b = 1", "Không thể gán thuộc tính 'b'"},
		{`đặt S = cấu_trúc_c("S", ["a: nguyên32"])` + "\nin(S().b)", "không có thuộc tính 'b'"},
		{`gọi_lại(1, [], "rỗng")`, "'gọi_lại' cần một hàm"},
		{`gọi_lại(hàm() trả về 1 hết, [], "thực")`, "chưa trả về được kiểu"},
		{`gọi_lại(hàm() trả về 1 hết, [], "chuỗi")`, "không trả về chuỗi được"},
		{`đặt S = cấu_trúc_c("S", ["a: nguyên32"])` + "\ngọi_lại(hàm(s) trả về 1 hết, [S], \"rỗng\")", "cấu trúc hãy nhận bằng con_trỏ"},
		{`đọc_bộ_nhớ(0, "nguyên32")`, "con trỏ bằng 0"},
		{`ghi_bộ_nhớ(0, "nguyên32", 1)`, "con trỏ bằng 0"},
		{`địa_chỉ("abc")`, "'địa_chỉ' cần mảng_số"},
		{`đặt a = mảng_số("nguyên64", 2)` + "\nghi_bộ_nhớ(địa_chỉ(a), \"con_trỏ\", \"abc\")", "không ghi địa chỉ của chuỗi"},
		{`nạp_thư_viện("thu_vien_khong_ton_tai_xyz")`, "Không nạp được DLL"},
		{`hàm_c(nạp_thư_viện("c"), "ham_khong_co_xyz", [], "rỗng")`, "không có hàm 'ham_khong_co_xyz'"},
		{`hàm_c(nạp_thư_viện("c"), "abs", "nguyên32", "nguyên32")`, "cần danh sách kiểu tham số"},
		{`gọi_dll(nạp_thư_viện("c"), "abs", 1.5)`, "chưa hỗ trợ tham số số thực"},
		{`hàm_c(nạp_thư_viện("c"), "abs", ["nguyên32"], "nguyên32")(1, 2)`, "cần 1 tham số"},
		{`đặt S = cấu_trúc_c("S", ["a: nguyên32"])` + "\nđặt T = cấu_trúc_c(\"T\", [\"a: nguyên32\"])\nđặt f = hàm_c(nạp_thư_viện(\"c\"), \"abs\", [S], \"nguyên32\")\nf(T(1))", "cần cấu trúc 'S'"},
		{`đặt S = cấu_trúc_c("S", ["a: byte"])` + "\nđặt s = S()\ns.a = 300", "không vừa kiểu C"},
		{`đặt S = cấu_trúc_c("S", ["a: nguyên16"])` + "\nđặt s = S()\ns.a = -40000", "không vừa kiểu C"},
	}
	for _, c := range cases {
		_, err := chayRa(t, c.src)
		if err == nil || !strings.Contains(err.Msg, c.want) {
			t.Errorf("%s\n  cần lỗi chứa %q, nhận: %v", c.src, c.want, err)
		}
	}
}

// Hàm gọi lại được gọi từ luồng C khác (không phải luồng đang chạy VietLang).
func TestGiaiDoan5GoiLaiTuLuongC(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("dùng pthread của Linux")
	}
	src := `đặt pt = nạp_thư_viện("c")
đặt tổng = [0]
hàm chạy(arg)
    lặp mỗi i trong dải(500) làm
        tổng[0] = tổng[0] + 1
    hết
    trả về arg + 1
hết
đặt gl = gọi_lại(chạy, ["con_trỏ"], "con_trỏ")
đặt tạo = hàm_c(pt, "pthread_create", ["con_trỏ", "con_trỏ", "con_trỏ", "con_trỏ"], "nguyên32")
đặt nối = hàm_c(pt, "pthread_join", ["không_dấu64", "con_trỏ"], "nguyên32")
đặt ids = []
lặp mỗi i trong dải(8) làm
    đặt one = mảng_số("nguyên64", 1)
    tạo(one, rỗng, gl, i * 10)
    thêm(ids, one[0])
hết
đặt kq = mảng_số("nguyên64", 1)
đặt các_kq = []
lặp mỗi id trong ids làm
    nối(id, kq)
    thêm(các_kq, kq[0])
hết
in(các_kq, tổng[0])
`
	out, err := chayRa(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "[1, 11, 21, 31, 41, 51, 61, 71] 4000" {
		t.Fatalf("nhận %q", out)
	}
}

// Cấu trúc có trường chuỗi, trả về con trỏ, đọc_cấu_trúc.
func TestGiaiDoan5CauTrucUnix(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip()
	}
	src := `đặt c = nạp_thư_viện("c")
đặt tm = cấu_trúc_c("tm", ["giây: nguyên32", "phút: nguyên32", "giờ: nguyên32", "ngày: nguyên32", "tháng: nguyên32", "năm: nguyên32", "thứ: nguyên32", "ngày_năm: nguyên32", "dst: nguyên32", "gmtoff: dài", "zone: chuỗi"])
đặt t = mảng_số("nguyên64", [86400 * 365 + 3600 * 5 + 61])
đặt kq = tm()
đặt p = hàm_c(c, "gmtime_r", ["con_trỏ", "con_trỏ"], "con_trỏ")(t, kq)
in(p == địa_chỉ(kq), kq.năm + 1900, kq.tháng + 1, kq.ngày, kq.giờ, kq.phút, kq.giây, kq.zone)
đặt kq2 = đọc_cấu_trúc(tm, hàm_c(c, "gmtime", ["con_trỏ"], "con_trỏ")(t))
in(kq2.năm + 1900, kq2.giờ)
kq.zone = "ICT"
in(kq.zone, hàm_c(c, "strlen", ["con_trỏ"], "kích_thước")(đọc_bộ_nhớ(địa_chỉ(kq), "con_trỏ", 6)))
`
	out, err := chayRa(t, src)
	if err != nil {
		t.Fatal(err)
	}
	want := "đúng 1971 1 1 5 1 1 GMT\n1971 5\nICT 3\n"
	if runtime.GOOS == "darwin" {
		want = strings.Replace(want, "GMT", "UTC", 1)
	}
	if out != want {
		t.Fatalf("nhận %q\ncần  %q", out, want)
	}
}

// Thoát chương trình bên trong hàm gọi lại: phải thoát gọn, không treo.
func TestGiaiDoan5ThoatTrongGoiLai(t *testing.T) {
	if !coFFI() {
		t.Skip()
	}
	src := `đặt c = nạp_thư_viện("c")
đặt ds = mảng_số("nguyên32", [3, 1, 2])
đặt qsort = hàm_c(c, "qsort", ["con_trỏ", "kích_thước", "kích_thước", "con_trỏ"], "rỗng")
hàm so_sánh_dừng(a, b)
    in("trong")
    dừng_hẳn(3)
hết
in("trước")
qsort(ds, 3, 4, gọi_lại(so_sánh_dừng, ["con_trỏ", "con_trỏ"], "nguyên32"))
in("sau")
`
	prog, perr := parseSource(src)
	if perr != nil {
		t.Fatal(perr)
	}
	var buf bytes.Buffer
	flushOut()
	cu := stdout
	stdout = bufio.NewWriterSize(&buf, 64*1024)
	defer func() { flushOut(); stdout = cu }()
	it := newInterp()
	_, ex := it.runProgram(prog, false)
	flushOut()
	if ex == nil || ex.code != 3 || buf.String() != "trước\ntrong\n" {
		t.Fatalf("mã thoát %v, in ra %q", ex, buf.String())
	}
}
