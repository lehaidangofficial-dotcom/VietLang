package main

// Giai đoạn 15: kho gói chung (giống crates.io của Rust).
//
// Kho là một thư mục chỉ mục nằm trên mạng (mặc định: thư mục kho_goi/ trong kho mã VietLang
// trên GitHub), chỉ đọc qua https:
//
//	chi_muc.json                 {"gói": {"tên": {"mô_tả": "...", "mới_nhất": "1.2.0"}, ...}}
//	chi_muc/<tên>.json           {"tên": "...", "mô_tả": "...", "tác_giả": "...",
//	                              "phiên_bản": [{"số": "1.0.0", "nguồn": "https://...", "sha256": "..."}]}
//
// Mỗi phiên bản ghi sẵn mã băm sha256 của file gói: tải về không khớp mã băm thì không cài.
// Phiên bản đã đăng không bao giờ đổi nội dung (muốn sửa thì đăng phiên bản mới).
//
//	vietlang --goi tim <từ>                  tìm gói trong kho
//	vietlang --goi thong_tin <tên>           xem các phiên bản của gói
//	vietlang --goi cai <tên>[@phiên_bản]     cài từ kho (mặc định: phiên bản mới nhất)
//	vietlang --goi dang <file.viet> <tên> <phiên_bản> ["mô tả"]
//	                                         chuẩn bị gói để đăng lên kho

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const khoMacDinh = "https://raw.githubusercontent.com/lehaidangofficial-dotcom/VietLang/main/kho_goi"

// khoURL: địa chỉ kho (biến môi trường VIETLANG_KHO để dùng kho khác, phải là https://).
func khoURL() (string, error) {
	u := strings.TrimRight(strings.TrimSpace(os.Getenv("VIETLANG_KHO")), "/")
	if u == "" {
		return khoMacDinh, nil
	}
	if !strings.HasPrefix(strings.ToLower(u), "https://") {
		return "", fmt.Errorf("VIETLANG_KHO phải là địa chỉ https://")
	}
	return u, nil
}

// khoDoc: đọc file JSON trong kho.
func khoDoc(ten string) (*Dict, error) {
	goc, err := khoURL()
	if err != nil {
		return nil, err
	}
	data, err := goiFetch(goc + "/" + ten)
	if err != nil {
		return nil, err
	}
	v, ok := parseJSON(decodeSource(data))
	d, la := v.(*Dict)
	if !ok || !la {
		return nil, fmt.Errorf("%s trong kho không phải JSON hợp lệ", ten)
	}
	return d, nil
}

// khoPhienBan: một phiên bản đã đăng.
type khoPhienBan struct {
	so, nguon, sha256 string
}

// khoGoi: thông tin một gói trong kho.
func khoGoi(ten string) (moTa, tacGia string, pbs []khoPhienBan, err error) {
	if !isIdentifier(ten) {
		return "", "", nil, fmt.Errorf("tên gói '%s' không hợp lệ", ten)
	}
	d, err := khoDoc("chi_muc/" + ten + ".json")
	if err != nil {
		return "", "", nil, fmt.Errorf("không tìm thấy gói '%s' trong kho (%v)", ten, err)
	}
	moTa, tacGia = layChuoi(d, "mô_tả"), layChuoi(d, "tác_giả")
	v, _, _ := d.get("phiên_bản")
	ds, _ := v.(*List)
	if ds == nil {
		return "", "", nil, fmt.Errorf("gói '%s' trong kho không có phiên bản nào", ten)
	}
	for i := 0; i < ds.dai(); i++ {
		e, ok := ds.lay(i, nil).(*Dict)
		if !ok {
			continue
		}
		pb := khoPhienBan{layChuoi(e, "số"), layChuoi(e, "nguồn"), strings.ToLower(layChuoi(e, "sha256"))}
		if _, ok := tachPhienBan(pb.so); !ok || len(pb.sha256) != 64 ||
			!strings.HasPrefix(strings.ToLower(pb.nguon), "https://") {
			continue // mục hỏng: bỏ qua, không bao giờ cài thứ không có mã băm hay không qua https
		}
		pbs = append(pbs, pb)
	}
	if len(pbs) == 0 {
		return "", "", nil, fmt.Errorf("gói '%s' trong kho không có phiên bản hợp lệ nào", ten)
	}
	sort.SliceStable(pbs, func(i, j int) bool { return soSanhPhienBan(pbs[i].so, pbs[j].so) < 0 })
	return moTa, tacGia, pbs, nil
}

// tachPhienBan: "1.2.3" -> [1 2 3].
func tachPhienBan(s string) ([3]int, bool) {
	var r [3]int
	p := strings.Split(s, ".")
	if len(p) != 3 {
		return r, false
	}
	for i, x := range p {
		n, err := strconv.Atoi(x)
		if err != nil || n < 0 || n > 1<<30 || (len(x) > 1 && x[0] == '0') {
			return r, false
		}
		r[i] = n
	}
	return r, true
}

func soSanhPhienBan(a, b string) int {
	x, _ := tachPhienBan(a)
	y, _ := tachPhienBan(b)
	for i := range x {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// laTenKho: '--goi cai' với tên gói (không phải địa chỉ, không phải file) thì cài từ kho.
func laTenKho(src string) (ten, pb string, ok bool) {
	ten, pb, _ = strings.Cut(src, "@")
	if !isIdentifier(ten) || strings.ContainsAny(src, `/\`) {
		return "", "", false
	}
	if _, err := os.Stat(src); err == nil {
		return "", "", false // có file tên như vậy: cài từ file
	}
	if pb != "" {
		if _, ok := tachPhienBan(pb); !ok {
			return "", "", false
		}
	}
	return ten, pb, true
}

// khoChon: phiên bản sẽ cài (pb rỗng: mới nhất).
func khoChon(ten, pb string) (khoPhienBan, error) {
	_, _, pbs, err := khoGoi(ten)
	if err != nil {
		return khoPhienBan{}, err
	}
	if pb == "" {
		return pbs[len(pbs)-1], nil
	}
	for _, x := range pbs {
		if x.so == pb {
			return x, nil
		}
	}
	co := make([]string, len(pbs))
	for i, x := range pbs {
		co[i] = x.so
	}
	return khoPhienBan{}, fmt.Errorf("gói '%s' không có phiên bản %s (có: %s)", ten, pb, strings.Join(co, ", "))
}

func khoTim(tu string) int {
	d, err := khoDoc("chi_muc.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Không đọc được kho gói: %v\n", err)
		return 1
	}
	v, _, _ := d.get("gói")
	goi, _ := v.(*Dict)
	if goi == nil {
		fmt.Fprintln(os.Stderr, "Kho gói không có danh sách gói")
		return 1
	}
	tu = strings.ToLower(stripDiacritics(strings.TrimSpace(tu)))
	thay := 0
	for i, k := range goi.keys {
		ten := fmt.Sprint(k)
		e, _ := goi.vals[i].(*Dict)
		moTa, moi := "", ""
		if e != nil {
			moTa, moi = layChuoi(e, "mô_tả"), layChuoi(e, "mới_nhất")
		}
		if tu != "" && !strings.Contains(strings.ToLower(stripDiacritics(ten+" "+moTa)), tu) {
			continue
		}
		fmt.Printf("  %-20s %-8s %s\n", ten, moi, moTa)
		thay++
	}
	if thay == 0 {
		fmt.Println("Không có gói nào khớp.")
	}
	return 0
}

func khoThongTin(ten string) int {
	moTa, tacGia, pbs, err := khoGoi(ten)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("%s: %s\n", ten, moTa)
	if tacGia != "" {
		fmt.Printf("Tác giả: %s\n", tacGia)
	}
	fmt.Println("Phiên bản:")
	for i := len(pbs) - 1; i >= 0; i-- {
		fmt.Printf("  %-8s sha256 %s\n", pbs[i].so, pbs[i].sha256)
	}
	fmt.Printf("Cài: vietlang --goi cai %s\n", ten)
	return 0
}

// khoDang: chuẩn bị gói để đăng: kiểm tra mã, tính mã băm, viết sẵn file chỉ mục vào thư mục
// kho_goi_moi/ (chép vào thư mục kho_goi/ của kho mã VietLang rồi gửi yêu cầu gộp).
func khoDang(args []string) int {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "Cách dùng: vietlang --goi dang <file.viet> <tên> <phiên_bản> [\"mô tả\"]")
		return 2
	}
	file, ten, pb := args[0], args[1], args[2]
	moTa := strings.Join(args[3:], " ")
	if !isIdentifier(ten) {
		fmt.Fprintf(os.Stderr, "Tên gói '%s' không hợp lệ (viết liền, dùng _ thay dấu cách)\n", ten)
		return 2
	}
	if _, ok := tachPhienBan(pb); !ok {
		fmt.Fprintf(os.Stderr, "Phiên bản '%s' không hợp lệ (dạng 1.0.0)\n", pb)
		return 2
	}
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Không đọc được '%s'\n", file)
		return 1
	}
	if _, perr := parseSource(decodeSource(data)); perr != nil {
		fmt.Fprintf(os.Stderr, "'%s' không phải mã VietLang hợp lệ: %s\n", file, perr.Error())
		return 1
	}
	if code := chayKiemThuNeuCo(file, string(decodeSource(data))); code != 0 {
		return code
	}
	goc, err := khoURL()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	duongGoi := "goi/" + ten + "/" + pb + ".viet"
	moi := mkDict("số", pb, "nguồn", goc+"/"+duongGoi, "sha256", maBam(data))
	thuMuc := "kho_goi_moi"
	ct := filepath.Join(thuMuc, "chi_muc", ten+".json")
	// đã có file chỉ mục (gói đã đăng trước): thêm phiên bản mới vào đó
	d := mkDict("tên", ten, "mô_tả", moTa, "tác_giả", "")
	if raw, err := os.ReadFile(ct); err == nil {
		if v, ok := parseJSON(decodeSource(raw)); ok {
			if cu, ok := v.(*Dict); ok {
				d = cu
				if moTa != "" {
					d.set("mô_tả", moTa)
				}
			}
		}
	}
	v, _, _ := d.get("phiên_bản")
	ds, _ := v.(*List)
	if ds == nil {
		ds = &List{}
	}
	for i := 0; i < ds.dai(); i++ {
		if e, ok := ds.lay(i, nil).(*Dict); ok && layChuoi(e, "số") == pb {
			fmt.Fprintf(os.Stderr, "Phiên bản %s của '%s' đã có; phiên bản đã đăng không đổi được, hãy dùng số mới\n", pb, ten)
			return 1
		}
	}
	ds.them(moi)
	d.set("phiên_bản", ds)
	var sb strings.Builder
	dumpJSON(&sb, d, true, 0)
	for _, f := range []struct {
		p string
		b []byte
	}{{ct, []byte(sb.String() + "\n")}, {filepath.Join(thuMuc, filepath.FromSlash(duongGoi)), data}} {
		if err := os.MkdirAll(filepath.Dir(f.p), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "Không tạo được thư mục cho %s\n", f.p)
			return 1
		}
		if err := os.WriteFile(f.p, f.b, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "Không ghi được %s\n", f.p)
			return 1
		}
	}
	fmt.Printf("Đã chuẩn bị gói '%s' %s (sha256 %s) trong thư mục %s/.\n", ten, pb, maBam(data), thuMuc)
	fmt.Println("Để đăng: chép nội dung thư mục đó vào thư mục kho_goi/ của kho mã VietLang trên GitHub,")
	fmt.Println("thêm dòng sau vào mục \"gói\" của kho_goi/chi_muc.json, rồi gửi yêu cầu gộp (pull request):")
	var dong strings.Builder
	dumpJSON(&dong, mkDict("mô_tả", layChuoi(d, "mô_tả"), "mới_nhất", pb), false, 0)
	fmt.Printf("  %q: %s\n", ten, dong.String())
	return 0
}

// chayKiemThuNeuCo: gói có khối kiểm_thử thì phải đạt hết mới đăng.
func chayKiemThuNeuCo(file, src string) int {
	if !coKhoiKiemThu(src) {
		return 0
	}
	dat, loi := chayKiemThuFile(file, "")
	if loi > 0 {
		fmt.Fprintf(os.Stderr, "Gói còn %d kiểm thử lỗi (%d đạt); sửa xong mới đăng được\n", loi, dat)
		return 1
	}
	return 0
}
