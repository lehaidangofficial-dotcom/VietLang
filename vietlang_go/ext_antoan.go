package main

// Chế độ an toàn (VietLang 1.3): vietlang --an-toan chuong_trinh.viet
//
// Dùng khi chạy mã .viet của người khác mà mình chưa tin. Ở chế độ này chương trình:
//   - không được ghi, xóa file hay tạo thư mục;
//   - không được chạy chương trình khác, đọc biến môi trường;
//   - không được gọi DLL / thư viện C hay đọc, ghi bộ nhớ qua con trỏ;
//   - không được dùng mạng (HTTP, TCP, máy chủ web);
//   - chỉ được đọc file và nạp mô đun nằm trong thư mục của chương trình (kể cả thư mục con).
// Tính toán, chuỗi, danh sách, JSON, regex, luồng... vẫn dùng bình thường.

import (
	"os"
	"path/filepath"
	"strings"
)

var safeMode bool
var safeRoot string // thư mục được phép đọc (đã giải symlink)

// Hàm bị chặn hoàn toàn ở chế độ an toàn.
var safeBlocked = []string{
	"ghi_file", "thêm_vào_file", "ghi_byte", "ghi_wav", "xóa_file", "tạo_thư_mục",
	"chạy_lệnh", "biến_môi_trường",
	"nạp_dll", "gọi_dll", "đọc_chuỗi_con_trỏ",
	"nạp_thư_viện", "hàm_c", "gọi_lại", "đọc_bộ_nhớ", "ghi_bộ_nhớ", "đọc_cấu_trúc", "địa_chỉ",
	"http_lấy", "http_gửi", "http_yêu_cầu", "máy_chủ_http", "http_phục_vụ",
	"tcp_kết_nối", "tcp_lắng_nghe", "tcp_chấp_nhận",
	"chụp_cửa_sổ",
}

// Hàm chỉ được dùng với đường dẫn nằm trong thư mục chương trình (tham số đầu là đường dẫn).
var safePathArg = []string{"đọc_file", "đọc_byte", "file_tồn_tại", "danh_sách_file", "phát_âm_thanh", "đọc_wav", "thông_tin_wav"}

func setSafeRoot(dir string) {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	safeRoot = dir
}

// safePathOK: đường dẫn p có nằm trong thư mục được phép không (giải cả symlink để không lách được).
func safePathOK(p string) bool {
	if safeRoot == "" {
		return false
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return false
	}
	// giải symlink của phần đã tồn tại dài nhất trong đường dẫn
	real := abs
	rest := ""
	for {
		if r, err := filepath.EvalSymlinks(real); err == nil {
			real = filepath.Join(r, rest)
			break
		}
		parent := filepath.Dir(real)
		if parent == real {
			break
		}
		rest = filepath.Join(filepath.Base(real), rest)
		real = parent
	}
	rel, err := filepath.Rel(safeRoot, real)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}

// applySafeMode thay các hàm nguy hiểm bằng hàm báo lỗi rõ ràng.
func applySafeMode(it *Interp) {
	for _, name := range safeBlocked {
		v, ok := it.root.getLocalName(name)
		if !ok {
			continue
		}
		b, ok := v.(*Builtin)
		if !ok {
			continue
		}
		n := b.name
		b.fn = func(it *Interp, a []Value) Value {
			it.bfail("Hàm '%s' bị chặn ở chế độ an toàn (--an-toan)", n)
			return nil
		}
	}
	for _, name := range safePathArg {
		v, ok := it.root.getLocalName(name)
		if !ok {
			continue
		}
		b, ok := v.(*Builtin)
		if !ok {
			continue
		}
		n, orig := b.name, b.fn
		b.fn = func(it *Interp, a []Value) Value {
			p := "."
			if len(a) > 0 {
				p = it.needStr(a[0], n)
			}
			if _, inVfs := it.vfs[p]; !inVfs && !safePathOK(p) {
				it.bfail("Chế độ an toàn: '%s' chỉ được dùng file trong thư mục của chương trình, không được dùng '%s'", n, p)
			}
			return orig(it, a)
		}
	}
}

// safeModuleOK: ở chế độ an toàn chỉ nạp mô đun trong thư mục chương trình
// hoặc thư mục gói goi/ cạnh vietlang.exe.
func safeModuleOK(real string) bool {
	if safePathOK(real) {
		return true
	}
	if exe, err := os.Executable(); err == nil {
		g := filepath.Join(filepath.Dir(exe), goiDir)
		if r, err := filepath.EvalSymlinks(g); err == nil {
			g = r
		}
		if rel, err := filepath.Rel(g, real); err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			return true
		}
	}
	return false
}
