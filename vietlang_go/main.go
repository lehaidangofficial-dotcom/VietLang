package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

const version = "1.8"

const author = "Lê Hải Đăng"

// ---------------------------------------------------------------- Xuất / nhập
var stdout = bufio.NewWriterSize(os.Stdout, 64*1024)
var stdoutTTY bool

var stdoutMu sync.Mutex // luồng riêng (giai đoạn 6) in song song thật

func writeOut(s string) {
	stdoutMu.Lock()
	stdout.WriteString(s)
	if stdoutTTY {
		stdout.Flush()
	}
	stdoutMu.Unlock()
}

func flushOut() {
	stdoutMu.Lock()
	stdout.Flush()
	stdoutMu.Unlock()
}
func flushIfTTY() {
	if stdoutTTY {
		flushOut()
	}
}

func atomicLoad(p *int32) int32 { return atomic.LoadInt32(p) }

type lineMsg struct{ s string }

var stdinCh chan lineMsg
var stdinOnce sync.Once

func startStdin() {
	stdinOnce.Do(func() {
		stdinCh = make(chan lineMsg)
		go func() {
			r := bufio.NewReaderSize(os.Stdin, 64*1024)
			for {
				line, err := r.ReadString('\n')
				if len(line) > 0 || err == nil {
					line = strings.TrimSuffix(line, "\n")
					line = strings.TrimSuffix(line, "\r")
					stdinCh <- lineMsg{line}
				}
				if err != nil {
					close(stdinCh)
					return
				}
			}
		}()
	})
}

func readStdinLine() (string, bool) {
	startStdin()
	m, ok := <-stdinCh
	if !ok {
		return "", false
	}
	return m.s, true
}

// ---------------------------------------------------------------- Ctrl+C
var running int32
var intrCount int32
var intrCh = make(chan struct{}, 4)

func setupSignals(it *Interp) {
	ch := make(chan os.Signal, 4)
	signal.Notify(ch, os.Interrupt)
	go func() {
		for range ch {
			if atomic.LoadInt32(&running) == 1 {
				if atomic.AddInt32(&intrCount, 1) >= 2 {
					os.Exit(130)
				}
				atomic.StoreInt32(&it.stop, 1)
				dungMoiTheGioi()
			} else {
				select {
				case intrCh <- struct{}{}:
				default:
				}
			}
		}
	}()
}

func beginRun(it *Interp) {
	atomic.StoreInt32(&it.stop, 0)
	atomic.StoreInt32(&intrCount, 0)
	atomic.StoreInt32(&running, 1)
}

func endRun() { atomic.StoreInt32(&running, 0) }

// ---------------------------------------------------------------- Báo lỗi
// errorBoxMode: chương trình đóng gói chạy không có console (ứng dụng giao diện):
// lỗi được hiện bằng hộp thông báo thay vì in ra màn hình đen.
var errorBoxMode bool

func baoLoi(e *VietError, src string) {
	flushOut()
	var sb strings.Builder
	sb.WriteString(e.Error())
	sb.WriteByte('\n')
	if e.Src != "" {
		src = e.Src
	}
	if src != "" && e.Line > 0 {
		lines := strings.Split(src, "\n")
		if e.Line >= 1 && e.Line <= len(lines) {
			fmt.Fprintf(&sb, "   %d | %s\n", e.Line, shortLine(strings.TrimSpace(lines[e.Line-1])))
		}
	}
	fmt.Fprint(os.Stderr, sb.String())
	if errorBoxMode {
		showErrorBox("VietLang - Lỗi", sb.String())
	}
}

// shortLine cắt dòng mã quá dài khi báo lỗi (tránh in ra hàng trăm KB).
func shortLine(s string) string {
	const max = 160
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + " …"
}

// ---------------------------------------------------------------- Chạy chương trình
func chayNguon(src, baseDir string, argv []string, vfs map[string]string) int {
	it := newInterp()
	it.baseDir = baseDir
	it.argv = argv
	it.vfs = vfs
	setupSignals(it)
	prog, perr := parseSource(src)
	if perr != nil {
		baoLoi(perr, src)
		return 1
	}
	beginRun(it)
	verr, ex := it.runProgram(prog, false)
	if verr == nil && ex == nil && guiPending() {
		// chương trình có tạo cửa sổ: hiện ra và chờ người dùng đóng
		verr, ex = it.runProgram([]Stmt{&ExprStmt{0, &Call{0, &Var{0, "chạy_giao_diện", symOf("chạy_giao_diện")}, nil}}}, false)
	}
	endRun()
	flushOut()
	if ex != nil {
		return ex.code
	}
	if verr != nil {
		baoLoi(verr, src)
		return 1
	}
	return 0
}

func chayFile(p string, argv []string) int {
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Không đọc được file: %s\n", p)
		return 2
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	if safeMode {
		setSafeRoot(filepath.Dir(abs))
	}
	return chayNguon(decodeSource(data), filepath.Dir(abs), argv, nil)
}

// kiemTraCmd: vietlang --kiem-tra a.viet [b.viet ...]: kiểm tra cú pháp + kiểu, không chạy.
func kiemTraCmd(files []string) int {
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Cách dùng: vietlang --kiem-tra file.viet [file2.viet ...]")
		return 2
	}
	code := 0
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Không đọc được file: %s\n", p)
			code = 2
			continue
		}
		src := decodeSource(data)
		_, loi := phanTichVaKiemTra(src)
		if len(loi) == 0 {
			fmt.Fprintf(stdout, "%s: không có lỗi\n", p)
			continue
		}
		fmt.Fprintf(stdout, "%s: %d lỗi\n", p, len(loi))
		flushOut()
		for _, e := range loi {
			baoLoi(e, src)
		}
		if code == 0 {
			code = 1
		}
	}
	flushOut()
	return code
}

func repl() int {
	it := newInterp()
	setupSignals(it)
	fmt.Fprintf(stdout, "VietLang %s - gõ lệnh tiếng Việt. Thoát: :q (hoặc Ctrl+D)\n", version)
	startStdin()
	buf := ""
	for {
		prompt := "việt> "
		if buf != "" {
			prompt = "  ... "
		}
		writeOut(prompt)
		flushOut()
		var line string
		select {
		case m, ok := <-stdinCh:
			if !ok {
				writeOut("\n")
				flushOut()
				return 0
			}
			line = m.s
		case <-intrCh:
			writeOut("\n")
			buf = ""
			continue
		}
		t := strings.TrimSpace(line)
		if buf == "" && (t == ":q" || t == ":thoát" || t == ":thoat") {
			break
		}
		buf += line + "\n"
		prog, perr := parseSource(buf)
		if perr != nil {
			if perr.EOF {
				continue // khối lệnh chưa đóng: đọc thêm dòng
			}
			baoLoi(perr, buf)
			buf = ""
			continue
		}
		src := buf
		buf = ""
		if len(prog) == 0 {
			continue
		}
		beginRun(it)
		verr, ex := it.runProgram(prog, true)
		endRun()
		flushOut()
		if ex != nil {
			return ex.code
		}
		if verr != nil {
			baoLoi(verr, src)
		}
	}
	flushOut()
	return 0
}

// ---------------------------------------------------------------- Đóng gói chương trình thành .exe
const magic = "VIETLNG1"

type packFile struct {
	name string
	data []byte
}

func encodeArchive(files []packFile) []byte {
	var out []byte
	u32 := func(n int) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(n))
		out = append(out, b[:]...)
	}
	u32(len(files))
	for _, f := range files {
		u32(len(f.name))
		out = append(out, f.name...)
		u32(len(f.data))
		out = append(out, f.data...)
	}
	return out
}

func decodeArchive(b []byte) ([]packFile, bool) {
	pos := 0
	u32 := func() (int, bool) {
		if pos+4 > len(b) {
			return 0, false
		}
		n := int(binary.LittleEndian.Uint32(b[pos:]))
		pos += 4
		return n, true
	}
	cnt, ok := u32()
	if !ok {
		return nil, false
	}
	var files []packFile
	for i := 0; i < cnt; i++ {
		nl, ok := u32()
		if !ok || pos+nl > len(b) {
			return nil, false
		}
		name := string(b[pos : pos+nl])
		pos += nl
		dl, ok := u32()
		if !ok || pos+dl > len(b) {
			return nil, false
		}
		files = append(files, packFile{name, b[pos : pos+dl]})
		pos += dl
	}
	return files, true
}

// splitPayload tách file chạy gốc và phần dữ liệu đóng gói (nếu có).
func splitPayload(exe []byte) (base []byte, archive []byte) {
	if len(exe) < 16 || string(exe[len(exe)-8:]) != magic {
		return exe, nil
	}
	n := int(binary.LittleEndian.Uint64(exe[len(exe)-16:]))
	start := len(exe) - 16 - n
	if n < 0 || start < 0 {
		return exe, nil
	}
	return exe[:start], exe[start : len(exe)-16]
}

func readSelf() ([]byte, bool) {
	p, err := os.Executable()
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return data, true
}

func readPayload() ([]packFile, bool) {
	p, err := os.Executable()
	if err != nil {
		return nil, false
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() < 16 {
		return nil, false
	}
	var tail [16]byte
	if _, err := f.ReadAt(tail[:], st.Size()-16); err != nil || string(tail[8:]) != magic {
		return nil, false
	}
	n := int64(binary.LittleEndian.Uint64(tail[:8]))
	if n <= 0 || n > st.Size()-16 {
		return nil, false
	}
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, st.Size()-16-n); err != nil && err != io.EOF {
		return nil, false
	}
	return decodeArchive(buf)
}

// collectImports tìm các câu lệnh nạp "đường dẫn" cố định trong chương trình.
func collectImports(stmts []Stmt, add func(line int, p string, literal bool)) {
	var walkE func(e Expr)
	var walkS func(ss []Stmt)
	walkE = func(e Expr) {
		switch n := e.(type) {
		case *Bin:
			walkE(n.l)
			walkE(n.r)
		case *Neg:
			walkE(n.e)
		case *Not:
			walkE(n.e)
		case *And:
			walkE(n.l)
			walkE(n.r)
		case *Or:
			walkE(n.l)
			walkE(n.r)
		case *Call:
			walkE(n.f)
			for _, a := range n.args {
				walkE(a)
			}
		case *Index:
			walkE(n.obj)
			walkE(n.idx)
		case *Dot:
			walkE(n.obj)
		case *ListLit:
			for _, a := range n.items {
				walkE(a)
			}
		case *DictLit:
			for i := range n.keys {
				walkE(n.keys[i])
				walkE(n.vals[i])
			}
		case *Lambda:
			walkS(n.body)
		case *Coalesce:
			walkE(n.l)
			walkE(n.r)
		case *Propagate:
			walkE(n.e)
		}
	}
	walkS = func(ss []Stmt) {
		for _, s := range ss {
			switch n := s.(type) {
			case *Import:
				if l, ok := n.path.(*Lit); ok {
					if p, ok := l.val.(string); ok {
						add(n.line, p, true)
						continue
					}
				}
				add(n.line, "", false)
			case *If:
				walkE(n.cond)
				walkS(n.body)
				walkS(n.els)
			case *While:
				walkE(n.cond)
				walkS(n.body)
			case *For:
				walkS(n.body)
			case *ForEach:
				walkE(n.it)
				walkS(n.body)
			case *FuncDef:
				walkS(n.body)
			case *Try:
				walkS(n.body)
				walkS(n.handler)
			case *ClassDef:
				for _, m := range n.methods {
					walkS(m.body)
				}
			case *EnumDef:
				for _, m := range n.methods {
					walkS(m.body)
				}
			case *IfaceDef:
				for _, m := range n.defaults {
					walkS(m.body)
				}
			case *TestDef:
				walkS(n.body)
			case *Match:
				walkE(n.subj)
				for _, a := range n.arms {
					walkS(a.body)
				}
				walkS(n.els)
			case *Let:
				if n.val != nil {
					walkE(n.val)
				}
			case *Assign:
				walkE(n.val)
			case *ExprStmt:
				walkE(n.e)
			case *Return:
				if n.e != nil {
					walkE(n.e)
				}
			}
		}
	}
	walkS(stmts)
}

func dongGoi(args []string) int {
	script, out := "", ""
	consoleMode := "" // "": tự chọn; "gui": không có console; "console": luôn có console
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" && i+1 < len(args):
			out = args[i+1]
			i++
		case args[i] == "--giao-dien" || args[i] == "--giao-diện" || args[i] == "--khong-console" || args[i] == "--không-console":
			consoleMode = "gui"
		case args[i] == "--console":
			consoleMode = "console"
		case script == "":
			script = args[i]
		}
	}
	if script == "" {
		fmt.Fprintln(os.Stderr, "Cách dùng: vietlang --dong-goi chuong_trinh.viet [-o ten_file.exe] [--giao-dien | --console]")
		return 2
	}
	mainAbs, err := filepath.Abs(script)
	if err != nil {
		mainAbs = script
	}
	mainData, err := os.ReadFile(mainAbs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Không đọc được file: %s\n", script)
		return 2
	}
	mainDir := filepath.Dir(mainAbs)
	files := []packFile{{"__main__", mainData}}
	gui := usesGUI(decodeSource(mainData))
	seen := map[string]bool{mainAbs: true}
	type item struct {
		abs  string
		data []byte
	}
	queue := []item{{mainAbs, mainData}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		prog, perr := parseSource(decodeSource(cur.data))
		if perr != nil {
			baoLoi(perr, decodeSource(cur.data))
			fmt.Fprintf(os.Stderr, "(trong file %s)\n", filepath.Base(cur.abs))
			return 1
		}
		curDir := filepath.Dir(cur.abs)
		collectImports(prog, func(line int, p string, literal bool) {
			if !literal {
				fmt.Fprintf(os.Stderr, "Cảnh báo: %s dòng %d: đường dẫn 'nạp' không cố định, mô đun này sẽ không được nhúng.\n", filepath.Base(cur.abs), line)
				return
			}
			if filepath.IsAbs(p) {
				fmt.Fprintf(os.Stderr, "Cảnh báo: %s dòng %d: '%s' là đường dẫn tuyệt đối, sẽ không được nhúng.\n", filepath.Base(cur.abs), line, p)
				return
			}
			cand := filepath.Join(curDir, p)
			if st, err := os.Stat(cand); err != nil || st.IsDir() {
				cand += ".viet"
			}
			st, err := os.Stat(cand)
			if err != nil || st.IsDir() {
				fmt.Fprintf(os.Stderr, "Cảnh báo: %s dòng %d: không tìm thấy mô đun '%s', sẽ không được nhúng.\n", filepath.Base(cur.abs), line, p)
				return
			}
			abs, _ := filepath.Abs(cand)
			if seen[abs] {
				return
			}
			seen[abs] = true
			data, err := os.ReadFile(abs)
			if err != nil {
				return
			}
			rel, err := filepath.Rel(mainDir, abs)
			if err != nil {
				return
			}
			files = append(files, packFile{filepath.ToSlash(rel), data})
			gui = gui || usesGUI(decodeSource(data))
			queue = append(queue, item{abs, data})
		})
	}
	if out == "" {
		base := strings.TrimSuffix(filepath.Base(mainAbs), filepath.Ext(mainAbs))
		out = filepath.Join(filepath.Dir(mainAbs), base)
		if runtime.GOOS == "windows" {
			out += ".exe"
		}
	}
	self, ok := readSelf()
	if !ok {
		fmt.Fprintln(os.Stderr, "Không đọc được chính file chạy để đóng gói")
		return 1
	}
	base, _ := splitPayload(self)
	switch consoleMode {
	case "gui":
		gui = true
	case "console":
		gui = false
	}
	if isPE(base) {
		base = append([]byte(nil), base...)
		if !setPESubsystem(base, gui) {
			fmt.Fprintln(os.Stderr, "Cảnh báo: không đặt được kiểu cửa sổ cho file .exe")
		} else if gui {
			fmt.Println("Chương trình có giao diện: file .exe sẽ chạy không hiện cửa sổ đen (dùng --console nếu muốn giữ).")
		}
	}
	archive := encodeArchive(files)
	var trailer [16]byte
	binary.LittleEndian.PutUint64(trailer[:8], uint64(len(archive)))
	copy(trailer[8:], magic)
	buf := make([]byte, 0, len(base)+len(archive)+16)
	buf = append(buf, base...)
	buf = append(buf, archive...)
	buf = append(buf, trailer[:]...)
	if err := os.WriteFile(out, buf, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Không ghi được file: %s\n", out)
		return 1
	}
	fmt.Printf("Đã tạo %s (%.1f MB), nhúng %d file .viet.\n", out, float64(len(buf))/1048576, len(files))
	return 0
}

// ---------------------------------------------------------------- Kiểu cửa sổ của file .exe
func isPE(b []byte) bool { return len(b) > 0x40 && b[0] == 'M' && b[1] == 'Z' }

// setPESubsystem đặt hệ con của file .exe Windows: GUI (không mở console) hoặc console.
// Trường Subsystem nằm ở vị trí 68 của Optional Header, giống nhau cho PE32 và PE32+.
func setPESubsystem(b []byte, gui bool) bool {
	if !isPE(b) {
		return false
	}
	pe := int(binary.LittleEndian.Uint32(b[0x3c:]))
	if pe < 0 || pe+24+70 > len(b) || string(b[pe:pe+4]) != "PE\x00\x00" {
		return false
	}
	opt := pe + 24
	magic := binary.LittleEndian.Uint16(b[opt:])
	if magic != 0x10b && magic != 0x20b {
		return false
	}
	var v uint16 = 3 // IMAGE_SUBSYSTEM_WINDOWS_CUI
	if gui {
		v = 2 // IMAGE_SUBSYSTEM_WINDOWS_GUI
	}
	binary.LittleEndian.PutUint16(b[opt+68:], v)
	return true
}

// usesGUI: chương trình có dùng giao diện cửa sổ không (để tự ẩn cửa sổ console khi đóng gói).
func usesGUI(src string) (yes bool) {
	defer func() {
		if recover() != nil {
			yes = false
		}
	}()
	toks := lex(src)
	guiNames := map[string]bool{"cua_so": true, "_gd_tao": true, "_gd_tim": true, "khi_bam": true,
		"chay_giao_dien": true, "hop_thoai": true, "hoi_co_khong": true}
	for i := range toks {
		w := normWord(&toks[i])
		if guiNames[w] {
			return true
		}
		if w == "tao" && i+1 < len(toks) {
			a := normWord(&toks[i+1])
			b := ""
			if i+2 < len(toks) {
				b = normWord(&toks[i+2])
			}
			if (a == "cua" && b == "so") || a == "nut" || a == "nhan" || (a == "o" && b == "nhap") || a == "o_nhap" {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------- Dòng lệnh
const helpText = `VietLang %s - ngôn ngữ lập trình tiếng Việt (tác giả: Lê Hải Đăng)

Cách dùng:
  vietlang                              mở REPL (gõ lệnh trực tiếp)
  vietlang file.viet [đối số...]        chạy một file
  vietlang -c "in(1 + 2)"               chạy một đoạn mã
  vietlang --dong-goi file.viet [-o tên.exe] [--giao-dien | --console]
                                        đóng gói chương trình thành một file .exe chạy độc lập
                                        (chương trình có giao diện tự chạy không hiện cửa sổ đen)
  vietlang --go-loi file.viet           chạy từng bước để gỡ lỗi (điểm dừng, xem biến)
  vietlang --kiem-tra file.viet         chỉ kiểm tra cú pháp và kiểu dữ liệu, báo mọi lỗi, không chạy
  vietlang --an-toan file.viet          chạy mã chưa tin cậy ở chế độ an toàn: cấm ghi/xóa file,
                                        chạy lệnh, mạng, DLL; chỉ đọc file trong thư mục chương trình
  vietlang --khong-jit file.viet        chạy không dịch hàm ra mã máy (chỉ thông dịch, chậm hơn)
  vietlang --kiem-thu [file|thư_mục] [--loc chữ]
                                        chạy các khối  kiểm_thử "tên" ... hết
  vietlang --dinh-dang [file|thư_mục] [--kiem]
                                        sắp lại thụt lề mã (--kiem: chỉ báo file chưa đúng)
  vietlang --tao-du-an tên              tạo dự án mới (vietlang.json); --chay để chạy dự án
  vietlang --du-an                      xem các lệnh của dự án
  vietlang --goi cai|go|ds|cap_nhat     quản lý gói (thư viện .viet trong thư mục goi/)
  vietlang -h | -v | --phien-ban        trợ giúp | phiên bản
`

func main() {
	os.Exit(run())
}

func run() (code int) {
	if st, err := os.Stdout.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		stdoutTTY = true
	}
	defer func() {
		if r := recover(); r != nil {
			flushOut()
			fmt.Fprintf(os.Stderr, "Lỗi nội bộ của VietLang: %v\n", r)
			if errorBoxMode {
				showErrorBox("VietLang - Lỗi", fmt.Sprintf("Lỗi nội bộ của VietLang: %v", r))
			}
			code = 3
		}
	}()
	// Chương trình đã đóng gói: chạy script nhúng
	if files, ok := readPayload(); ok && len(files) > 0 {
		vfs := map[string]string{}
		for _, f := range files[1:] {
			vfs[f.name] = decodeSource(f.data)
		}
		errorBoxMode = !hasConsole()
		code = chayNguon(decodeSource(files[0].data), ".", os.Args[1:], vfs)
		pauseIfDoubleClicked()
		return code
	}
	args := os.Args[1:]
	for len(args) > 0 && (args[0] == "--khong-jit" || args[0] == "--không-jit") {
		jitBat = false // chạy mọi hàm bằng bộ thông dịch (để so sánh, tìm lỗi)
		args = args[1:]
	}
	if len(args) > 0 && (args[0] == "--an-toan" || args[0] == "--an-toàn") {
		safeMode = true
		args = args[1:]
		wd, _ := os.Getwd()
		setSafeRoot(wd)
	}
	for len(args) > 0 && (args[0] == "--khong-jit" || args[0] == "--không-jit") {
		jitBat = false
		args = args[1:]
	}
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "/?":
			fmt.Printf(helpText, version)
			return 0
		case "-v", "--version", "--phien-ban", "--phiên-bản":
			fmt.Println("VietLang " + version + " - tác giả: " + author)
			return 0
		case "--dong-goi", "--đóng-gói":
			return dongGoi(args[1:])
		case "--go-loi", "--gỡ-lỗi":
			return goLoi(args[1:])
		case "--goi", "--gói":
			return goiCmd(args[1:])
		case "--kiem-tra", "--kiểm-tra":
			return kiemTraCmd(args[1:])
		case "--kiem-thu", "--kiểm-thử":
			return kiemThuCmd(args[1:])
		case "--dinh-dang", "--định-dạng":
			return dinhDangCmd(args[1:])
		case "--tao-du-an", "--tạo-dự-án":
			return taoDuAnCmd(args[1:])
		case "--chay", "--chạy":
			return chayDuAnCmd(args[1:])
		case "--du-an", "--dự-án":
			fmt.Print(duAnHelp)
			return 0
		case "-c":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "Thiếu đoạn mã sau -c")
				return 2
			}
			wd, _ := os.Getwd()
			return chayNguon(args[1], wd, args[2:], nil)
		}
		code = chayFile(args[0], args[1:])
		pauseIfDoubleClicked()
		return code
	}
	return repl()
}

// pauseIfDoubleClicked: trên Windows, nếu người dùng bấm đúp file .exe thì cửa sổ sẽ đóng
// ngay khi chạy xong; chờ nhấn Enter để kịp đọc kết quả.
func pauseIfDoubleClicked() {
	if exclusiveConsole() {
		fmt.Fprint(os.Stderr, "\nNhấn Enter để đóng...")
		readStdinLine()
	}
}

var _ = path.Join
