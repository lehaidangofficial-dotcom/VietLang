package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// chayKiemThuNguon: chạy mã ở chế độ --kiem-thu, trả về thông báo của từng kiểm thử ("" = đạt).
func chayKiemThuNguon(t *testing.T, src string) map[string]string {
	t.Helper()
	prog, perr := parseSource(src)
	if perr != nil {
		t.Fatalf("lỗi cú pháp: %v", perr)
	}
	it := newInterp()
	it.cheDoKiemThu = true
	if verr, _ := it.runProgram(prog, false); verr != nil {
		t.Fatalf("lỗi chạy: %v", verr)
	}
	out := map[string]string{}
	for _, tc := range it.dsKiemThu {
		msg, _ := it.chayMotKiemThu(tc)
		out[tc.ten] = msg
	}
	return out
}

func TestGiaiDoan4KiemThu(t *testing.T) {
	src := `hàm cộng(a, b)
    trả về a + b
hết
kiểm_thử "đạt"
    khẳng_định_bằng(cộng(1, 2), 3)
    khẳng_định(đúng)
    khẳng_định_khác(1, 2)
    khẳng_định_gần(0.1 + 0.2, 0.3)
    đặt m = khẳng_định_lỗi(hàm() trả về [1][5] hết, "chỉ số")
    khẳng_định(độ_dài(m) > 0)
hết
kiểm_thử "bằng sai"
    khẳng_định_bằng(cộng(1, 2), 4, "phép cộng")
hết
kiểm_thử "sai"
    khẳng_định(1 > 2, "so sánh")
hết
kiểm_thử "không lỗi"
    khẳng_định_lỗi(hàm() trả về 1 hết)
hết
kiểm_thử "gần sai"
    khẳng_định_gần(1, 1.1)
hết
kiểm_thử "thất bại"
    trả về thất_bại("hỏng")
hết
kiểm_thử "dấu hỏi"
    đặt x = thất_bại("x")?
hết
kiểm_thử "lỗi chạy"
    đặt d = {}
    in(d["không có"])
hết
kiểm_thử "biến riêng"
    đặt z = 1
hết
kiểm_thử "biến riêng 2"
    khẳng_định_bằng(loại(z), "rỗng")
hết`
	kq := chayKiemThuNguon(t, strings.Replace(src, `khẳng_định_bằng(loại(z), "rỗng")`, `khẳng_định_lỗi(hàm() trả về z hết)`, 1))
	want := map[string]string{
		"đạt":          "",
		"bằng sai":     "Khẳng định bằng sai: phép cộng",
		"sai":          "Khẳng định sai: so sánh",
		"không lỗi":    "mong đợi có lỗi",
		"gần sai":      "Khẳng định gần sai",
		"thất bại":     `thất_bại("hỏng")`,
		"dấu hỏi":      `thất_bại("x")`,
		"lỗi chạy":     "không có",
		"biến riêng":   "",
		"biến riêng 2": "",
	}
	if len(kq) != len(want) {
		t.Fatalf("cần %d kiểm thử, có %d: %v", len(want), len(kq), kq)
	}
	for ten, w := range want {
		got, ok := kq[ten]
		if !ok || (w == "" && got != "") || (w != "" && !strings.Contains(got, w)) {
			t.Errorf("kiểm thử %q: nhận %q, cần %q", ten, got, w)
		}
	}
	// Chạy bình thường: bỏ qua các khối kiểm_thử (kể cả khối sẽ lỗi)
	if err := runSrc(t, src); err != nil {
		t.Errorf("chạy bình thường không được lỗi: %v", err)
	}
}

func TestGiaiDoan4KiemThuTenVanDung(t *testing.T) {
	for _, src := range []string{
		"đặt kiểm_thử = 1\nkiểm_thử = kiểm_thử + 1\nin(kiểm_thử)",
		"hàm kiem_thu(x)\n trả về x\nhết\nin(kiem_thu(\"a\"))",
	} {
		if err := runSrc(t, src); err != nil {
			t.Errorf("mã:\n%s\nkhông được lỗi, nhận: %v", src, err)
		}
	}
	if _, err := parseSource("kiểm_thử \"a\"\n đặt x: số = \"b\"\nhết"); err == nil || !strings.Contains(err.Msg, "khai báo kiểu số") {
		t.Errorf("kiểm tra kiểu phải xét cả thân kiểm_thử, nhận: %v", err)
	}
}

func TestGiaiDoan4DinhDangGiuNguyenVidu(t *testing.T) {
	var files []string
	for _, d := range []string{"../vi_du", "../tests"} {
		files = append(files, timFileViet(d)...)
	}
	if len(files) < 10 {
		t.Fatalf("chỉ thấy %d file", len(files))
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(data)
		// đã đúng định dạng: không đổi
		out, verr := dinhDang(src)
		if verr != nil {
			t.Errorf("%s: %v", f, verr)
			continue
		}
		if out != src {
			t.Errorf("%s: mã mẫu bị đổi khi định dạng", f)
		}
		// bỏ hết thụt lề rồi định dạng lại: phải ra đúng bản gốc
		var flat []string
		for _, ln := range strings.Split(src, "\n") {
			flat = append(flat, strings.TrimLeft(ln, " \t"))
		}
		if !strings.Contains(src, `"""`) && !strings.Contains(src, `'''`) {
			if out, _ := dinhDang(strings.Join(flat, "\n")); out != src {
				t.Errorf("%s: định dạng lại bản bỏ thụt lề không ra bản gốc", f)
			}
		}
	}
}

func TestGiaiDoan4DinhDang(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"nếu đúng thì\nin(1)   \nkhác\n  in(2)\nhết\n", "nếu đúng thì\n    in(1)\nkhác\n    in(2)\nhết\n"},
		{"hàm f(x)\nkhớp x\ntrường_hợp 1 thì\nin(1)\ntrường_hợp 2 thì in(2)\nkhác\nin(3)\nhết\nhết", "hàm f(x)\n    khớp x\n        trường_hợp 1 thì\n            in(1)\n        trường_hợp 2 thì in(2)\n        khác\n            in(3)\n    hết\nhết"},
		{"chọn 1\ntrường_hợp 1 thì\nin(1)\nhết", "chọn 1\ntrường_hợp 1 thì\n    in(1)\nhết"},
		{"đặt s = \"\"\"\n   giữ   \n\"\"\"   \nin(s)", "đặt s = \"\"\"\n   giữ   \n\"\"\"   \nin(s)"},
		{"lặp i từ 1 đến 2 làm\nf(i, hàm()\nin(1)\nhết)\nhết", "lặp i từ 1 đến 2 làm\n    f(i, hàm()\n        in(1)\n    hết)\nhết"},
		{"đặt a = [1,\n2,\n[3,\n4]]", "đặt a = [1,\n    2,\n    [3,\n        4]]"},
		{"lớp A\nhàm f()\n# chú thích\ntrả về 1\nhết\nhết", "lớp A\n    hàm f()\n        # chú thích\n        trả về 1\n    hết\nhết"},
		{"giao_diện G\nhàm a()\nhàm b()\ntrả về 1\nhết\nhết", "giao_diện G\n    hàm a()\n    hàm b()\n        trả về 1\n    hết\nhết"},
		{"thử\nin(1)\nbắt e\nin(e)\nhết\r\n", "thử\n    in(1)\nbắt e\n    in(e)\nhết\r\n"},
		{"nếu 1 thì\r\nin(1)\r\nhết\r\n", "nếu 1 thì\r\n    in(1)\r\nhết\r\n"},
		{"\uFEFFnếu 1 thì\nin(1)\nhết", "\uFEFFnếu 1 thì\n    in(1)\nhết"},
	} {
		got, err := dinhDang(c.in)
		if err != nil {
			t.Errorf("%q: lỗi %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("định dạng %q\nnhận:\n%s\ncần:\n%s", c.in, got, c.want)
		}
		if again, _ := dinhDang(got); again != got {
			t.Errorf("định dạng hai lần phải như một lần: %q", got)
		}
	}
	if _, err := dinhDang("nếu đúng thì\nin(1)\n"); err == nil {
		t.Error("mã sai cú pháp phải báo lỗi, không định dạng")
	}
}

func TestGiaiDoan4DuAn(t *testing.T) {
	cu, _ := os.Getwd()
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cu)
	if code := taoDuAnCmd([]string{"vd"}); code != 0 {
		t.Fatalf("tạo dự án: mã %d", code)
	}
	if code := taoDuAnCmd([]string{"vd"}); code == 0 {
		t.Error("tạo đè dự án đã có phải báo lỗi")
	}
	if err := os.Chdir(filepath.Join(dir, "vd")); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"vietlang.json", "chinh.viet", "thu_vien.viet", ".gitignore"} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("thiếu %s", f)
		}
	}
	if code := chayDuAnCmd(nil); code != 0 {
		t.Errorf("--chay: mã %d", code)
	}
	if code := kiemThuCmd(nil); code != 0 {
		t.Errorf("--kiem-thu: mã %d", code)
	}
	if code := dinhDangCmd([]string{"--kiem"}); code != 0 {
		t.Errorf("--dinh-dang --kiem: mã %d", code)
	}
	// thư viện dùng kèm: ghi vào vietlang.json, khóa mã băm, tự cài lại khi chạy
	goc := filepath.Join(dir, "toan.viet")
	os.WriteFile(goc, []byte("hàm nhân(a, b)\n    trả về a * b\nhết\n"), 0o644)
	if code := goiCmd([]string{"cai", goc}); code != 0 {
		t.Fatalf("--goi cai: mã %d", code)
	}
	d, err := docDuAn()
	if err != nil {
		t.Fatal(err)
	}
	ent, ok, _ := phuThuoc(d).get("toan")
	e, _ := ent.(*Dict)
	if !ok || e == nil || len(layChuoi(e, "sha256")) != 64 {
		t.Fatalf("vietlang.json chưa ghi thư viện: %v", d)
	}
	os.RemoveAll(goiDir)
	if code := goiCmd([]string{"cai"}); code != 0 {
		t.Errorf("--goi cai (cài đủ thư viện dự án): mã %d", code)
	}
	if _, err := os.Stat(filepath.Join(goiDir, "toan.viet")); err != nil {
		t.Error("chưa cài lại thư viện")
	}
	// nguồn bị đổi: mã băm không khớp, không cài
	os.RemoveAll(goiDir)
	os.WriteFile(goc, []byte("hàm nhân(a, b)\n    trả về 0\nhết\n"), 0o644)
	if code := chayDuAnCmd(nil); code == 0 {
		t.Error("nguồn thư viện bị đổi thì --chay phải dừng")
	}
	if code := goiCmd([]string{"go", "toan"}); code == 0 {
		t.Error("gỡ gói chưa cài phải báo lỗi")
	}
}
