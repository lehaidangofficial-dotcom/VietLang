package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"unicode"
)

const (
	ctlNone = iota
	ctlBreak
	ctlContinue
	ctlReturn
)

const maxCallDepth = 10000

type Interp struct {
	cmc chiMucChuoi // giai đoạn 14: thông tin chỉ số của chuỗi vừa dùng (chuoi_nhanh.go)
	// giai đoạn 4: chế độ --kiem-thu và các khối kiểm_thử đã gặp
	cheDoKiemThu  bool
	dsKiemThu     []*kiemThuCa
	root, globals *Env
	depth         int
	stop          int32
	baseDir       string
	modules       map[string]*Module
	curMod        *ModInfo
	callLine      int
	retVal        Value
	flowLine      int
	argv          []string
	vfs           map[string]string // file nhúng khi chạy chương trình đã đóng gói
	envPool       []*Env            // Env của hàm đã gọi xong, tái sử dụng để đỡ cấp phát
	astack        []Value           // ngăn xếp đối số cho hàm có sẵn (không giữ lại sau khi gọi xong)
	asp           int
	ticks         int      // đếm bước để nhường lượt cho luồng khác
	tg            *theGioi // thế giới của bộ thông dịch này; nil = chương trình chính
	hopSo                  // lô số đóng hộp sẵn (riêng từng bộ thông dịch)
}

func newInterp() *Interp {
	it := &Interp{}
	it.root = newDenseEnv(nil)
	it.globals = newDenseEnv(it.root)
	wd, _ := os.Getwd()
	it.baseDir = wd
	it.modules = map[string]*Module{}
	it.astack = make([]Value, 4096)
	installBuiltins(it)
	if safeMode {
		applySafeMode(it)
	}
	return it
}

// ---------------------------------------------------------------- Lỗi
func (it *Interp) errf(line int, format string, a ...interface{}) *VietError {
	e := &VietError{Msg: fmt.Sprintf(format, a...), Line: line}
	if it.curMod != nil {
		e.File, e.Src = it.curMod.name, it.curMod.src
	}
	return e
}

func (it *Interp) fail(line int, format string, a ...interface{}) {
	panic(it.errf(line, format, a...))
}

// bfail: lỗi từ hàm có sẵn, gắn số dòng của lời gọi.
func (it *Interp) bfail(format string, a ...interface{}) {
	panic(it.errf(it.callLine, format, a...))
}

// ---------------------------------------------------------------- Chạy chương trình
// runProgram chạy chương trình ở phạm vi toàn cục. Trả về lỗi (nếu có) hoặc mã thoát.
func (it *Interp) runProgram(prog []Stmt, echo bool) (verr *VietError, exit *exitSignal) {
	defer func() {
		if r := recover(); r != nil {
			switch x := r.(type) {
			case *VietError:
				verr = x
			case exitSignal:
				exit = &x
			default:
				panic(r)
			}
		}
	}()
	gil.Lock()
	defer gil.Unlock()
	mainInterp = it
	it.depth = 0
	it.asp = 0
	it.curMod = nil
	for _, st := range prog {
		if echo {
			if es, ok := st.(*ExprStmt); ok {
				v := it.eval(es.e, it.globals)
				if v != nil {
					fmt.Fprintln(stdout, it.toRepr(v))
					flushIfTTY()
				}
				continue
			}
		}
		switch it.execStmt(st, it.globals) {
		case ctlReturn:
			it.fail(it.flowLine, "'trả' chỉ dùng được bên trong hàm")
		case ctlBreak:
			it.fail(it.flowLine, "'thoát' chỉ dùng được bên trong vòng lặp")
		case ctlContinue:
			it.fail(it.flowLine, "'tiếp' chỉ dùng được bên trong vòng lặp")
		}
	}
	return
}

func (it *Interp) execBlock(stmts []Stmt, env *Env) int {
	for _, s := range stmts {
		if c := it.execStmt(s, env); c != ctlNone {
			return c
		}
	}
	return ctlNone
}

func (it *Interp) checkStop(line int) {
	if it.nhieuLuong() {
		it.tick()
	}
	if atomic.LoadInt32(&it.stop) != 0 {
		it.fail(line, "Chương trình bị dừng bởi người dùng")
	}
}

func (it *Interp) execStmt(st Stmt, env *Env) int {
	if debugOn && it.tg == nil {
		it.debugHook(st, env)
	}
	switch s := st.(type) {
	case *ExprStmt:
		it.eval(s.e, env)
	case *Let:
		var v Value
		if s.val != nil {
			v = it.eval(s.val, env)
			if s.kieu != nil {
				if !khopE(v, s.kieu, env) {
					it.fail(s.line, "Biến '%s' khai báo kiểu %s nhưng nhận %s", s.name, moTaKieuB(s.kieu, timTV(env)), it.moTa(v))
				}
				ganKieuPhanTu(v, s.kieu)
			}
		}
		if s.hang || env.consts != nil {
			it.khaiBaoHang(s, env)
		}
		env.setLocal(s.sym, v)
	case *Assign:
		it.assign(s, env)
	case *If:
		if truthy(it.eval(s.cond, env)) {
			return it.execBlock(s.body, env)
		} else if s.els != nil {
			return it.execBlock(s.els, env)
		}
	case *While:
		for truthy(it.eval(s.cond, env)) {
			it.checkStop(s.line)
			c := it.execBlock(s.body, env)
			if c == ctlBreak {
				break
			}
			if c == ctlReturn {
				return c
			}
		}
	case *For:
		return it.execFor(s, env)
	case *ForEach:
		return it.execForEach(s, env)
	case *FuncDef:
		env.setLocal(s.sym, &Func{name: s.name, params: s.params, body: s.body, env: env, mod: it.curMod, info: s.info, tg: it.tg})
	case *Return:
		var v Value
		if s.e != nil {
			v = it.eval(s.e, env)
		}
		it.retVal = v
		it.flowLine = s.line
		return ctlReturn
	case *Break:
		it.flowLine = s.line
		return ctlBreak
	case *Continue:
		it.flowLine = s.line
		return ctlContinue
	case *Try:
		ctl, msg, caught := it.tryBody(s.body, env)
		if !caught {
			return ctl
		}
		if s.v != "" {
			env.setLocal(s.vs, msg)
		}
		return it.execBlock(s.handler, env)
	case *ClassDef:
		it.execClass(s, env)
	case *Import:
		it.execImport(s, env)
	default:
		if c, ok := it.execExt(st, env); ok {
			return c
		}
		panic(fmt.Sprintf("câu lệnh không biết: %T", st))
	}
	return ctlNone
}

func (it *Interp) tryBody(body []Stmt, env *Env) (ctl int, msg string, caught bool) {
	depth, mod, asp := it.depth, it.curMod, it.asp
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(*VietError); ok {
				it.depth, it.curMod, it.asp = depth, mod, asp
				caught = true
				msg = ve.Msg
				return
			}
			panic(r)
		}
	}()
	ctl = it.execBlock(body, env)
	return
}

func (it *Interp) assign(s *Assign, env *Env) {
	val := it.eval(s.val, env)
	if s.kieu != nil {
		if !khopE(val, s.kieu, env) {
			switch t := s.target.(type) {
			case *Var:
				it.fail(s.line, "Biến '%s' có kiểu %s, không gán được %s", t.name, moTaKieuB(s.kieu, timTV(env)), it.moTa(val))
			default:
				it.fail(s.line, "Phần tử của danh sách / từ điển cần kiểu %s nhưng được gán %s", moTaKieuB(s.kieu, timTV(env)), it.moTa(val))
			}
		}
		if _, ok := s.target.(*Var); ok {
			ganKieuPhanTu(val, s.kieu)
		}
	}
	switch t := s.target.(type) {
	case *Var:
		owner := env.owner(t.sym)
		if owner == nil {
			it.fail(s.line, "Biến '%s' chưa được khai báo (hãy dùng: đặt %s = ...)", t.name, t.name)
		}
		if owner == it.root {
			it.fail(s.line, "'%s' là tên có sẵn của ngôn ngữ; dùng 'đặt %s = ...' để tạo biến riêng", t.name, t.name)
		}
		if owner.consts != nil && owner.consts[t.sym] != nil {
			it.fail(s.line, "'%s' là hằng (khai báo ở dòng %d), không gán lại được", t.name, owner.consts[t.sym].line)
		}
		owner.setLocal(t.sym, val)
	case *Dot:
		obj := it.eval(t.obj, env)
		if o, ok := obj.(*Object); ok {
			if o.cls.ftypes != nil {
				it.kiemThuocTinh(o, t.name, val, s.line)
			}
			it.ganDot(o, t, val)
			return
		}
		it.setAttr(obj, t.name, val, s.line)
	case *Index:
		obj := it.eval(t.obj, env)
		idx := it.eval(t.idx, env)
		if s.kieuKhoa != nil && !khop(idx, s.kieuKhoa) {
			it.fail(s.line, "Khóa của từ điển cần kiểu %s nhưng nhận %s", s.kieuKhoa, it.moTa(idx))
		}
		it.setIndex(obj, idx, val, s.line)
	}
}

func (it *Interp) execFor(s *For, env *Env) int {
	it.kiemBienLap(s.v, s.vs, env, s.line)
	a := it.eval(s.a, env)
	b := it.eval(s.b, env)
	var st Value = int64(1)
	if s.step != nil {
		st = it.eval(s.step, env)
	}
	for _, x := range []Value{a, b, st} {
		if !isNum(x) {
			it.fail(s.line, "'lặp ... từ ... đến ...' cần các giá trị là số, nhưng gặp %s", loai(x))
		}
	}
	if cmpNum(st, int64(0)) == 0 {
		it.fail(s.line, "'bước' không được bằng 0")
	}
	// đường nhanh cho số nguyên 64 bit
	if ai, ok := a.(int64); ok {
		if bi, ok := b.(int64); ok {
			if si, ok := st.(int64); ok && abs64(ai) < 1<<60 && abs64(bi) < 1<<60 && abs64(si) < 1<<60 {
				// vòng lặp nhiều lần lặp: thử dịch riêng ra mã máy (jit_vong.go)
				soLan := soLanLap(ai, bi, si)
				if soLan >= jitVongToiThieu && it.thuJitVong(s, env, soLan) {
					return ctlNone
				}
				// danh sách được thêm phần tử ở mỗi lần lặp: sau lần lặp đầu (đã biết loại
				// phần tử) cấp sẵn chỗ cho các lần còn lại
				choSan := soLan >= 1024 && len(s.themMoi) > 0
				for i := ai; (si > 0 && i <= bi) || (si < 0 && i >= bi); i += si {
					it.checkStop(s.line)
					env.setLocal(s.vs, it.boxInt(i))
					c := it.execBlock(s.body, env)
					if choSan {
						choSan = false
						for _, sym := range s.themMoi {
							if l, ok := env.lookupVal(sym).(*List); ok {
								l.choSan(int(min(soLan-1, 1<<22)))
							}
						}
					}
					if c == ctlBreak {
						break
					}
					if c == ctlReturn {
						return c
					}
				}
				return ctlNone
			}
		}
	}
	positive := cmpNum(st, int64(0)) > 0
	i := a
	for {
		c := cmpNum(i, b)
		if (positive && c > 0) || (!positive && c < 0) {
			break
		}
		it.checkStop(s.line)
		env.setLocal(s.vs, i)
		cc := it.execBlock(s.body, env)
		if cc == ctlBreak {
			break
		}
		if cc == ctlReturn {
			return cc
		}
		i = it.numOp(opAdd, i, st, s.line)
	}
	return ctlNone
}

// soLanLap: số lần lặp của 'lặp v từ a đến b bước s' (s khác 0, các số nhỏ hơn 2^60).
func soLanLap(a, b, s int64) int64 {
	switch {
	case s > 0 && b >= a:
		return (b-a)/s + 1
	case s < 0 && b <= a:
		return (a-b)/(-s) + 1
	}
	return 0
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func (it *Interp) execForEach(s *ForEach, env *Env) int {
	it.kiemBienLap(s.v, s.vs, env, s.line)
	coll := it.eval(s.it, env)
	var items []Value
	switch c := coll.(type) {
	case *List:
		if c.loai() != lkChung {
			// danh sách lưu thẳng số: chép dãy số (lặp trên bản chép như dạng chung)
			// rồi đóng hộp từng số khi tới lượt
			ban := &List{phu: &listPhu{loai: c.phu.loai, so: banChep(c.phu.so), thuc: banChep(c.phu.thuc)}}
			for i := 0; i < ban.dai(); i++ {
				it.checkStop(s.line)
				env.setLocal(s.vs, ban.lay(i, &it.hopSo))
				k := it.execBlock(s.body, env)
				if k == ctlBreak {
					break
				}
				if k == ctlReturn {
					return k
				}
			}
			return ctlNone
		}
		items = append([]Value(nil), c.ds()...)
	case string:
		for _, r := range c {
			items = append(items, string(r))
		}
	case *Dict:
		items = append([]Value(nil), c.keys...)
	default:
		if ev, ok := coll.(extIndexable); ok {
			n := ev.extLen()
			items = make([]Value, n)
			for i := 0; i < n; i++ {
				items[i] = ev.extGet(it, i, s.line)
			}
			break
		}
		it.fail(s.line, "'lặp mỗi' cần danh sách, chuỗi hoặc từ điển, nhưng gặp %s", loai(coll))
	}
	for _, x := range items {
		it.checkStop(s.line)
		env.setLocal(s.vs, x)
		c := it.execBlock(s.body, env)
		if c == ctlBreak {
			break
		}
		if c == ctlReturn {
			return c
		}
	}
	return ctlNone
}

func (it *Interp) execClass(s *ClassDef, env *Env) {
	var parent *Class
	if s.parent != nil {
		pv := it.eval(s.parent, env)
		pc, ok := pv.(*Class)
		if !ok {
			it.fail(s.line, "Sau 'kế_thừa' phải là một lớp, nhưng gặp %s", loai(pv))
		}
		parent = pc
	}
	ms := map[string]*Func{}
	for _, m := range s.methods {
		ms[canon(m.name)] = &Func{name: m.name, params: m.params, body: m.body, env: env, mod: it.curMod, info: m.info, tg: it.tg}
	}
	var fs []classField
	var ft map[string]*Kieu
	if parent != nil && parent.ftypes != nil {
		ft = map[string]*Kieu{}
		for k, v := range parent.ftypes {
			ft[k] = v
		}
	}
	for _, f := range s.fields {
		fs = append(fs, classField{f, env, it.curMod})
		if f.kieu != nil {
			if ft == nil {
				ft = map[string]*Kieu{}
			}
			ft[f.name] = f.kieu
		}
	}
	cls := &Class{name: s.name, parent: parent, methods: ms, it: it, fields: fs, ftypes: ft, tg: it.tg}
	if len(s.ifaces) > 0 {
		cls.ifaces = it.thucHienGiaoDien("Lớp", s.name, s.ifaces, env, s.line,
			func(n string) *Func { f, _ := cls.find(n); return f },
			func(n string, f *Func) { ms[n] = f })
	}
	cls.ktFn, cls.ktOwner = cls.find("khởi_tạo")
	env.setLocal(s.sym, cls)
}

// ---------------------------------------------------------------- Mô đun
func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if !(unicode.IsLetter(r) || r == '_' || (i > 0 && unicode.IsDigit(r))) {
			return false
		}
	}
	return true
}

func (it *Interp) execImport(s *Import, env *Env) {
	pv := it.eval(s.path, env)
	p, ok := pv.(string)
	if !ok {
		it.fail(s.line, "'nạp' cần đường dẫn là một chuỗi, nhưng gặp %s", loai(pv))
	}
	mod, display := it.loadByPath(p, s.line)
	name := s.alias
	if name == "" {
		name = display
		if !isIdentifier(name) {
			it.fail(s.line, "Hãy đặt tên cho mô đun: nạp \"%s\" là tên", p)
		}
	}
	env.setLocalName(name, mod)
}

// loadByPath tìm và nạp mô đun; trả về mô đun và tên mặc định (tên file không đuôi).
func (it *Interp) loadByPath(p string, line int) (*Module, string) {
	// 1. file nhúng trong .exe
	if it.vfs != nil && !filepath.IsAbs(p) && !isDiskBase(it.baseDir) {
		key := path.Clean(path.Join(it.baseDir, filepath.ToSlash(p)))
		for _, k := range []string{key, key + ".viet"} {
			if src, ok := it.vfs[k]; ok {
				return it.loadModule("vfs:"+k, path.Base(k), src, path.Dir(k), line), baseNoExt(path.Base(k))
			}
		}
	}
	// 2. file trên đĩa
	full := p
	if !filepath.IsAbs(p) {
		full = filepath.Join(it.baseDir, p)
	}
	if _, err := os.Stat(full); err != nil {
		if _, err2 := os.Stat(full + ".viet"); err2 == nil {
			full += ".viet"
		}
	}
	st, err := os.Stat(full)
	fromGoi := false
	if err != nil || st.IsDir() {
		if g := goiResolve(it.baseDir, p); g != "" {
			full = g
			st, err = os.Stat(full)
			fromGoi = true
		}
	}
	if err != nil || st.IsDir() {
		it.fail(line, "Không tìm thấy file mô đun: %s", p)
	}
	real := full
	if r, err := filepath.EvalSymlinks(full); err == nil {
		real = r
	}
	if abs, err := filepath.Abs(real); err == nil {
		real = abs
	}
	if safeMode && !safeModuleOK(real) {
		it.fail(line, "Chế độ an toàn: chỉ được nạp mô đun trong thư mục của chương trình, không được nạp '%s'", p)
	}
	if m, ok := it.modules[real]; ok {
		return m, baseNoExt(filepath.Base(real))
	}
	data, err := os.ReadFile(real)
	if err != nil {
		it.fail(line, "Không đọc được file mô đun: %s", p)
	}
	if fromGoi {
		if msg := goiVerify(full, data); msg != "" {
			it.fail(line, "%s", msg)
		}
	}
	src := decodeSource(data)
	return it.loadModule(real, filepath.Base(real), src, filepath.Dir(real), line), baseNoExt(filepath.Base(real))
}

func isDiskBase(dir string) bool { return filepath.IsAbs(dir) }

func baseNoExt(name string) string {
	ext := filepath.Ext(name)
	return name[:len(name)-len(ext)]
}

func decodeSource(data []byte) string {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	return string(data)
}

func (it *Interp) loadModule(key, fname, src, dir string, line int) *Module {
	if m, ok := it.modules[key]; ok {
		return m
	}
	mod := &Module{name: fname, env: newDenseEnv(it.root)}
	it.modules[key] = mod
	oldBase, oldMod, oldDepth := it.baseDir, it.curMod, it.depth
	it.baseDir, it.curMod = dir, &ModInfo{name: fname, src: src}
	ok := false
	defer func() {
		it.baseDir, it.curMod = oldBase, oldMod
		if !ok {
			delete(it.modules, key)
			it.depth = oldDepth
		}
	}()
	prog, perr := parseSource(src)
	if perr != nil {
		perr.File, perr.Src = fname, src
		panic(perr)
	}
	if it.execBlock(prog, mod.env) != ctlNone {
		it.fail(line, "'trả', 'thoát', 'tiếp' không dùng được ngoài hàm/vòng lặp (trong mô đun %s)", fname)
	}
	ok = true
	return mod
}

// ---------------------------------------------------------------- Biểu thức
func (it *Interp) eval(e Expr, env *Env) Value {
	switch n := e.(type) {
	case *Lit:
		return n.val
	case *Var:
		for k := env; k != nil; k = k.parent {
			if v, ok := k.getLocal(n.sym); ok {
				return v
			}
		}
		it.fail(n.line, "Biến '%s' chưa được khai báo", n.name)
	case *Bin:
		l := it.eval(n.l, env)
		r := it.eval(n.r, env)
		return it.binop(n.op, l, r, n.line)
	case *Call:
		var f Value
		if d, ok := n.f.(*Dot); ok {
			obj := it.eval(d.obj, env)
			o, ok := obj.(*Object)
			if !ok {
				f = it.giaTriDot(obj, d)
			} else if m, owner, v := it.timPhuongThuc(o, d); m != nil {
				if len(n.args) == len(m.params) {
					return it.goiPhuongThuc(m, owner, o, n, env)
				}
				f = &Bound{m, o, owner}
			} else {
				f = v
			}
		} else {
			f = it.eval(n.f, env)
		}
		switch fn := f.(type) {
		case *Func:
			if len(n.args) == len(fn.params) {
				return it.callDirect(fn, n, env)
			}
		case *Builtin:
			return it.callBuiltin(fn, n, env)
		case *Class:
			return it.taoDoiTuong(fn, n, env)
		}
		args := make([]Value, len(n.args))
		for i, a := range n.args {
			args[i] = it.eval(a, env)
		}
		return it.call(f, args, n.line)
	case *Index:
		return it.getIndex(it.eval(n.obj, env), it.eval(n.idx, env), n.line)
	case *Dot:
		obj := it.eval(n.obj, env)
		if o, ok := obj.(*Object); ok {
			return it.docDot(o, n)
		}
		return it.giaTriDot(obj, n)
	case *And:
		a := it.eval(n.l, env)
		if !truthy(a) {
			return a
		}
		return it.eval(n.r, env)
	case *Or:
		a := it.eval(n.l, env)
		if truthy(a) {
			return a
		}
		return it.eval(n.r, env)
	case *Not:
		return !truthy(it.eval(n.e, env))
	case *Neg:
		v := it.eval(n.e, env)
		switch x := v.(type) {
		case int64:
			if x == math.MinInt64 {
				return new(big.Int).Neg(big.NewInt(x))
			}
			return -x
		case float64:
			return -x
		case *big.Int:
			return normBig(new(big.Int).Neg(x))
		}
		it.fail(n.line, "Không thể đổi dấu của giá trị loại %s", loai(v))
	case *ListLit:
		items := make([]Value, len(n.items))
		for i, x := range n.items {
			items[i] = it.eval(x, env)
		}
		return danhSachTu(items)
	case *DictLit:
		d := newDict()
		for i, k := range n.keys {
			key := it.eval(k, env)
			val := it.eval(n.vals[i], env)
			if !d.set(key, val) {
				it.fail(n.line, "Khóa của từ điển phải là số, chuỗi hoặc logic")
			}
		}
		return d
	case *Lambda:
		return &Func{name: "(vô danh)", params: n.params, body: n.body, env: env, mod: it.curMod, info: n.info, tg: it.tg}
	default:
		if v, ok := it.evalExt(e, env); ok {
			return v
		}
		panic(fmt.Sprintf("biểu thức không biết: %T", e))
	}
	return nil
}

// ---------------------------------------------------------------- Phép toán
func (it *Interp) contains(container, x Value, line int) bool {
	switch c := container.(type) {
	case string:
		xs, ok := x.(string)
		if !ok {
			it.fail(line, "'trong' với chuỗi cần một chuỗi, nhưng gặp %s", loai(x))
		}
		return strings.Contains(c, xs)
	case *List:
		for _, i := range c.ds() {
			if equals(x, i) {
				return true
			}
		}
		return false
	case *Dict:
		_, found, _ := c.get(x)
		return found
	}
	it.fail(line, "'trong' cần danh sách, chuỗi hoặc từ điển, nhưng gặp %s", loai(container))
	return false
}

func (it *Interp) binop(op int, a, b Value, line int) Value {
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok {
			switch op {
			case opAdd:
				if c := x + y; (x^c)&(y^c) >= 0 {
					return it.boxInt(c)
				}
			case opSub:
				if c := x - y; (x^y)&(x^c) >= 0 {
					return it.boxInt(c)
				}
			case opMul:
				if x > -(1<<31) && x < 1<<31 && y > -(1<<31) && y < 1<<31 {
					return it.boxInt(x * y)
				}
			case opMod:
				if y > 0 && x >= 0 {
					return it.boxInt(x % y)
				}
			case opFloorDiv:
				if y > 0 && x >= 0 {
					return it.boxInt(x / y)
				}
			case opDiv:
				if y > 0 && x%y == 0 {
					return it.boxInt(x / y)
				}
			case opEq:
				return x == y
			case opNe:
				return x != y
			case opLt:
				return x < y
			case opGt:
				return x > y
			case opLe:
				return x <= y
			case opGe:
				return x >= y
			}
		}
	} else if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			switch op {
			case opAdd:
				return it.boxFloat(x + y)
			case opSub:
				return it.boxFloat(x - y)
			case opMul:
				return it.boxFloat(x * y)
			case opDiv:
				if y != 0 {
					return it.boxFloat(x / y)
				}
			case opLt:
				return x < y
			case opGt:
				return x > y
			case opLe:
				return x <= y
			case opGe:
				return x >= y
			}
		}
	}
	switch op {
	case opEq:
		return equals(a, b)
	case opNe:
		return !equals(a, b)
	case opIn:
		return it.contains(b, a, line)
	case opLt, opGt, opLe, opGe:
		if isNum(a) && isNum(b) {
			_, af := a.(float64)
			_, bf := b.(float64)
			if af || bf {
				x, ok1 := toFloat(a)
				y, ok2 := toFloat(b)
				if ok1 && ok2 {
					switch op {
					case opLt:
						return x < y
					case opGt:
						return x > y
					case opLe:
						return x <= y
					}
					return x >= y
				}
			}
			c := cmpNum(a, b)
			switch op {
			case opLt:
				return c < 0
			case opGt:
				return c > 0
			case opLe:
				return c <= 0
			}
			return c >= 0
		}
		if x, ok := a.(string); ok {
			if y, ok := b.(string); ok {
				switch op {
				case opLt:
					return x < y
				case opGt:
					return x > y
				case opLe:
					return x <= y
				}
				return x >= y
			}
		}
		it.fail(line, "Không thể so sánh %s với %s bằng '%s'", loai(a), loai(b), opNames[op])
	case opAdd:
		x, as := a.(string)
		y, bs := b.(string)
		if as || bs {
			if !as {
				x = it.toStr(a)
			}
			if !bs {
				y = it.toStr(b)
			}
			return it.noiChuoi(x, y)
		}
		if isNum(a) && isNum(b) {
			return it.numOp(op, a, b, line)
		}
		if x, ok := a.(*List); ok {
			if y, ok := b.(*List); ok {
				items := make([]Value, 0, len(x.ds())+len(y.ds()))
				items = append(items, x.ds()...)
				items = append(items, y.ds()...)
				return &List{vals: items}
			}
		}
		it.fail(line, "Không thể cộng %s với %s", loai(a), loai(b))
	case opMul:
		if isNum(a) && isNum(b) {
			return it.numOp(op, a, b, line)
		}
		if n, ok := repeatCount(b); ok {
			if r, ok := it.repeat(a, n, line); ok {
				return r
			}
		}
		if n, ok := repeatCount(a); ok {
			if r, ok := it.repeat(b, n, line); ok {
				return r
			}
		}
		it.fail(line, "Không thể nhân %s với %s", loai(a), loai(b))
	default:
		if !(isNum(a) && isNum(b)) {
			it.fail(line, "Không thể dùng '%s' với %s và %s", opNames[op], loai(a), loai(b))
		}
		return it.numOp(op, a, b, line)
	}
	return nil
}

// repeatCount: số nguyên dùng để lặp chuỗi/danh sách (số quá lớn tính là rất lớn).
func repeatCount(v Value) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case *big.Int:
		if x.Sign() < 0 {
			return -1, true
		}
		return math.MaxInt64, true
	}
	return 0, false
}

func (it *Interp) repeat(v Value, n int64, line int) (Value, bool) {
	if n < 0 {
		n = 0
	}
	switch x := v.(type) {
	case string:
		if int64(len(x))*min64(n, 1<<40) > 10000000 && n > 0 {
			it.fail(line, "Kết quả quá lớn")
		}
		return strings.Repeat(x, int(n)), true
	case *List:
		if int64(len(x.ds()))*min64(n, 1<<40) > 10000000 && n > 0 {
			it.fail(line, "Kết quả quá lớn")
		}
		lan := 0 // n lớn hơn 10 triệu chỉ xảy ra khi danh sách rỗng: kết quả vẫn rỗng
		if n > 0 && n <= 10000000 {
			lan = int(n)
		}
		items := make([]Value, 0, len(x.ds())*lan)
		for i := 0; i < lan; i++ {
			items = append(items, x.ds()...)
		}
		return &List{vals: items}, true
	}
	return nil, false
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// numOp: phép toán số học giữa hai số (int64, *big.Int, float64).
func (it *Interp) numOp(op int, a, b Value, line int) Value {
	if op == opPow {
		if cmpNum(b, int64(10000)) > 0 && cmpNum(absNum(a), int64(1)) > 0 {
			it.fail(line, "Số mũ quá lớn")
		}
	}
	_, af := a.(float64)
	_, bf := b.(float64)
	if af || bf {
		x, ok1 := toFloat(a)
		y, ok2 := toFloat(b)
		if !ok1 || !ok2 {
			it.fail(line, "Số quá lớn")
		}
		return it.floatOp(op, x, y, line)
	}
	return it.intOp(op, a, b, line)
}

func absNum(v Value) Value {
	switch x := v.(type) {
	case int64:
		if x < 0 {
			if x == math.MinInt64 {
				return new(big.Int).Neg(big.NewInt(x))
			}
			return -x
		}
		return x
	case float64:
		return math.Abs(x)
	case *big.Int:
		return new(big.Int).Abs(x)
	}
	return v
}

func (it *Interp) floatOp(op int, x, y float64, line int) Value {
	switch op {
	case opAdd:
		return x + y
	case opSub:
		return x - y
	case opMul:
		return x * y
	case opDiv:
		if y == 0 {
			it.fail(line, "Chia cho 0")
		}
		return x / y
	case opFloorDiv:
		if y == 0 {
			it.fail(line, "Chia cho 0")
		}
		return math.Floor(x / y)
	case opMod:
		if y == 0 {
			it.fail(line, "Chia cho 0")
		}
		m := math.Mod(x, y)
		if m != 0 && (m < 0) != (y < 0) {
			m += y
		}
		return m
	case opPow:
		if x == 0 && y < 0 {
			it.fail(line, "Chia cho 0")
		}
		if x < 0 && y != math.Trunc(y) {
			it.fail(line, "Kết quả của lũy thừa không phải số thực")
		}
		r := math.Pow(x, y)
		if math.IsInf(r, 0) && !math.IsInf(x, 0) && !math.IsInf(y, 0) {
			it.fail(line, "Số quá lớn")
		}
		return r
	}
	return nil
}

func (it *Interp) intOp(op int, a, b Value, line int) Value {
	x, xok := a.(int64)
	y, yok := b.(int64)
	if xok && yok {
		switch op {
		case opAdd:
			if c := x + y; (x^c)&(y^c) >= 0 {
				return c
			}
		case opSub:
			if c := x - y; (x^y)&(x^c) >= 0 {
				return c
			}
		case opMul:
			if x == 0 || y == 0 {
				return int64(0)
			}
			c := x * y
			if c/y == x && !(x == -1 && y == math.MinInt64) && !(y == -1 && x == math.MinInt64) {
				return c
			}
		case opDiv:
			if y == 0 {
				it.fail(line, "Chia cho 0")
			}
			if !(x == math.MinInt64 && y == -1) {
				if x%y == 0 {
					return x / y
				}
				return float64(x) / float64(y)
			}
		case opFloorDiv:
			if y == 0 {
				it.fail(line, "Chia cho 0")
			}
			if !(x == math.MinInt64 && y == -1) {
				q := x / y
				if x%y != 0 && ((x < 0) != (y < 0)) {
					q--
				}
				return q
			}
		case opMod:
			if y == 0 {
				it.fail(line, "Chia cho 0")
			}
			r := x % y
			if r != 0 && ((r < 0) != (y < 0)) {
				r += y
			}
			return r
		case opPow:
			if y < 0 {
				if x == 0 {
					it.fail(line, "Chia cho 0")
				}
				return math.Pow(float64(x), float64(y))
			}
			if y <= 64 {
				res := int64(1)
				okp := true
				for i := int64(0); i < y; i++ {
					if res != 0 && x != 0 {
						c := res * x
						if c/x != res || (x == -1 && res == math.MinInt64) {
							okp = false
							break
						}
						res = c
					} else {
						res = 0
					}
				}
				if okp {
					return res
				}
			}
		}
	}
	bx, by := toBig(a), toBig(b)
	switch op {
	case opAdd:
		return normBig(new(big.Int).Add(bx, by))
	case opSub:
		return normBig(new(big.Int).Sub(bx, by))
	case opMul:
		return normBig(new(big.Int).Mul(bx, by))
	case opDiv:
		if by.Sign() == 0 {
			it.fail(line, "Chia cho 0")
		}
		q, r := new(big.Int).QuoRem(bx, by, new(big.Int))
		if r.Sign() == 0 {
			return normBig(q)
		}
		f, _ := new(big.Rat).SetFrac(bx, by).Float64()
		if math.IsInf(f, 0) {
			it.fail(line, "Số quá lớn")
		}
		return f
	case opFloorDiv:
		if by.Sign() == 0 {
			it.fail(line, "Chia cho 0")
		}
		q, r := new(big.Int).QuoRem(bx, by, new(big.Int))
		if r.Sign() != 0 && (r.Sign() < 0) != (by.Sign() < 0) {
			q.Sub(q, big.NewInt(1))
		}
		return normBig(q)
	case opMod:
		if by.Sign() == 0 {
			it.fail(line, "Chia cho 0")
		}
		_, r := new(big.Int).QuoRem(bx, by, new(big.Int))
		if r.Sign() != 0 && (r.Sign() < 0) != (by.Sign() < 0) {
			r.Add(r, by)
		}
		return normBig(r)
	case opPow:
		if by.Sign() < 0 {
			if bx.Sign() == 0 {
				it.fail(line, "Chia cho 0")
			}
			fx, ok1 := toFloat(a)
			fy, ok2 := toFloat(b)
			if !ok1 || !ok2 {
				it.fail(line, "Số quá lớn")
			}
			return math.Pow(fx, fy)
		}
		return normBig(new(big.Int).Exp(bx, by, nil))
	}
	return nil
}

// ---------------------------------------------------------------- Chỉ số và thuộc tính
func (it *Interp) toIndex(idx Value, line int) int {
	switch x := idx.(type) {
	case int64:
		if x > math.MaxInt32*1000 {
			return math.MaxInt32 * 1000
		}
		if x < -math.MaxInt32*1000 {
			return -math.MaxInt32 * 1000
		}
		return int(x)
	case float64:
		if x != math.Trunc(x) {
			it.fail(line, "Chỉ số phải là số nguyên")
		}
		if x > 1e12 {
			return 1e12
		}
		if x < -1e12 {
			return -1e12
		}
		return int(x)
	case *big.Int:
		if x.Sign() < 0 {
			return -math.MaxInt32 * 1000
		}
		return math.MaxInt32 * 1000
	}
	it.fail(line, "Chỉ số phải là số, nhưng gặp %s", loai(idx))
	return 0
}

func (it *Interp) getIndex(obj, idx Value, line int) Value {
	switch o := obj.(type) {
	case *List:
		i := it.toIndex(idx, line)
		n := o.dai()
		if i < 0 {
			i += n
		}
		if i < 0 || i >= n {
			it.fail(line, "Chỉ số %s nằm ngoài phạm vi (độ dài là %d, chỉ số từ 0 đến %d)", it.toStr(idx), n, n-1)
		}
		return o.lay(i, &it.hopSo)
	case string:
		i := it.toIndex(idx, line)
		c := it.chiMuc(o)
		n := c.dem
		if i < 0 {
			i += n
		}
		if i < 0 || i >= n {
			it.fail(line, "Chỉ số %s nằm ngoài phạm vi (độ dài là %d, chỉ số từ 0 đến %d)", it.toStr(idx), n, n-1)
		}
		if c.dung {
			return it.boxStr(c.kyTu(o, i))
		}
		return runeAt(o, i)
	case *Dict:
		v, found, ok := o.get(idx)
		if !ok {
			it.fail(line, "Khóa của từ điển phải là số, chuỗi hoặc logic")
		}
		if !found {
			it.fail(line, "Không có khóa %s trong từ điển", it.toRepr(idx))
		}
		return v
	}
	if ev, ok := obj.(extIndexable); ok {
		return ev.extGet(it, it.extIndex(idx, ev.extLen(), line), line)
	}
	it.fail(line, "Không thể dùng [] với giá trị loại %s", loai(obj))
	return nil
}

func (it *Interp) setIndex(obj, idx, val Value, line int) {
	switch o := obj.(type) {
	case *List:
		i := it.toIndex(idx, line)
		n := o.dai()
		if i < 0 {
			i += n
		}
		if i < 0 || i >= n {
			it.fail(line, "Chỉ số %s nằm ngoài phạm vi (độ dài là %d)", it.toStr(idx), n)
		}
		if k := o.kieuPT(); k != nil && !khop(val, k) {
			it.fail(line, "Danh sách này chỉ chứa phần tử kiểu %s, không gán được %s", k, it.moTa(val))
		}
		o.dat(i, val)
	case *Dict:
		if !o.set(idx, val) {
			it.fail(line, "Khóa của từ điển phải là số, chuỗi hoặc logic")
		}
	case string:
		it.fail(line, "Chuỗi không thể sửa từng ký tự")
	default:
		if ev, ok := obj.(extIndexable); ok {
			ev.extSet(it, it.extIndex(idx, ev.extLen(), line), val, line)
			return
		}
		it.fail(line, "Không thể gán qua [] cho giá trị loại %s", loai(obj))
	}
}

func (it *Interp) getAttr(obj Value, name string, line int) Value {
	switch o := obj.(type) {
	case *Object:
		if v, ok := o.layThuocTinh(symOf(name)); ok {
			return v
		}
		if m, owner := o.cls.find(name); m != nil {
			return &Bound{m, o, owner}
		}
		it.fail(line, "Đối tượng của lớp '%s' không có thuộc tính hay phương thức '%s'", o.cls.name, name)
	case *Module:
		if v, ok := o.env.getLocalName(name); ok {
			return v
		}
		it.fail(line, "Mô đun '%s' không có '%s'", o.name, name)
	case *Super:
		if m, owner := o.cls.find(name); m != nil {
			return &Bound{m, o.obj, owner}
		}
		it.fail(line, "Lớp cha '%s' không có phương thức '%s'", o.cls.name, name)
	case *Dict:
		if m := it.builtinMethod(obj, name); m != nil {
			return m
		}
		it.fail(line, "Từ điển dùng [\"%s\"] chứ không dùng dấu chấm", name)
	}
	if ea, ok := obj.(extAttr); ok {
		if v, ok := ea.extGetAttr(it, name, line); ok {
			return v
		}
	}
	if m := it.builtinMethod(obj, name); m != nil {
		return m
	}
	it.fail(line, "Giá trị loại %s không có thuộc tính '%s'", loai(obj), name)
	return nil
}

func (it *Interp) setAttr(obj Value, name string, val Value, line int) {
	switch o := obj.(type) {
	case *Object:
		if o.cls.ftypes != nil {
			it.kiemThuocTinh(o, name, val, line)
		}
		o.setAttr(name, val)
	case *Module:
		if o.env.consts != nil && o.env.consts[symOf(name)] != nil {
			it.fail(line, "'%s' là hằng của mô đun '%s', không gán lại được", name, o.name)
		}
		o.env.setLocalName(name, val)
	default:
		it.callLine = line
		if es, ok := obj.(extSetAttr); ok && es.extSetAttr(it, name, val, line) {
			return
		}
		it.fail(line, "Không thể gán thuộc tính '%s' cho giá trị loại %s", name, loai(obj))
	}
}

// ---------------------------------------------------------------- Gọi hàm
func (it *Interp) acquireEnv(parent *Env, capHint int) *Env {
	if n := len(it.envPool); n > 0 {
		e := it.envPool[n-1]
		it.envPool = it.envPool[:n-1]
		e.parent = parent
		return e
	}
	return newEnv(parent, capHint)
}

func (it *Interp) releaseEnv(e *Env) {
	if e.ext != nil || len(it.envPool) >= 1024 {
		return
	}
	for i := range e.vals {
		e.vals[i] = nil
	}
	e.parent = nil
	e.consts = nil
	e.tv = nil
	e.syms = e.syms[:0]
	e.vals = e.vals[:0]
	it.envPool = append(it.envPool, e)
}

func (it *Interp) callFunc(f *Func, args []Value, line int, bm *Bound) Value {
	if len(args) != len(f.params) {
		kind := "Hàm"
		if bm != nil {
			kind = "Phương thức"
		}
		it.fail(line, "%s '%s' cần %d tham số nhưng được truyền %d", kind, f.name, len(f.params), len(args))
	}
	env := it.acquireEnv(it.envHam(f), len(f.params)+3)
	if bm != nil {
		env.setLocal(symThis, bm.obj)
		env.setLocal(symThis2, bm.obj)
		if f.info.dungCha {
			if sup := bm.owner.parent; sup != nil {
				env.setLocal(symSuper, &Super{bm.obj, sup})
			} else {
				env.setLocal(symSuper, nil)
			}
		}
	}
	if f.info.typed {
		if f.info.tparams != nil {
			it.kiemThamSoTQ(f, args, line, env)
		} else {
			it.kiemThamSo(f, args, line)
		}
	}
	for i, p := range f.info.psyms {
		env.setLocal(p, args[i])
	}
	return it.runFunc(f, env, line)
}

// callBuiltin: gọi hàm có sẵn, đối số đặt trên ngăn xếp dùng chung thay vì cấp phát mảng mới.
// (Các hàm có sẵn không giữ lại mảng đối số sau khi trả về.)
func (it *Interp) callBuiltin(fn *Builtin, n *Call, env *Env) Value {
	k := len(n.args)
	base := it.asp
	if base+k > len(it.astack) {
		args := make([]Value, k)
		for i, a := range n.args {
			args[i] = it.eval(a, env)
		}
		return it.call(fn, args, n.line)
	}
	args := it.astack[base : base+k : base+k]
	it.asp = base + k
	for i, a := range n.args {
		args[i] = it.eval(a, env)
	}
	r := it.call(fn, args, n.line)
	it.asp = base
	clear(args)
	return r
}

// callDirect: gọi hàm thường, tính đối số thẳng vào Env mới (không tạo mảng trung gian).
// Số đối số đã được kiểm tra khớp số tham số.
func (it *Interp) callDirect(f *Func, n *Call, caller *Env) Value {
	env := it.acquireEnv(it.envHam(f), len(n.args))
	for _, a := range n.args {
		env.vals = append(env.vals, it.eval(a, caller))
	}
	env.syms = append(env.syms[:0], f.info.psyms...)
	if f.info.typed {
		if f.info.tparams != nil {
			it.kiemThamSoTQ(f, env.vals, n.line, env)
		} else {
			it.kiemThamSo(f, env.vals, n.line)
		}
	}
	return it.runFunc(f, env, n.line)
}

func (it *Interp) runFunc(f *Func, env *Env, line int) Value {
	if f.info.hasProp {
		return it.runFuncProp(f, env, line)
	}
	if jitBat {
		if v, ok := it.thuJit(f, env); ok {
			if f.info.recycle {
				it.releaseEnv(env)
			}
			return v
		}
	}
	return it.runFuncBody(f, env, line)
}

func (it *Interp) runFuncBody(f *Func, env *Env, line int) Value {
	if it.nhieuLuong() {
		it.tick()
	}
	if atomic.LoadInt32(&it.stop) != 0 {
		it.fail(line, "Chương trình bị dừng bởi người dùng")
	}
	it.depth++
	if it.depth > maxCallDepth {
		it.depth--
		it.fail(line, "Đệ quy quá sâu (hơn %d lần gọi hàm lồng nhau)", maxCallDepth)
	}
	saved := it.curMod
	it.curMod = f.mod
	ctl := it.execBlock(f.body, env)
	if f.info.ret != nil {
		it.kiemTraVe(f, ctl, line, env.tv)
	}
	it.curMod = saved
	it.depth--
	if f.info.recycle {
		it.releaseEnv(env)
	}
	switch ctl {
	case ctlReturn:
		v := it.retVal
		it.retVal = nil
		return v
	case ctlBreak, ctlContinue:
		it.fail(line, "'thoát' và 'tiếp' chỉ dùng được bên trong vòng lặp")
	}
	return nil
}

// kiemTraVe: hàm có khai báo kiểu trả về. Lỗi báo ở dòng 'trả về' (hoặc dòng gọi hàm
// nếu hàm chạy hết mà không trả về gì).
func (it *Interp) kiemTraVe(f *Func, ctl int, line int, b *tvBind) {
	var v Value
	if ctl == ctlReturn {
		v = it.retVal
	} else if ctl != ctlNone {
		return
	}
	if khopB(v, f.info.ret, b) {
		return
	}
	if ctl == ctlReturn {
		it.retVal = nil
		it.fail(it.flowLine, "Hàm '%s' phải trả về kiểu %s nhưng trả về %s", f.name, moTaKieuB(f.info.ret, b), it.moTa(v))
	}
	it.fail(line, "Hàm '%s' phải trả về kiểu %s nhưng chạy hết mà không 'trả về' giá trị nào", f.name, f.info.ret)
}

func (it *Interp) call(f Value, args []Value, line int) Value {
	switch fn := f.(type) {
	case *Func:
		return it.callFunc(fn, args, line, nil)
	case *Bound:
		return it.callFunc(fn.fn, args, line, fn)
	case *Class:
		return it.instantiate(fn, args, line)
	case *Builtin:
		n := len(args)
		if n < fn.lo || (fn.hi >= 0 && n > fn.hi) {
			var need string
			switch {
			case fn.hi < 0:
				need = fmt.Sprintf("ít nhất %d", fn.lo)
			case fn.lo == fn.hi:
				need = fmt.Sprintf("%d", fn.lo)
			default:
				need = fmt.Sprintf("từ %d đến %d", fn.lo, fn.hi)
			}
			it.fail(line, "Hàm '%s' cần %s tham số nhưng được truyền %d", fn.name, need, n)
		}
		it.callLine = line
		return fn.fn(it, args)
	case extCallable:
		it.callLine = line
		return fn.extCall(it, args, line)
	}
	it.fail(line, "Giá trị loại %s không phải là hàm nên không thể gọi", loai(f))
	return nil
}

// initFields gán giá trị ban đầu cho thuộc tính khai báo trong thân lớp (lớp cha trước).
func (it *Interp) initFields(cls *Class, obj *Object) {
	if cls == nil {
		return
	}
	it.initFields(cls.parent, obj)
	for _, f := range cls.fields {
		var v Value
		if f.def.val != nil {
			saved := it.curMod
			it.curMod = f.mod
			fenv := f.env
			if cls.tg != it.tg {
				fenv = it.dichEnv(fenv, cls.name)
			}
			v = it.eval(f.def.val, fenv)
			if f.def.kieu != nil && !khop(v, f.def.kieu) {
				it.fail(f.def.line, "Thuộc tính '%s' của lớp '%s' khai báo kiểu %s nhưng nhận %s", f.def.name, cls.name, f.def.kieu, it.moTa(v))
			}
			it.curMod = saved
		}
		obj.setAttr(f.def.name, v)
	}
}

func (it *Interp) instantiate(cls *Class, args []Value, line int) Value {
	obj := newObject(cls)
	it.initFields(cls, obj)
	if m := cls.ktFn; m != nil {
		it.callFunc(m, args, line, &Bound{m, obj, cls.ktOwner})
	} else if len(args) > 0 {
		it.fail(line, "Lớp '%s' không có 'khởi_tạo' nên không nhận tham số", cls.name)
	}
	return obj
}
