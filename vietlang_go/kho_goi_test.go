package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Giai đoạn 15: kho gói chung.

// Mọi mục trong thư mục kho_goi/ của kho mã phải đúng: file có đủ, đúng mã băm, đúng cú
// pháp, kiểm_thử trong gói đạt hết, nguồn trỏ đúng chỗ, chi_muc.json khớp.
func TestGiaiDoan15KhoTrongKhoMa(t *testing.T) {
	goc := filepath.Join("..", "kho_goi")
	raw, err := os.ReadFile(filepath.Join(goc, "chi_muc.json"))
	if err != nil {
		t.Fatal(err)
	}
	v, ok := parseJSON(decodeSource(raw))
	cm, _ := v.(*Dict)
	if !ok || cm == nil {
		t.Fatal("chi_muc.json không hợp lệ")
	}
	gv, _, _ := cm.get("gói")
	ds, _ := gv.(*Dict)
	if ds == nil || ds.size() == 0 {
		t.Fatal("chi_muc.json không có gói nào")
	}
	files, _ := filepath.Glob(filepath.Join(goc, "chi_muc", "*.json"))
	if len(files) != ds.size() {
		t.Fatalf("chi_muc.json có %d gói nhưng thư mục chi_muc có %d file", ds.size(), len(files))
	}
	for i, k := range ds.keys {
		ten := k.(string)
		e, _ := ds.vals[i].(*Dict)
		raw, err := os.ReadFile(filepath.Join(goc, "chi_muc", ten+".json"))
		if err != nil || e == nil {
			t.Fatalf("thiếu chỉ mục của gói %s", ten)
		}
		v, _ := parseJSON(decodeSource(raw))
		d, _ := v.(*Dict)
		if d == nil || layChuoi(d, "tên") != ten {
			t.Fatalf("chỉ mục của %s sai tên", ten)
		}
		pv, _, _ := d.get("phiên_bản")
		pbs, _ := pv.(*List)
		if pbs == nil || pbs.dai() == 0 {
			t.Fatalf("%s không có phiên bản", ten)
		}
		moiNhat := ""
		for j := 0; j < pbs.dai(); j++ {
			p, _ := pbs.lay(j, nil).(*Dict)
			so := layChuoi(p, "số")
			if _, ok := tachPhienBan(so); !ok {
				t.Fatalf("%s: phiên bản %q không hợp lệ", ten, so)
			}
			duong := "goi/" + ten + "/" + so + ".viet"
			if layChuoi(p, "nguồn") != khoMacDinh+"/"+duong {
				t.Fatalf("%s %s: nguồn phải là %s", ten, so, khoMacDinh+"/"+duong)
			}
			f := filepath.Join(goc, filepath.FromSlash(duong))
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("%s %s: thiếu file %s", ten, so, duong)
			}
			if maBam(data) != layChuoi(p, "sha256") {
				t.Fatalf("%s %s: mã băm không khớp", ten, so)
			}
			if _, perr := parseSource(decodeSource(data)); perr != nil {
				t.Fatalf("%s %s: lỗi cú pháp %s", ten, so, perr.Error())
			}
			if coKhoiKiemThu(string(decodeSource(data))) {
				if dat, loi := chayKiemThuFile(f, ""); loi > 0 || dat == 0 {
					t.Fatalf("%s %s: %d kiểm thử lỗi, %d đạt", ten, so, loi, dat)
				}
			}
			if moiNhat == "" || soSanhPhienBan(so, moiNhat) > 0 {
				moiNhat = so
			}
		}
		if layChuoi(e, "mới_nhất") != moiNhat {
			t.Fatalf("chi_muc.json: %s mới nhất phải là %s", ten, moiNhat)
		}
	}
}

// khoThu: máy chủ https thử, phục vụ một kho có gói 'tinh' hai phiên bản.
func khoThu(t *testing.T, sua func(path string, b []byte) []byte) (*httptest.Server, map[string]string) {
	t.Helper()
	noi := map[string]string{
		"/goi/tinh/1.0.0.viet": "hàm hai()\n    trả về 2\nhết\n",
		"/goi/tinh/1.1.0.viet": "hàm hai()\n    trả về 2\nhết\nhàm ba()\n    trả về 3\nhết\n",
	}
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b []byte
		switch r.URL.Path {
		case "/chi_muc.json":
			b = []byte(`{"gói": {"tinh": {"mô_tả": "tính toán thử", "mới_nhất": "1.1.0"}}}`)
		case "/chi_muc/tinh.json":
			b = []byte(`{"tên": "tinh", "mô_tả": "tính toán thử", "phiên_bản": [` +
				`{"số": "1.0.0", "nguồn": "` + srv.URL + `/goi/tinh/1.0.0.viet", "sha256": "` + maBam([]byte(noi["/goi/tinh/1.0.0.viet"])) + `"},` +
				`{"số": "1.1.0", "nguồn": "` + srv.URL + `/goi/tinh/1.1.0.viet", "sha256": "` + maBam([]byte(noi["/goi/tinh/1.1.0.viet"])) + `"},` +
				`{"số": "9.9.9", "nguồn": "http://khong-an-toan/x.viet", "sha256": "` + strings.Repeat("0", 64) + `"}]}`)
		default:
			s, ok := noi[r.URL.Path]
			if !ok {
				http.NotFound(w, r)
				return
			}
			b = []byte(s)
		}
		if sua != nil {
			b = sua(r.URL.Path, b)
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	cu := goiHTTP
	goiHTTP = srv.Client()
	t.Cleanup(func() { goiHTTP = cu })
	t.Setenv("VIETLANG_KHO", srv.URL)
	t.Chdir(t.TempDir())
	return srv, noi
}

func TestGiaiDoan15CaiTuKho(t *testing.T) {
	_, noi := khoThu(t, nil)
	if code := goiCmd([]string{"tim", "tính"}); code != 0 {
		t.Fatalf("tim: mã %d", code)
	}
	if code := goiCmd([]string{"thong_tin", "tinh"}); code != 0 {
		t.Fatalf("thong_tin: mã %d", code)
	}
	// mặc định cài bản mới nhất hợp lệ (bản 9.9.9 không qua https bị bỏ qua)
	if code := goiCmd([]string{"cai", "tinh"}); code != 0 {
		t.Fatalf("cai: mã %d", code)
	}
	data, err := os.ReadFile(filepath.Join(goiDir, "tinh.viet"))
	if err != nil || string(data) != noi["/goi/tinh/1.1.0.viet"] {
		t.Fatalf("cài sai nội dung: %q", data)
	}
	e, _, _ := goiLoad().get("tinh")
	if d, _ := e.(*Dict); d == nil || layChuoi(d, "phiên_bản") != "1.1.0" || layChuoi(d, "kho") != "tinh" {
		t.Fatalf("goi.json không ghi phiên bản: %v", e)
	}
	// cài đúng một phiên bản
	if code := goiCmd([]string{"cai", "tinh@1.0.0"}); code != 0 {
		t.Fatalf("cai @1.0.0: mã %d", code)
	}
	data, _ = os.ReadFile(filepath.Join(goiDir, "tinh.viet"))
	if string(data) != noi["/goi/tinh/1.0.0.viet"] {
		t.Fatal("không cài đúng phiên bản 1.0.0")
	}
	// cập nhật lên bản mới nhất
	if code := goiCmd([]string{"cap_nhat"}); code != 0 {
		t.Fatalf("cap_nhat: mã %d", code)
	}
	data, _ = os.ReadFile(filepath.Join(goiDir, "tinh.viet"))
	if string(data) != noi["/goi/tinh/1.1.0.viet"] {
		t.Fatal("cap_nhat không lên bản 1.1.0")
	}
	// trong dự án: ghi vào vietlang.json kèm mã băm, máy khác cài lại đúng nội dung
	os.WriteFile(duAnFile, []byte(`{"tên": "da", "chính": "chinh.viet", "phụ_thuộc": {}}`), 0o644)
	if code := goiCmd([]string{"cai", "tinh@1.0.0"}); code != 0 {
		t.Fatalf("cai trong dự án: mã %d", code)
	}
	raw, _ := os.ReadFile(duAnFile)
	if !strings.Contains(string(raw), maBam([]byte(noi["/goi/tinh/1.0.0.viet"]))) || !strings.Contains(string(raw), "1.0.0.viet") {
		t.Fatalf("vietlang.json không khóa đúng phiên bản: %s", raw)
	}
	os.RemoveAll(goiDir)
	if code := goiCmd([]string{"cai"}); code != 0 {
		t.Fatalf("cài lại thư viện dự án: mã %d", code)
	}
	data, _ = os.ReadFile(filepath.Join(goiDir, "tinh.viet"))
	if string(data) != noi["/goi/tinh/1.0.0.viet"] {
		t.Fatal("cài lại dự án không ra đúng phiên bản đã khóa")
	}
	// phiên bản không có, gói không có
	if goiCmd([]string{"cai", "tinh@2.0.0"}) == 0 || goiCmd([]string{"cai", "khong_co"}) == 0 {
		t.Fatal("phải báo lỗi khi không có phiên bản / gói")
	}
}

func TestGiaiDoan15TuChoiNoiDungBiTrao(t *testing.T) {
	khoThu(t, func(p string, b []byte) []byte {
		if strings.HasPrefix(p, "/goi/") {
			return append(b, []byte("in(\"bị tráo\")\n")...)
		}
		return b
	})
	if goiCmd([]string{"cai", "tinh"}) == 0 {
		t.Fatal("phải từ chối gói có mã băm không khớp")
	}
	if _, err := os.Stat(filepath.Join(goiDir, "tinh.viet")); err == nil {
		t.Fatal("gói bị tráo vẫn được ghi ra đĩa")
	}
}

func TestGiaiDoan15KhoPhaiHttps(t *testing.T) {
	t.Setenv("VIETLANG_KHO", "http://vi-du.vn/kho")
	if _, err := khoURL(); err == nil {
		t.Fatal("kho http:// phải bị từ chối")
	}
	for _, x := range []struct {
		s  string
		ok bool
	}{{"1.0.0", true}, {"10.2.33", true}, {"1.0", false}, {"01.0.0", false}, {"1.a.0", false}, {"-1.0.0", false}} {
		if _, ok := tachPhienBan(x.s); ok != x.ok {
			t.Fatalf("tachPhienBan(%q) = %v", x.s, ok)
		}
	}
	if soSanhPhienBan("1.10.0", "1.9.9") <= 0 {
		t.Fatal("1.10.0 phải mới hơn 1.9.9")
	}
}

func TestGiaiDoan15DangGoi(t *testing.T) {
	t.Chdir(t.TempDir())
	os.WriteFile("a.viet", []byte("hàm f()\n    trả về 1\nhết\nkiểm_thử \"f\"\n    khẳng_định_bằng(f(), 1)\nhết\n"), 0o644)
	os.WriteFile("hong.viet", []byte("hàm f()\n    trả về 1\nhết\nkiểm_thử \"f\"\n    khẳng_định_bằng(f(), 2)\nhết\n"), 0o644)
	if code := goiCmd([]string{"dang", "a.viet", "goi_a", "1.0.0", "thử"}); code != 0 {
		t.Fatalf("dang: mã %d", code)
	}
	for _, f := range []string{"kho_goi_moi/chi_muc/goi_a.json", "kho_goi_moi/goi/goi_a/1.0.0.viet"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("thiếu %s", f)
		}
	}
	if goiCmd([]string{"dang", "a.viet", "goi_a", "1.0.0"}) == 0 {
		t.Fatal("đăng lại cùng phiên bản phải bị từ chối")
	}
	if goiCmd([]string{"dang", "a.viet", "goi_a", "1.1.0"}) != 0 {
		t.Fatal("đăng phiên bản mới phải được")
	}
	if goiCmd([]string{"dang", "hong.viet", "goi_b", "1.0.0"}) == 0 {
		t.Fatal("gói có kiểm thử lỗi không được đăng")
	}
}
