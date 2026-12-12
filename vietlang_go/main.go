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

const version = "1.2"

const author = "Lê Hải Đăng"

// ---------------------------------------------------------------- Xuất / nhập
var stdout = bufio.NewWriterSize(os.Stdout, 64*1024)
var stdoutTTY bool

func writeOut(s string) {
	stdout.WriteString(s)
	if stdoutTTY {
		stdout.Flush()
	}
}

func flushOut() { stdout.Flush() }
func flushIfTTY() {
	if stdoutTTY {
		stdout.Flush()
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
func baoLoi(e *VietError, src string) {
	flushOut()
	fmt.Fprintln(os.Stderr, e.Error())
	if e.Src != "" {
		src = e.Src
	}
	if src != "" && e.Line > 0 {
		lines := strings.Split(src, "\n")
		if e.Line >= 1 && e.Line <= len(lines) {
			fmt.Fprintf(os.Stderr, "   %d | %s\n", e.Line, strings.TrimSpace(lines[e.Line-1]))
		}
	}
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
	return chayNguon(decodeSource(data), filepath.Dir(abs), argv, nil)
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
	for i := 0; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			out = args[i+1]
			i++
		} else if script == "" {
			script = args[i]
		}
	}
	if script == "" {
		fmt.Fprintln(os.Stderr, "Cách dùng: vietlang --dong-goi chuong_trinh.viet [-o ten_file.exe]")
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

// ---------------------------------------------------------------- Dòng lệnh
const helpText = `VietLang %s - ngôn ngữ lập trình tiếng Việt (tác giả: Lê Hải Đăng)

Cách dùng:
  vietlang                              mở REPL (gõ lệnh trực tiếp)
  vietlang file.viet [đối số...]        chạy một file
  vietlang -c "in(1 + 2)"               chạy một đoạn mã
  vietlang --dong-goi file.viet [-o tên.exe]
                                        đóng gói chương trình thành một file .exe chạy độc lập
  vietlang --go-loi file.viet           chạy từng bước để gỡ lỗi (điểm dừng, xem biến)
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
			code = 3
		}
	}()
	// Chương trình đã đóng gói: chạy script nhúng
	if files, ok := readPayload(); ok && len(files) > 0 {
		vfs := map[string]string{}
		for _, f := range files[1:] {
			vfs[f.name] = decodeSource(f.data)
		}
		code = chayNguon(decodeSource(files[0].data), ".", os.Args[1:], vfs)
		pauseIfDoubleClicked()
		return code
	}
	args := os.Args[1:]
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
