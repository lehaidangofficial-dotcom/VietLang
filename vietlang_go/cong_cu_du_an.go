package main

// Giai đoạn 4: bộ công cụ như Cargo.
//   - khối 'kiểm_thử "tên" ... hết' + lệnh --kiem-thu, các hàm khẳng_định...
//   - --dinh-dang: sắp lại thụt lề (chỉ đổi khoảng trắng đầu / cuối dòng, kiểm lại bằng bộ tách từ)
//   - dự án: vietlang.json, --tao-du-an, --chay, ghi thư viện dùng kèm khi --goi cai

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ---------------------------------------------------------------- kiểm_thử
type TestDef struct {
	line int
	name string
	body []Stmt
	info *FnInfo
}

type kiemThuCa struct {
	ten  string
	line int
	f    *Func
}

// kiemThuDef: 'kiểm_thử "tên"' rồi xuống dòng. Dạng khác (vd: kiểm_thử = 1) vẫn là câu lệnh thường.
func (ps *Parser) kiemThuDef() Stmt {
	tok := ps.peek()
	t1, t2 := ps.peekN(1), ps.peekN(2)
	if t1.kind != tStr || (t2.kind != tNl && t2.kind != tEOF) {
		return nil
	}
	ps.next()
	name := ps.next().s
	body := ps.funcBody()
	info := ps.fnInfo(nil, body, nil, nil)
	return &TestDef{line: tok.line, name: name, body: body, info: info}
}

// ghiVoKhoi: các câu lệnh chứa nhiều phần (lớp, chọn, khớp...) cũng là một khối khi định dạng.
func (ps *Parser) ghiVoKhoi(st Stmt, dau int) {
	switch st.(type) {
	case *Match, *ClassDef, *EnumDef, *IfaceDef:
		// 'chọn' không tính: theo cách viết sẵn có, 'trường_hợp' thẳng hàng với 'chọn'
	default:
		return
	}
	if ps.p > 0 {
		if t := ps.t[ps.p-1]; t.kind == tKw && t.s == "hết" && t.line > dau {
			ps.khoi = append(ps.khoi, [2]int{dau, t.line})
		}
	}
}

func init() {
	extStmtHooks = append(extStmtHooks, execGiaiDoan4)
	extInstallers = append(extInstallers, installKiemThu)
}

func execGiaiDoan4(it *Interp, st Stmt, env *Env) (int, bool) {
	s, ok := st.(*TestDef)
	if !ok {
		return ctlNone, false
	}
	// Chạy bình thường: bỏ qua. Chế độ --kiem-thu: ghi lại (chỉ khối ở file đang kiểm thử,
	// không lấy khối của mô đun được nạp).
	if it.cheDoKiemThu && it.curMod == nil {
		f := &Func{name: "kiểm_thử " + s.name, body: s.body, env: env, mod: it.curMod, info: s.info}
		it.dsKiemThu = append(it.dsKiemThu, &kiemThuCa{ten: s.name, line: s.line, f: f})
	}
	return ctlNone, true
}

func installKiemThu(it *Interp, reg regFn) {
	tb := func(a []Value, i int) string {
		if len(a) > i {
			return ": " + it.toStr(a[i])
		}
		return ""
	}
	reg("khẳng_định", 1, 2, func(it *Interp, a []Value) Value {
		if !truthy(a[0]) {
			it.bfail("Khẳng định sai%s", tb(a, 1))
		}
		return nil
	})
	reg("khẳng_định_bằng", 2, 3, func(it *Interp, a []Value) Value {
		if !equals(a[0], a[1]) {
			it.bfail("Khẳng định bằng sai%s\n  nhận:     %s\n  mong đợi: %s", tb(a, 2),
				shortLine(it.toRepr(a[0])), shortLine(it.toRepr(a[1])))
		}
		return nil
	})
	reg("khẳng_định_khác", 2, 3, func(it *Interp, a []Value) Value {
		if equals(a[0], a[1]) {
			it.bfail("Khẳng định khác sai%s: hai giá trị cùng là %s", tb(a, 2), shortLine(it.toRepr(a[0])))
		}
		return nil
	})
	reg("khẳng_định_gần", 2, 3, func(it *Interp, a []Value) Value {
		x, ok1 := toFloat(a[0])
		y, ok2 := toFloat(a[1])
		if !ok1 || !ok2 {
			it.bfail("'khẳng_định_gần' cần hai số")
		}
		e := 1e-9 * math.Max(1, math.Abs(y))
		if len(a) > 2 {
			if v, ok := toFloat(a[2]); ok {
				e = v
			}
		}
		if !(math.Abs(x-y) <= e) {
			it.bfail("Khẳng định gần sai: %s khác %s quá %s", it.toStr(a[0]), it.toStr(a[1]), it.toStr(e))
		}
		return nil
	})
	reg("khẳng_định_lỗi", 1, 2, func(it *Interp, a []Value) Value {
		line := it.callLine
		msg := ""
		coLoi := false
		func() {
			depth, mod, asp := it.depth, it.curMod, it.asp
			defer func() {
				if r := recover(); r != nil {
					if ve, ok := r.(*VietError); ok {
						it.depth, it.curMod, it.asp = depth, mod, asp
						coLoi, msg = true, ve.Msg
						return
					}
					panic(r)
				}
			}()
			it.call(a[0], nil, line)
		}()
		if !coLoi {
			it.bfail("Khẳng định lỗi sai: mong đợi có lỗi nhưng hàm chạy xong không lỗi")
		}
		if len(a) > 1 {
			if want := it.toStr(a[1]); !strings.Contains(strings.ToLower(msg), strings.ToLower(want)) {
				it.bfail("Khẳng định lỗi sai: lỗi không chứa %q\n  lỗi nhận được: %s", want, msg)
			}
		}
		return msg
	})
}

// chayMotKiemThu: chạy một khối kiểm thử, trả về thông báo lỗi ("" nếu đạt).
func (it *Interp) chayMotKiemThu(tc *kiemThuCa) (msg string, line int) {
	defer func() {
		if r := recover(); r != nil {
			switch x := r.(type) {
			case *VietError:
				msg, line = x.Msg, x.Line
			case exitSignal:
				msg, line = fmt.Sprintf("kiểm thử gọi thoát chương trình (mã %d)", x.code), tc.line
			default:
				panic(r)
			}
		}
	}()
	gil.Lock()
	defer gil.Unlock()
	mainInterp = it
	it.depth, it.asp, it.curMod = 0, 0, nil
	v := it.call(tc.f, nil, tc.line)
	if e, ok := laKetQua(v); ok && e.v == kqThatBai {
		return "kiểm thử trả về " + it.toRepr(v), tc.line
	}
	return "", 0
}

const kiemThuHelp = `Cách dùng: vietlang --kiem-thu [file.viet | thư_mục ...] [--loc chữ]
  Chạy các khối  kiểm_thử "tên" ... hết  (không ghi gì: mọi file .viet trong dự án / thư mục này).
  --loc chữ   chỉ chạy kiểm thử có tên chứa 'chữ'.
`

// kiemThuCmd: vietlang --kiem-thu ...
func kiemThuCmd(args []string) int {
	loc := ""
	var paths []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--loc", "--lọc":
			if i+1 >= len(args) {
				fmt.Fprint(os.Stderr, kiemThuHelp)
				return 2
			}
			loc = args[i+1]
			i++
		case "-h", "--help":
			fmt.Print(kiemThuHelp)
			return 0
		default:
			paths = append(paths, args[i])
		}
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var files []string
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Không tìm thấy: %s\n", p)
			return 2
		}
		if !st.IsDir() {
			files = append(files, p)
			continue
		}
		for _, f := range timFileViet(p) {
			if data, err := os.ReadFile(f); err == nil && coKhoiKiemThu(decodeSource(data)) {
				files = append(files, f)
			}
		}
	}
	if len(files) == 0 {
		fmt.Fprintln(stdout, "Không có file nào có khối kiểm_thử.")
		flushOut()
		return 0
	}
	dat, loi, tong := 0, 0, 0
	for _, f := range files {
		d, l := chayKiemThuFile(f, loc)
		dat += d
		loi += l
		tong += d + l
	}
	fmt.Fprintf(stdout, "\nKết quả: %d kiểm thử, %d đạt, %d lỗi\n", tong, dat, loi)
	flushOut()
	if loi > 0 {
		return 1
	}
	return 0
}

func coKhoiKiemThu(src string) bool {
	for _, ln := range strings.Split(src, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "kiểm_thử") || strings.HasPrefix(stripDiacritics(t), "kiem_thu") {
			return true
		}
	}
	return false
}

// timFileViet: mọi file .viet trong thư mục (bỏ thư mục ẩn và thư mục gói goi/), xếp theo tên.
func timFileViet(dir string) []string {
	var out []string
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if fi.IsDir() {
			b := fi.Name()
			if p != dir && (strings.HasPrefix(b, ".") || b == goiDir || b == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(fi.Name()), ".viet") {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func chayKiemThuFile(p, loc string) (dat, loi int) {
	fmt.Fprintf(stdout, "== %s\n", filepath.ToSlash(p))
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(stdout, "  LỖI  không đọc được file\n")
		return 0, 1
	}
	src := decodeSource(data)
	prog, perr := parseSource(src)
	if perr != nil {
		flushOut()
		baoLoi(perr, src)
		return 0, 1
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	it := newInterp()
	it.baseDir = filepath.Dir(abs)
	it.cheDoKiemThu = true
	beginRun(it)
	defer endRun()
	verr, ex := it.runProgram(prog, false)
	switch {
	case ex != nil:
		fmt.Fprintf(stdout, "  LỖI  phần chính của file gọi thoát chương trình (mã %d)\n", ex.code)
		loi++
	case verr != nil:
		fmt.Fprintf(stdout, "  LỖI  phần chính của file (dòng %d): %s\n", verr.Line, verr.Msg)
		loi++
	}
	for _, tc := range it.dsKiemThu {
		if loc != "" && !strings.Contains(tc.ten, loc) {
			continue
		}
		msg, line := it.chayMotKiemThu(tc)
		flushOut()
		if msg == "" {
			fmt.Fprintf(stdout, "  ĐẠT  %s\n", tc.ten)
			dat++
			continue
		}
		fmt.Fprintf(stdout, "  LỖI  %s (dòng %d): %s\n", tc.ten, line, msg)
		loi++
	}
	flushOut()
	return
}

// ---------------------------------------------------------------- --dinh-dang
const dinhDangHelp = `Cách dùng: vietlang --dinh-dang [file.viet | thư_mục ...] [--kiem]
  Sắp lại thụt lề (4 dấu cách mỗi bậc) và bỏ khoảng trắng thừa cuối dòng. Không đổi gì khác.
  --kiem   chỉ kiểm tra, không ghi; báo các file chưa đúng định dạng (dùng trong CI).
`

func dinhDangCmd(args []string) int {
	kiem := false
	var paths []string
	for _, a := range args {
		switch a {
		case "--kiem", "--kiểm":
			kiem = true
		case "-h", "--help":
			fmt.Print(dinhDangHelp)
			return 0
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var files []string
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Không tìm thấy: %s\n", p)
			return 2
		}
		if st.IsDir() {
			files = append(files, timFileViet(p)...)
		} else {
			files = append(files, p)
		}
	}
	code, doi := 0, 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Không đọc được file: %s\n", f)
			code = 2
			continue
		}
		src := string(data)
		out, verr := dinhDang(src)
		if verr != nil {
			fmt.Fprintf(os.Stderr, "%s: không định dạng được vì mã có lỗi (dòng %d): %s\n", f, verr.Line, verr.Msg)
			code = 1
			continue
		}
		if out == src {
			continue
		}
		doi++
		if kiem {
			fmt.Fprintf(stdout, "Chưa đúng định dạng: %s\n", filepath.ToSlash(f))
			code = 1
			continue
		}
		if err := os.WriteFile(f, []byte(out), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "Không ghi được file: %s\n", f)
			code = 2
			continue
		}
		fmt.Fprintf(stdout, "Đã định dạng: %s\n", filepath.ToSlash(f))
	}
	if doi == 0 && code == 0 {
		fmt.Fprintf(stdout, "Mọi file (%d) đã đúng định dạng.\n", len(files))
	}
	flushOut()
	return code
}

// dinhDang: trả về mã đã sắp lại thụt lề. Chỉ đổi khoảng trắng đầu và cuối dòng, không đổi số
// dòng; kết quả được tách từ lại và so với bản gốc, khác một chút là không định dạng.
func dinhDang(src string) (out string, verr *VietError) {
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(*VietError); ok {
				out, verr = "", ve
				return
			}
			panic(r)
		}
	}()
	bom := ""
	s := src
	if strings.HasPrefix(s, "\uFEFF") {
		bom, s = "\uFEFF", s[len("\uFEFF"):]
	}
	// giữ nguyên kiểu xuống dòng của từng dòng (\r\n hay \n)
	coCR := []bool{}
	{
		ls := strings.Split(s, "\n")
		coCR = make([]bool, len(ls))
		for i, ln := range ls {
			if strings.HasSuffix(ln, "\r") {
				coCR[i] = true
				ls[i] = ln[:len(ln)-1]
			}
			if strings.Contains(ls[i], "\r") {
				return src, nil // \r giữa dòng: để nguyên
			}
		}
		s = strings.Join(ls, "\n")
	}
	toks := lex(s)
	ps := &Parser{t: toks, ghiKhoi: true}
	ps.parseProgram()

	lines := strings.Split(s, "\n")
	n := len(lines)
	giu := make([]bool, n+2)     // dòng nằm trong chuỗi nhiều dòng: để nguyên
	giuCuoi := make([]bool, n+2) // dòng mở chuỗi nhiều dòng: không bỏ khoảng trắng cuối
	ngoac := make([]int, n+2)    // số ngoặc đang mở ở đầu dòng
	cuoi := make([]int, n+2)     // số ngoặc đang mở ở cuối dòng
	daCo := make([]bool, n+2)
	// ngoặc đang mở, ghi dòng mở; số bậc thụt thêm = số dòng khác nhau còn ngoặc mở
	var mo []int
	demDong := func(st []int) int {
		c := 0
		for i, x := range st {
			if i == 0 || st[i-1] != x {
				c++
			}
		}
		return c
	}
	for i, t := range toks {
		if t.kind == tStr && i+1 < len(toks) && toks[i+1].line > t.line {
			giuCuoi[t.line] = true
			for l := t.line + 1; l <= toks[i+1].line && l <= n; l++ {
				giu[l] = true
			}
		}
		if t.kind == tNl || t.kind == tEOF {
			continue
		}
		dong := t.kind == tOp && (t.s == ")" || t.s == "]" || t.s == "}")
		if t.line <= n && !daCo[t.line] {
			daCo[t.line] = true
			st := mo
			if dong && len(st) > 0 {
				st = st[:len(st)-1]
			}
			ngoac[t.line] = demDong(st)
		}
		if t.kind == tOp {
			switch {
			case t.s == "(" || t.s == "[" || t.s == "{":
				mo = append(mo, t.line)
			case dong && len(mo) > 0:
				mo = mo[:len(mo)-1]
			}
		}
		if t.line <= n {
			cuoi[t.line] = demDong(mo)
		}
	}
	// Bậc của mỗi dòng: dòng đóng khối (hết, khác, bắt, trường_hợp sau) thẳng hàng với dòng mở
	// (khối mở sớm nhất nếu nhiều khối cùng đóng);
	// dòng trong khối thụt hơn dòng mở một bậc (cộng số ngoặc mở thêm từ cuối dòng mở).
	bac := make([]int, n+2)
	ra := make([]string, n)
	for l := 1; l <= n; l++ {
		lv := ngoac[l]
		hDong := -1 // dòng mở nhỏ nhất của các khối đóng ở dòng này
		for _, k := range ps.khoi {
			if k[1] == l && k[0] < l && (hDong < 0 || k[0] < hDong) {
				hDong = k[0]
			}
		}
		hTrong := -1
		for _, k := range ps.khoi {
			if k[0] < l && l < k[1] && k[0] > hTrong {
				hTrong = k[0]
			}
		}
		switch {
		case hDong >= 0:
			lv = bac[hDong]
		case hTrong >= 0:
			lv = bac[hTrong] + 1
			if x := ngoac[l] - cuoi[hTrong]; x > 0 {
				lv += x
			}
		}
		bac[l] = lv
		ln := lines[l-1]
		if giu[l] {
			ra[l-1] = ln
			continue
		}
		t := strings.TrimLeft(ln, " \t")
		if !giuCuoi[l] {
			t = strings.TrimRight(t, " \t")
		}
		if t == "" {
			ra[l-1] = ""
			continue
		}
		ra[l-1] = strings.Repeat("    ", lv) + t
	}
	res := strings.Join(ra, "\n")
	if !cungTokens(toks, lex(res)) {
		return src, nil
	}
	for i := range ra {
		if coCR[i] {
			ra[i] += "\r"
		}
	}
	return bom + strings.Join(ra, "\n"), nil
}

func cungTokens(a, b []Token) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].kind != b[i].kind || a[i].s != b[i].s || a[i].line != b[i].line {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- Dự án: vietlang.json
const duAnFile = "vietlang.json"

const duAnHelp = `Dự án VietLang (file vietlang.json):
  vietlang --tao-du-an <tên>      tạo thư mục dự án mới (vietlang.json, chinh.viet, thu_vien.viet)
  vietlang --chay [đối số...]     cài thư viện còn thiếu (đúng mã băm đã khóa) rồi chạy file chính
  vietlang --kiem-thu             chạy mọi khối kiểm_thử trong dự án
  vietlang --dinh-dang            sắp lại thụt lề mọi file .viet trong dự án
  vietlang --goi cai <nguồn>      cài thư viện và ghi vào vietlang.json (khóa mã băm sha256)
  vietlang --goi cai              cài đủ thư viện ghi trong vietlang.json
`

func docDuAn() (*Dict, error) {
	data, err := os.ReadFile(duAnFile)
	if err != nil {
		return nil, err
	}
	v, ok := parseJSON(decodeSource(data))
	d, isD := v.(*Dict)
	if !ok || !isD {
		return nil, fmt.Errorf("%s không phải JSON hợp lệ", duAnFile)
	}
	return d, nil
}

func ghiDuAn(d *Dict) error {
	var sb strings.Builder
	dumpJSON(&sb, d, true, 0)
	return os.WriteFile(duAnFile, []byte(sb.String()+"\n"), 0o644)
}

func layChuoi(d *Dict, k string) string {
	if v, ok, _ := d.get(k); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func phuThuoc(d *Dict) *Dict {
	if v, ok, _ := d.get("phụ_thuộc"); ok {
		if pd, ok := v.(*Dict); ok {
			return pd
		}
	}
	pd := newDict()
	d.set("phụ_thuộc", pd)
	return pd
}

func taoDuAnCmd(args []string) int {
	if len(args) != 1 || !isIdentifier(args[0]) {
		fmt.Fprint(os.Stderr, "Cách dùng: vietlang --tao-du-an <tên> (tên viết liền, dùng _ thay dấu cách)\n")
		return 2
	}
	ten := args[0]
	if st, err := os.Stat(ten); err == nil {
		if !st.IsDir() {
			fmt.Fprintf(os.Stderr, "Đã có file tên '%s'\n", ten)
			return 1
		}
		if es, _ := os.ReadDir(ten); len(es) > 0 {
			fmt.Fprintf(os.Stderr, "Thư mục '%s' đã có và không trống; không ghi đè\n", ten)
			return 1
		}
	}
	if err := os.MkdirAll(ten, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Không tạo được thư mục '%s'\n", ten)
		return 1
	}
	d := mkDict("tên", ten, "phiên_bản", "0.1.0", "chính", "chinh.viet")
	d.set("phụ_thuộc", newDict())
	var sb strings.Builder
	dumpJSON(&sb, d, true, 0)
	files := map[string]string{
		duAnFile: sb.String() + "\n",
		"chinh.viet": `# File chính của dự án ` + ten + `. Chạy: vietlang --chay
nạp "thu_vien"

in("Xin chào từ ` + ten + `!")
in("2 + 3 =", thu_vien.cộng(2, 3))
`,
		"thu_vien.viet": `# Thư viện của dự án. Kiểm thử: vietlang --kiem-thu
hàm cộng(a: số, b: số): số
    trả về a + b
hết

kiểm_thử "cộng hai số"
    khẳng_định_bằng(cộng(2, 3), 5)
    khẳng_định_bằng(cộng(-1, 1), 0)
hết
`,
		".gitignore": "goi/\n",
	}
	for _, name := range []string{duAnFile, "chinh.viet", "thu_vien.viet", ".gitignore"} {
		if err := os.WriteFile(filepath.Join(ten, name), []byte(files[name]), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "Không ghi được %s\n", name)
			return 1
		}
	}
	fmt.Fprintf(stdout, "Đã tạo dự án '%s'. Tiếp theo:\n  cd %s\n  vietlang --chay\n  vietlang --kiem-thu\n", ten, ten)
	flushOut()
	return 0
}

// damBaoThuVien: cài các thư viện ghi trong vietlang.json còn thiếu hoặc đã bị sửa.
func damBaoThuVien(d *Dict) int {
	pd := phuThuoc(d)
	code := 0
	for i, k := range pd.keys {
		name := fmt.Sprint(k)
		ent, ok := pd.vals[i].(*Dict)
		if !ok {
			fmt.Fprintf(os.Stderr, "vietlang.json: thư viện '%s' ghi sai dạng\n", name)
			code = 1
			continue
		}
		src, hash := layChuoi(ent, "nguồn"), layChuoi(ent, "sha256")
		p := filepath.Join(goiDir, name+".viet")
		if data, err := os.ReadFile(p); err == nil && (hash == "" || maBam(data) == strings.ToLower(hash)) {
			continue
		}
		if src == "" {
			fmt.Fprintf(os.Stderr, "vietlang.json: thư viện '%s' thiếu 'nguồn'\n", name)
			code = 1
			continue
		}
		a := []string{"cai", src, name}
		if hash != "" {
			a = append(a, "--sha256", hash)
		}
		if goiCmdGoc(a) != 0 {
			code = 1
		}
	}
	return code
}

func chayDuAnCmd(args []string) int {
	d, err := docDuAn()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Không có %s ở thư mục này. Tạo dự án: vietlang --tao-du-an <tên>\n", duAnFile)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return 2
	}
	if code := damBaoThuVien(d); code != 0 {
		return code
	}
	chinh := layChuoi(d, "chính")
	if chinh == "" {
		chinh = "chinh.viet"
	}
	return chayFile(chinh, args)
}

// ghiPhuThuocDuAn: sau khi cài / gỡ gói trong thư mục có vietlang.json, cập nhật file dự án.
func ghiPhuThuocDuAn(name string, idx *Dict, go_ bool) {
	d, err := docDuAn()
	if err != nil {
		return
	}
	pd := phuThuoc(d)
	if go_ {
		if _, found, _ := pd.get(name); !found {
			return
		}
		pd.del(name)
	} else {
		ent, found, _ := idx.get(name)
		e, ok := ent.(*Dict)
		if !found || !ok {
			return
		}
		pd.set(name, mkDict("nguồn", layChuoi(e, "nguồn"), "sha256", layChuoi(e, "sha256")))
	}
	if ghiDuAn(d) == nil {
		if go_ {
			fmt.Printf("Đã bỏ '%s' khỏi %s\n", name, duAnFile)
		} else {
			fmt.Printf("Đã ghi '%s' vào %s (khóa mã băm)\n", name, duAnFile)
		}
	}
}

func maBam(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// goiCmd: --goi ...; trong thư mục có vietlang.json thì ghi / bỏ thư viện trong file dự án,
// và '--goi cai' không kèm gì thì cài đủ thư viện của dự án.
func goiCmd(args []string) int {
	_, err := os.Stat(duAnFile)
	coDuAn := err == nil
	cmd := ""
	if len(args) > 0 {
		cmd = stripDiacritics(strings.ToLower(args[0]))
	}
	if coDuAn && len(args) == 1 && (cmd == "cai" || cmd == "install") {
		d, err := docDuAn()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		code := damBaoThuVien(d)
		if code == 0 {
			fmt.Println("Đã đủ thư viện của dự án.")
		}
		return code
	}
	code := goiCmdGoc(args)
	if code != 0 || !coDuAn {
		return code
	}
	switch cmd {
	case "cai", "install":
		if name := goiTenCai(args[1:]); name != "" {
			ghiPhuThuocDuAn(name, goiLoad(), false)
		}
	case "cap_nhat", "update":
		// ghi lại mã băm mới của các thư viện đã có trong dự án
		if d, err := docDuAn(); err == nil {
			idx := goiLoad()
			for _, k := range append([]Value(nil), phuThuoc(d).keys...) {
				ghiPhuThuocDuAn(fmt.Sprint(k), idx, false)
			}
		}
	case "go", "remove":
		if len(args) > 1 {
			ghiPhuThuocDuAn(args[1], nil, true)
		}
	}
	return code
}

// goiTenCai: tên gói mà '--goi cai <nguồn> [tên] [--sha256 x]' cài (giống goiCmdGoc).
func goiTenCai(args []string) string {
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--sha256" && i+1 < len(args) {
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	if len(rest) == 0 {
		return ""
	}
	if len(rest) > 1 {
		return rest[1]
	}
	if ten, _, ok := laTenKho(rest[0]); ok {
		return ten
	}
	return goiName(rest[0])
}
