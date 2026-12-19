package main

// Công cụ (VietLang 1.2): trình gỡ lỗi từng bước (--go-loi) và trình quản lý gói (--goi).

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ================================================================ Trình gỡ lỗi
var debugOn bool
var debugStep = true
var debugBreaks = map[int]bool{}
var debugMainSrc []string
var debugLastLine = -1

func stmtLine(st Stmt) int {
	switch s := st.(type) {
	case *Let:
		return s.line
	case *Assign:
		return s.line
	case *ExprStmt:
		return s.line
	case *If:
		return s.line
	case *While:
		return s.line
	case *For:
		return s.line
	case *ForEach:
		return s.line
	case *FuncDef:
		return s.line
	case *Return:
		return s.line
	case *Break:
		return s.line
	case *Continue:
		return s.line
	case *Try:
		return s.line
	case *ClassDef:
		return s.line
	case *Import:
		return s.line
	case *Match:
		return s.line
	case *EnumDef:
		return s.line
	case *IfaceDef:
		return s.line
	case *TestDef:
		return s.line
	case *Switch:
		return s.line
	}
	return 0
}

const debugHelp = `Lệnh gỡ lỗi:
  Enter / n     chạy lệnh tiếp theo (từng bước)
  c             chạy tiếp tới điểm dừng kế
  d <dòng>      đặt điểm dừng ở dòng (d 12)
  x <dòng>      xóa điểm dừng
  p <biểu thức> in giá trị biểu thức (p ds[0] + 1)
  v             xem các biến hiện có
  q             dừng chương trình
  h             trợ giúp
`

func (it *Interp) debugHook(st Stmt, env *Env) {
	line := stmtLine(st)
	if line == 0 {
		return
	}
	mod := ""
	if it.curMod != nil {
		mod = it.curMod.name
	}
	if !debugStep && !(mod == "" && debugBreaks[line]) {
		return
	}
	if debugStep && line == debugLastLine && mod == "" {
		// cùng dòng (vd: nhiều lệnh nối bằng ;) thì không dừng lại lần nữa
	}
	debugLastLine = line
	src := debugMainSrc
	if it.curMod != nil {
		src = strings.Split(it.curMod.src, "\n")
	}
	code := ""
	if line-1 < len(src) {
		code = strings.TrimRight(src[line-1], "\r")
	}
	where := "dòng " + strconv.Itoa(line)
	if mod != "" {
		where = mod + ", " + where
	}
	flushOut()
	for {
		fmt.Fprintf(os.Stderr, "\n→ [%s] %s\n(gỡ lỗi) ", where, strings.TrimSpace(code))
		var cmd string
		var ok bool
		it.unblocked(func() { cmd, ok = readStdinLine() })
		if !ok {
			debugOn = false
			return
		}
		cmd = strings.TrimSpace(cmd)
		op, arg := cmd, ""
		if i := strings.IndexByte(cmd, ' '); i > 0 {
			op, arg = cmd[:i], strings.TrimSpace(cmd[i+1:])
		}
		switch op {
		case "", "n":
			debugStep = true
			return
		case "c":
			debugStep = false
			return
		case "d", "x":
			n, err := strconv.Atoi(arg)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Cần số dòng, ví dụ: d 12")
				continue
			}
			if op == "d" {
				debugBreaks[n] = true
				fmt.Fprintf(os.Stderr, "Đã đặt điểm dừng ở dòng %d\n", n)
			} else {
				delete(debugBreaks, n)
				fmt.Fprintf(os.Stderr, "Đã xóa điểm dừng ở dòng %d\n", n)
			}
		case "p":
			fmt.Fprintln(os.Stderr, it.debugEval(arg, env))
		case "v":
			it.debugVars(env)
		case "q":
			panic(exitSignal{1})
		case "h", "?":
			fmt.Fprint(os.Stderr, debugHelp)
		default:
			fmt.Fprintln(os.Stderr, "Lệnh không rõ. Gõ h để xem trợ giúp.")
		}
	}
}

func (it *Interp) debugEval(src string, env *Env) (out string) {
	prog, perr := parseSource(src)
	if perr != nil {
		return perr.Error()
	}
	if len(prog) != 1 {
		return "Cần đúng một biểu thức"
	}
	es, ok := prog[0].(*ExprStmt)
	if !ok {
		return "Cần một biểu thức"
	}
	saved := debugOn
	debugOn = false
	defer func() {
		debugOn = saved
		if r := recover(); r != nil {
			if ve, ok := r.(*VietError); ok {
				out = ve.Msg
				return
			}
			panic(r)
		}
	}()
	return it.toRepr(it.eval(es.e, env))
}

func (it *Interp) debugVars(env *Env) {
	type kv struct {
		k, v string
	}
	seen := map[string]bool{}
	var local, global []kv
	for e := env; e != nil && e != it.root; e = e.parent {
		isGlobal := e == it.globals
		add := func(s Sym, v Value) {
			if v == unsetV {
				return
			}
			name := symName(s)
			if name == "" {
				return
			}
			if seen[name] {
				return
			}
			seen[name] = true
			switch v.(type) {
			case *Builtin:
				return
			}
			item := kv{name, it.toRepr(v)}
			if len(item.v) > 80 {
				item.v = item.v[:77] + "..."
			}
			if isGlobal {
				global = append(global, item)
			} else {
				local = append(local, item)
			}
		}
		for i, s := range e.syms {
			add(s, e.vals[i])
		}
		if e.ext != nil {
			for i, v := range e.ext.dense {
				add(Sym(i), v)
			}
			for s, v := range e.ext.m {
				add(s, v)
			}
		}
	}
	show := func(title string, l []kv) {
		if len(l) == 0 {
			return
		}
		sort.Slice(l, func(i, j int) bool { return l[i].k < l[j].k })
		fmt.Fprintln(os.Stderr, title)
		for _, x := range l {
			fmt.Fprintf(os.Stderr, "  %s = %s\n", x.k, x.v)
		}
	}
	show("Biến cục bộ:", local)
	show("Biến toàn cục:", global)
}

func goLoi(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Cách dùng: vietlang --go-loi chuong_trinh.viet [đối số...]")
		return 2
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Không đọc được file: %s\n", args[0])
		return 2
	}
	debugMainSrc = strings.Split(strings.ReplaceAll(decodeSource(data), "\r\n", "\n"), "\n")
	debugOn = true
	fmt.Fprint(os.Stderr, "VietLang - chế độ gỡ lỗi. Gõ h để xem lệnh.\n")
	return chayFile(args[0], args[1:])
}

// ================================================================ Trình quản lý gói
// Gói là file .viet (hoặc .zip chưa hỗ trợ) tải về thư mục "goi" cạnh chương trình.
// Danh sách gói ghi trong goi/goi.json: {"tên": {"nguồn": url, "sha256": ...}}
const goiDir = "goi"

func goiIndexPath() string { return filepath.Join(goiDir, "goi.json") }

func goiLoad() *Dict {
	data, err := os.ReadFile(goiIndexPath())
	if err == nil {
		if v, ok := parseJSON(decodeSource(data)); ok {
			if d, ok := v.(*Dict); ok {
				return d
			}
		}
	}
	return newDict()
}

func goiSave(d *Dict) error {
	var sb strings.Builder
	dumpJSON(&sb, d, true, 0)
	return os.WriteFile(goiIndexPath(), []byte(sb.String()+"\n"), 0o644)
}

// goiHTTP: máy khách tải gói (kiểm thử thay bằng máy chủ thử).
var goiHTTP = &http.Client{Timeout: 60 * time.Second}

func goiFetch(src string) ([]byte, error) {
	if strings.HasPrefix(strings.ToLower(src), "http://") {
		return nil, fmt.Errorf("chỉ cài gói qua https:// (http:// không mã hóa, nội dung có thể bị tráo trên đường truyền)")
	}
	if strings.HasPrefix(strings.ToLower(src), "https://") {
		resp, err := goiHTTP.Get(src)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("máy chủ trả mã %d", resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20+1))
		if err == nil && len(data) > 32<<20 {
			return nil, fmt.Errorf("gói lớn hơn 32 MB")
		}
		return data, err
	}
	return os.ReadFile(src)
}

// goiVerify kiểm tra file gói còn đúng như lúc cài (so mã băm sha256 ghi trong goi.json).
// Trả về thông báo lỗi, hoặc "" nếu không sao (hoặc gói không có trong goi.json).
func goiVerify(path string, data []byte) string {
	name := baseNoExt(filepath.Base(path))
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	// Chỉ đọc goi.json nằm ngay trong thư mục "goi" chứa gói (đường dẫn đã chuẩn hóa, không còn "..").
	dir := filepath.Dir(abs)
	if strings.Contains(dir, "..") || filepath.Base(dir) != goiDir {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(dir, "goi.json"))
	if err != nil {
		return ""
	}
	v, ok := parseJSON(decodeSource(raw))
	if !ok {
		return ""
	}
	idx, ok := v.(*Dict)
	if !ok {
		return ""
	}
	ent, found, _ := idx.get(name)
	if !found {
		return ""
	}
	d, ok := ent.(*Dict)
	if !ok {
		return ""
	}
	want, ok, _ := d.get("sha256")
	ws, isStr := want.(string)
	if !ok || !isStr || ws == "" {
		return ""
	}
	h := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(h[:]), ws) {
		return fmt.Sprintf("Gói '%s' đã bị thay đổi so với lúc cài (mã băm sha256 không khớp). "+
			"Nếu bạn tự sửa thì cài lại bằng: vietlang --goi cap_nhat %s", name, name)
	}
	return ""
}

func goiName(src string) string {
	base := src
	if u, err := url.Parse(src); err == nil && u.Path != "" {
		base = path.Base(u.Path)
	} else {
		base = filepath.Base(src)
	}
	return baseNoExt(base)
}

const goiHelp = `Trình quản lý gói VietLang:
  vietlang --goi tim [từ]                              tìm gói trong kho gói chung
  vietlang --goi thong_tin <tên>                       xem mô tả, các phiên bản của gói trong kho
  vietlang --goi cai <tên>[@phiên_bản]                 cài gói từ kho (mặc định bản mới nhất; luôn
                                                       kiểm mã băm sha256 ghi trong kho)
  vietlang --goi dang <file.viet> <tên> <phiên_bản> ["mô tả"]
                                                       chuẩn bị gói để đăng lên kho
  vietlang --goi cai <url hoặc đường_dẫn.viet> [tên] [--sha256 <mã_băm>]
                                                       cài gói vào thư mục goi/ (url phải là https://;
                                                       có --sha256 thì chỉ cài khi nội dung đúng mã băm)
  vietlang --goi cap_nhat [tên]                        tải lại gói từ nguồn cũ
  vietlang --goi go <tên>                              gỡ gói
  vietlang --goi ds                                    xem các gói đã cài
Dùng trong chương trình:  nạp "tên_gói"
`

func goiCmdGoc(args []string) int {
	if len(args) == 0 {
		fmt.Print(goiHelp)
		return 0
	}
	cmd := stripDiacritics(strings.ToLower(args[0]))
	idx := goiLoad()
	install := func(name, src, wantHash string) int {
		if !isIdentifier(name) {
			fmt.Fprintf(os.Stderr, "Tên gói '%s' không hợp lệ\n", name)
			return 2
		}
		data, err := goiFetch(src)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Không tải được '%s': %v\n", src, err)
			return 1
		}
		h := sha256.Sum256(data)
		got := hex.EncodeToString(h[:])
		if wantHash != "" && !strings.EqualFold(wantHash, got) {
			fmt.Fprintf(os.Stderr, "Gói '%s' có mã băm %s, không khớp mã băm yêu cầu %s. Không cài.\n", name, got, wantHash)
			return 1
		}
		if old, found, _ := idx.get(name); found {
			if d, ok := old.(*Dict); ok {
				if v, ok, _ := d.get("sha256"); ok && fmt.Sprint(v) != got {
					fmt.Printf("Lưu ý: nội dung gói '%s' đã khác lần cài trước (mã băm mới %s)\n", name, got)
				}
			}
		}
		if _, perr := parseSource(decodeSource(data)); perr != nil {
			fmt.Fprintf(os.Stderr, "Gói '%s' không phải mã VietLang hợp lệ: %s\n", name, perr.Error())
			return 1
		}
		if err := os.MkdirAll(goiDir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "Không tạo được thư mục goi/")
			return 1
		}
		if err := os.WriteFile(filepath.Join(goiDir, name+".viet"), data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "Không ghi được file gói")
			return 1
		}
		idx.set(name, mkDict("nguồn", src, "sha256", got,
			"ngày", time.Now().Format("2006-01-02 15:04")))
		if err := goiSave(idx); err != nil {
			fmt.Fprintln(os.Stderr, "Không ghi được goi/goi.json")
			return 1
		}
		fmt.Printf("Đã cài gói '%s' (%d byte)\n", name, len(data))
		return 0
	}
	switch cmd {
	case "cai", "install":
		if len(args) < 2 {
			fmt.Print(goiHelp)
			return 2
		}
		var rest []string
		wantHash := ""
		for i := 1; i < len(args); i++ {
			if args[i] == "--sha256" && i+1 < len(args) {
				wantHash = args[i+1]
				i++
				continue
			}
			rest = append(rest, args[i])
		}
		if len(rest) < 1 {
			fmt.Print(goiHelp)
			return 2
		}
		if ten, pb, ok := laTenKho(rest[0]); ok {
			// cài từ kho gói chung: luôn kiểm mã băm ghi trong kho
			x, err := khoChon(ten, pb)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if wantHash != "" && !strings.EqualFold(wantHash, x.sha256) {
				fmt.Fprintf(os.Stderr, "Gói '%s' %s trong kho có mã băm %s, không khớp mã băm yêu cầu %s. Không cài.\n", ten, x.so, x.sha256, wantHash)
				return 1
			}
			name := ten
			if len(rest) > 1 {
				name = rest[1]
			}
			if code := install(name, x.nguon, x.sha256); code != 0 {
				return code
			}
			if e, ok, _ := idx.get(name); ok {
				if d, ok := e.(*Dict); ok {
					d.set("phiên_bản", x.so)
					d.set("kho", ten)
					goiSave(idx)
				}
			}
			fmt.Printf("Gói '%s' phiên bản %s (từ kho gói chung)\n", name, x.so)
			return 0
		}
		name := goiName(rest[0])
		if len(rest) > 1 {
			name = rest[1]
		}
		if !isIdentifier(name) {
			fmt.Fprintf(os.Stderr, "Tên gói '%s' không hợp lệ; hãy ghi tên: --goi cai <nguồn> <tên>\n", name)
			return 2
		}
		return install(name, rest[0], wantHash)
	case "cap_nhat", "update":
		code := 0
		for i, k := range idx.keys {
			name := fmt.Sprint(k)
			if len(args) > 1 && args[1] != name {
				continue
			}
			src := ""
			if d, ok := idx.vals[i].(*Dict); ok {
				if v, ok, _ := d.get("nguồn"); ok {
					src = fmt.Sprint(v)
				}
				if ten := layChuoi(d, "kho"); ten != "" {
					// gói từ kho: cập nhật lên phiên bản mới nhất trong kho
					x, err := khoChon(ten, "")
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
						code = 1
						continue
					}
					if install(name, x.nguon, x.sha256) != 0 {
						code = 1
						continue
					}
					if e, ok, _ := idx.get(name); ok {
						if d2, ok := e.(*Dict); ok {
							d2.set("phiên_bản", x.so)
							d2.set("kho", ten)
							goiSave(idx)
						}
					}
					continue
				}
			}
			if install(name, src, "") != 0 {
				code = 1
			}
		}
		return code
	case "go", "remove":
		if len(args) < 2 {
			fmt.Print(goiHelp)
			return 2
		}
		name := args[1]
		if !isIdentifier(name) {
			fmt.Fprintf(os.Stderr, "Tên gói '%s' không hợp lệ\n", name)
			return 2
		}
		if _, found, _ := idx.get(name); !found {
			fmt.Fprintf(os.Stderr, "Chưa cài gói '%s'\n", name)
			return 1
		}
		os.Remove(filepath.Join(goiDir, name+".viet"))
		idx.del(name)
		goiSave(idx)
		fmt.Printf("Đã gỡ gói '%s'\n", name)
		return 0
	case "tim", "search":
		return khoTim(strings.Join(args[1:], " "))
	case "thong_tin", "info":
		if len(args) < 2 {
			fmt.Print(goiHelp)
			return 2
		}
		return khoThongTin(args[1])
	case "dang", "publish":
		return khoDang(args[1:])
	case "ds", "list":
		if idx.size() == 0 {
			fmt.Println("Chưa cài gói nào.")
			return 0
		}
		for i, k := range idx.keys {
			src := ""
			if d, ok := idx.vals[i].(*Dict); ok {
				if v, ok, _ := d.get("nguồn"); ok {
					src = fmt.Sprint(v)
				}
			}
			fmt.Printf("  %-20s %s\n", fmt.Sprint(k), src)
		}
		return 0
	}
	fmt.Print(goiHelp)
	return 2
}

// goiResolve: tìm mô đun trong thư mục gói (goi/ cạnh chương trình, rồi cạnh vietlang.exe).
func goiResolve(baseDir, p string) string {
	if filepath.IsAbs(p) {
		return ""
	}
	dirs := []string{filepath.Join(baseDir, goiDir)}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), goiDir))
	}
	for _, d := range dirs {
		for _, f := range []string{filepath.Join(d, p), filepath.Join(d, p+".viet")} {
			if st, err := os.Stat(f); err == nil && !st.IsDir() {
				return f
			}
		}
	}
	return ""
}
