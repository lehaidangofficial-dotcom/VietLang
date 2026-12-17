package main

// Kiểm thử Go cho bộ thông dịch: chạy bằng  go test ./...
// Thêm kiểm thử fuzz:                       go test -fuzz=FuzzParse -fuzztime=60s

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// runSrc chạy một đoạn mã và trả về lỗi VietLang (nếu có).
func runSrc(t *testing.T, src string) *VietError {
	t.Helper()
	prog, perr := parseSource(src)
	if perr != nil {
		return perr
	}
	it := newInterp()
	verr, _ := it.runProgram(prog, false)
	return verr
}

// evalStr tính một biểu thức và trả về chuỗi hiển thị.
func evalStr(t *testing.T, setup, expr string) string {
	t.Helper()
	prog, perr := parseSource(setup + "\nđặt __kq = chuỗi(" + expr + ")\n")
	if perr != nil {
		t.Fatalf("lỗi cú pháp: %v", perr)
	}
	it := newInterp()
	if verr, _ := it.runProgram(prog, false); verr != nil {
		t.Fatalf("lỗi chạy: %v", verr)
	}
	v, _ := it.globals.getLocalName("__kq")
	s, _ := v.(string)
	return s
}

func TestDeepNestingIsAnErrorNotACrash(t *testing.T) {
	for _, src := range []string{
		"đặt a = " + strings.Repeat("[", 200000) + strings.Repeat("]", 200000),
		"đặt a = " + strings.Repeat("-", 200000) + "1",
		"đặt a = " + strings.Repeat("không ", 200000) + "đúng",
		"in(" + strings.Repeat("(", 200000) + "1" + strings.Repeat(")", 200000) + ")",
		strings.Repeat("nếu đúng thì\n", 50000) + strings.Repeat("hết\n", 50000),
	} {
		_, err := parseSource(src)
		if err == nil || !strings.Contains(err.Msg, "lồng nhau quá sâu") {
			t.Fatalf("cần lỗi 'lồng nhau quá sâu', nhận: %v", err)
		}
	}
	// lồng vừa phải vẫn chạy bình thường
	if err := runSrc(t, "đặt a = "+strings.Repeat("[", 300)+strings.Repeat("]", 300)); err != nil {
		t.Fatal(err)
	}
}

func TestCyclicValues(t *testing.T) {
	setup := "đặt a = [1]\nthêm(a, a)\nđặt d = {}\nd[\"x\"] = d\nđặt b = [1]\nthêm(b, b)"
	if got := evalStr(t, setup, "a"); got != "[1, [...]]" {
		t.Fatalf("in danh sách vòng: %q", got)
	}
	if got := evalStr(t, setup, "d"); got != `{"x": {...}}` {
		t.Fatalf("in từ điển vòng: %q", got)
	}
	if got := evalStr(t, setup, "a == b"); got != "đúng" {
		t.Fatalf("so sánh danh sách vòng: %q", got)
	}
	if err := runSrc(t, setup+"\njson_ghi(a)"); err == nil {
		t.Fatal("json_ghi danh sách vòng phải báo lỗi")
	}
}

func TestIncDec(t *testing.T) {
	setup := "đặt x = 5\nx++\nx++ # chú thích\nx--\nđặt ds = [1, 2]\nds[1]++"
	if got := evalStr(t, setup, "x"); got != "6" {
		t.Fatalf("x++: %q", got)
	}
	if got := evalStr(t, setup, "ds"); got != "[1, 3]" {
		t.Fatalf("ds[1]++: %q", got)
	}
	// nghĩa cũ giữ nguyên: a--b là a trừ âm b
	if got := evalStr(t, "đặt a = 5\nđặt b = 3", "a--b"); got != "8" {
		t.Fatalf("a--b: %q", got)
	}
	if got := evalStr(t, "đặt a = 5", "tổng([a--1,\n 2])"); got != "8" {
		t.Fatalf("a-- trong ngoặc: %q", got)
	}
	if err := runSrc(t, "5++"); err == nil {
		t.Fatal("5++ phải báo lỗi")
	}
}

func TestClassFields(t *testing.T) {
	setup := `
lớp Đếm
    đặt n = 0
    đặt ds = []
    đặt ghi_chú
    hàm tăng()
        này.n++
        thêm(này.ds, này.n)
    hết
hết
lớp Con kế_thừa Đếm
    đặt tên = "con"
    hàm khởi_tạo(t)
        này.tên = t
    hết
hết
đặt a = Đếm()
đặt b = Đếm()
a.tăng()
a.tăng()
b.tăng()
đặt c = Con("bé")
c.tăng()`
	if got := evalStr(t, setup, "[a.n, a.ds, b.n, b.ds, a.ghi_chú]"); got != "[2, [1, 2], 1, [1], rỗng]" {
		t.Fatalf("thuộc tính lớp: %q", got)
	}
	if got := evalStr(t, setup, "[c.tên, c.n]"); got != `["bé", 1]` {
		t.Fatalf("thuộc tính lớp cha: %q", got)
	}
}

func TestSetPESubsystem(t *testing.T) {
	b := make([]byte, 512)
	b[0], b[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(b[0x3c:], 0x80)
	copy(b[0x80:], "PE\x00\x00")
	binary.LittleEndian.PutUint16(b[0x80+24:], 0x20b)
	binary.LittleEndian.PutUint16(b[0x80+24+68:], 3)
	if !setPESubsystem(b, true) || binary.LittleEndian.Uint16(b[0x80+24+68:]) != 2 {
		t.Fatal("không đặt được hệ con GUI")
	}
	if !setPESubsystem(b, false) || binary.LittleEndian.Uint16(b[0x80+24+68:]) != 3 {
		t.Fatal("không đặt lại được hệ con console")
	}
	if setPESubsystem([]byte("ELF....."), true) {
		t.Fatal("file không phải PE thì không được sửa")
	}
	bad := append([]byte(nil), b...)
	binary.LittleEndian.PutUint32(bad[0x3c:], 0xFFFFFFF0)
	if setPESubsystem(bad, true) {
		t.Fatal("tiêu đề PE hỏng thì không được sửa")
	}
}

func TestUsesGUI(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Skip("không có file ví dụ")
		}
		return decodeSource(b)
	}
	if !usesGUI(read("../vi_du/giao_dien.viet")) {
		t.Fatal("giao_dien.viet phải được nhận là chương trình giao diện")
	}
	if usesGUI(read("../vi_du/vidu.viet")) {
		t.Fatal("vidu.viet không phải chương trình giao diện")
	}
	if !usesGUI("tao cua so \"A\"\n") {
		t.Fatal("viết không dấu cũng phải nhận ra")
	}
}

func TestSafeMode(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("ok"), 0o644)
	outside := filepath.Join(t.TempDir(), "b.txt")
	os.WriteFile(outside, []byte("bí mật"), 0o644)
	old, oldRoot := safeMode, safeRoot
	safeMode = true
	setSafeRoot(dir)
	defer func() { safeMode, safeRoot = old, oldRoot }()

	if !safePathOK(filepath.Join(dir, "a.txt")) || !safePathOK(filepath.Join(dir, "chua_co", "x")) {
		t.Fatal("file trong thư mục chương trình phải được phép")
	}
	if safePathOK(outside) || safePathOK(filepath.Join(dir, "..", filepath.Base(filepath.Dir(outside)), "b.txt")) {
		t.Fatal("file ngoài thư mục chương trình phải bị chặn")
	}
	link := filepath.Join(dir, "lien_ket")
	if os.Symlink(outside, link) == nil && safePathOK(link) {
		t.Fatal("liên kết tượng trưng trỏ ra ngoài phải bị chặn")
	}
	q := func(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }
	for _, src := range []string{
		"ghi_file(" + q(filepath.Join(dir, "x.txt")) + ", \"1\")",
		"xóa_file(" + q(filepath.Join(dir, "a.txt")) + ")",
		"chạy_lệnh(\"echo hi\")",
		"biến_môi_trường(\"PATH\")",
		"http_lấy(\"https://example.com\")",
		"tcp_kết_nối(\"example.com:80\")",
		"đọc_file(" + q(outside) + ")",
		"nạp_thư_viện(\"c\")",
		"nap_thu_vien(\"c\")",
		"hàm_c(1, \"abs\", [], \"rỗng\")",
		"gọi_lại(in, [], \"rỗng\")",
		"đọc_bộ_nhớ(1, \"nguyên8\")",
		"ghi_bộ_nhớ(1, \"nguyên8\", 0)",
		"đọc_cấu_trúc(1, 1)",
		"địa_chỉ(mảng_số(\"byte\", 1))",
	} {
		err := runSrc(t, src)
		if err == nil || !strings.Contains(err.Msg, "an toàn") {
			t.Fatalf("%s: cần bị chặn, nhận: %v", src, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "x.txt")); err == nil {
		t.Fatal("file không được phép tạo ra")
	}
	if err := runSrc(t, "đọc_file("+q(filepath.Join(dir, "a.txt"))+")"); err != nil {
		t.Fatal(err)
	}
}

func TestGoiVerify(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "goi") // gói luôn nằm trong thư mục "goi"
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "goi_thu.viet")
	data := []byte("in(1)\n")
	os.WriteFile(p, data, 0o644)
	idx := `{"goi_thu": {"nguồn": "x", "sha256": "4f4b8e1c2b7a7ba8b6c3b9a0bd2f1e1f4d8c4a3a8f6b4e7ad1c7c3d1e8a5f0b2"}}`
	os.WriteFile(filepath.Join(dir, "goi.json"), []byte(idx), 0o644)
	if msg := goiVerify(p, data); !strings.Contains(msg, "bị thay đổi") {
		t.Fatalf("mã băm sai phải bị phát hiện: %q", msg)
	}
	h := sha256.Sum256(data)
	idx = `{"goi_thu": {"nguồn": "x", "sha256": "` + hex.EncodeToString(h[:]) + `"}}`
	os.WriteFile(filepath.Join(dir, "goi.json"), []byte(idx), 0o644)
	if msg := goiVerify(p, data); msg != "" {
		t.Fatalf("mã băm đúng thì không báo lỗi: %q", msg)
	}
	os.Remove(filepath.Join(dir, "goi.json"))
	if msg := goiVerify(p, data); msg != "" {
		t.Fatalf("gói không có trong goi.json thì bỏ qua: %q", msg)
	}
}

func TestGoiFetchRejectsHTTP(t *testing.T) {
	if _, err := goiFetch("http://example.com/a.viet"); err == nil {
		t.Fatal("http:// phải bị từ chối")
	}
}

func TestPayloadRoundTrip(t *testing.T) {
	files := []packFile{{"__main__", []byte("in(1)")}, {"lib/a.viet", []byte("đặt x = 1")}}
	got, ok := decodeArchive(encodeArchive(files))
	if !ok || len(got) != 2 || got[1].name != "lib/a.viet" || string(got[1].data) != "đặt x = 1" {
		t.Fatal("đóng gói / mở gói sai")
	}
	if _, ok := decodeArchive([]byte{0xff, 0xff, 0xff, 0x7f, 1, 2}); ok {
		t.Fatal("dữ liệu hỏng phải bị từ chối")
	}
}

// FuzzParse: mã nguồn bất kỳ không bao giờ được làm sập bộ phân tích cú pháp
// (chỉ được trả về lỗi VietLang có thông báo).
func FuzzParse(f *testing.F) {
	for _, p := range []string{"../vi_du/vidu.viet", "../vi_du/vidu_nang_cao.viet", "../vi_du/giao_dien.viet", "../vi_du/thu_vien.viet"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Add("đặt x = [1, {\"a\": (2 + 3) ** -1}]\nx[0]++\n")
	f.Add("lớp A\n đặt n = 1\n hàm f()\n trả về này.n\n hết\nhết\n")
	for _, p := range []string{"../tests/t8_kieu.viet", "../tests/t9_liet_ke_khop.viet"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Add("giao_diện G kế_thừa H\n hàm a(x: số): số\n hàm b()\n  trả về 1\n hết\nhết\nlớp L thực_hiện G, H\nhết\nhàm f[T: G, U](x: danh_sách[T], y: U?): T\nhết\n")
	f.Add("kiểu_liệt_kê A\n X(v: số)\n Y\nhết\nkhớp A.Y\n trường_hợp A.X(_), -1 đến 2 nếu đúng thì in(1)\n khác in(2)\nhết\nhằng K = 1 ?? 2\n")
	f.Add("đặt d: từ_điển[chuỗi, danh_sách[số?]] | rỗng = {}\nhàm f(a: nguyên, b): số -> số\nhết\n")
	f.Add("kiểm_thử \"a b\"\n khẳng_định_bằng(1, 1)\n khẳng_định_lỗi(hàm() trả về [1][2] hết)\nhết\nđặt kiểm_thử = 1\n")
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = parseSource(src)
		// trình định dạng: không được sập, và định dạng lần hai không đổi gì
		if !utf8.ValidString(src) {
			return
		}
		if a, err := dinhDang(src); err == nil {
			if b, err2 := dinhDang(a); err2 != nil || b != a {
				t.Fatalf("định dạng không ổn định:\n%q\n->\n%q\n->\n%q", src, a, b)
			}
		}
	})
}
