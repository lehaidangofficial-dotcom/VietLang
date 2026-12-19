package main

// Giai đoạn 3 của lộ trình Rust: giao diện (như trait) và hàm tổng quát (như generic).
//
//	giao_diện Hình_học
//	    hàm diện_tích(): số                       (chỉ có dòng khai báo: lớp phải tự viết)
//	    hàm mô_tả(): chuỗi                        (có thân: cách làm mặc định, lớp dùng lại được)
//	        trả về "diện tích " + chuỗi(này.diện_tích())
//	    hết
//	hết
//	lớp Tròn thực_hiện Hình_học ... hết
//	hàm lớn_nhất[T](ds: danh_sách[T]): T ... hết
//	hàm in_hết[T: Hình_học](ds: danh_sách[T]) ... hết
//
// 'giao_diện' và 'thực_hiện' chỉ là từ khóa đúng ở các chỗ trên, nên mã cũ dùng chúng làm
// tên biến vẫn chạy.

import (
	"fmt"
	"math/big"
	"strings"
)

// ---------------------------------------------------------------- AST
type IfaceDef struct {
	line     int
	name     string
	parents  []Expr
	sigs     []IfaceSig
	defaults []MethodDef
	sym      Sym
}

type IfaceSig struct {
	line   int
	name   string
	params []string
	ptypes []*Kieu
	ret    *Kieu
}

// ---------------------------------------------------------------- Phân tích cú pháp
// timTV: tên 'name' là biến kiểu của hàm tổng quát trong cùng (trả về số thứ tự từ 1), hoặc của
// một hàm bao ngoài (ngoai = true).
func (ps *Parser) timTV(name string) (int, bool) {
	n := len(ps.tvars)
	if n == 0 {
		return 0, false
	}
	for i, t := range ps.tvars[n-1] {
		if t == name {
			return i + 1, false
		}
	}
	for j := n - 2; j >= 0; j-- {
		for _, t := range ps.tvars[j] {
			if t == name {
				return 0, true
			}
		}
	}
	return 0, false
}

// thamSoKieu: phần [T, U: Giao_diện] sau tên hàm (không có thì rỗng).
func (ps *Parser) thamSoKieu() ([]string, []*Kieu) {
	if !ps.isOp("[") {
		return nil, nil
	}
	ps.next()
	ps.depth++
	var names []string
	var bounds []*Kieu
	for {
		t := ps.peek()
		name := ps.expectId("cho biến kiểu (ví dụ: hàm f[T](x: T))")
		for _, o := range names {
			if o == name {
				ps.fail(fmt.Sprintf("Biến kiểu '%s' bị trùng", name), t)
			}
		}
		if laTenCoSan(chuanTenKieu(name)) {
			ps.fail(fmt.Sprintf("'%s' là tên kiểu có sẵn, không dùng làm biến kiểu được", name), t)
		}
		names = append(names, name)
		var b *Kieu
		if ps.isOp(":") {
			ps.next()
			b = ps.kieu("ràng buộc cho biến kiểu '" + name + "'")
		}
		bounds = append(bounds, b)
		if ps.isOp(",") {
			ps.next()
			continue
		}
		break
	}
	ps.expectOp("]", " để đóng danh sách biến kiểu")
	ps.depth--
	return names, bounds
}

type hamDoc struct {
	line   int
	name   string
	params []string
	ptypes []*Kieu
	ret    *Kieu
	body   []Stmt
	info   *FnInfo
	coThan bool
}

// docHam: đọc 'hàm tên[T](tham số): kiểu ... hết' (từ 'hàm' đã được đọc). Nếu choPhepKhongThan
// thì dòng khai báo đứng riêng (dòng sau là 'hàm' khác hoặc 'hết') được hiểu là không có thân.
func (ps *Parser) docHam(line int, choPhepKhongThan bool) hamDoc {
	h := hamDoc{line: line, name: ps.next().s}
	tps, tbs := ps.thamSoKieu()
	ps.tvars = append(ps.tvars, tps)
	defer func() { ps.tvars = ps.tvars[:len(ps.tvars)-1] }()
	h.params, h.ptypes = ps.params()
	h.ret = ps.kieuTraVe()
	if choPhepKhongThan && ps.chiKhaiBao() {
		return h
	}
	h.coThan = true
	h.body = ps.funcBody()
	h.info = ps.fnInfo(h.params, h.body, h.ptypes, h.ret)
	if len(tps) > 0 {
		h.info.tparams, h.info.tbounds = tps, tbs
	}
	return h
}

// chiKhaiBao: sau dòng khai báo hàm là xuống dòng, rồi 'hàm' hoặc 'hết' (không có thân).
func (ps *Parser) chiKhaiBao() bool {
	i := ps.idx(0)
	if i >= len(ps.t) || ps.t[i].kind != tNl {
		return false
	}
	for ; i < len(ps.t); i++ {
		t := &ps.t[i]
		if t.kind == tNl || (t.kind == tOp && t.s == ";") {
			continue
		}
		return t.kind == tKw && (t.s == "hàm" || t.s == "hết")
	}
	return false
}

func (ps *Parser) giaoDienDef(line int) Stmt {
	name := ps.next().s
	g := &IfaceDef{line: line, name: name, sym: symOf(name)}
	if ps.isKw("kế_thừa") {
		ps.next()
		for {
			g.parents = append(g.parents, ps.or())
			if !ps.isOp(",") {
				break
			}
			ps.next()
		}
	}
	seen := map[string]bool{}
	for {
		ps.skipSep()
		if ps.isKw("hết") {
			ps.next()
			break
		}
		if !(ps.isKw("hàm") && ps.peekN(1).kind == tId) {
			ps.fail(fmt.Sprintf("Trong 'giao_diện %s' chỉ được khai báo hàm (hàm tên(...) hoặc hàm tên(...) ... hết), nhưng gặp %s",
				name, ps.desc(ps.peek())), nil)
		}
		mline := ps.next().line
		h := ps.docHam(mline, true)
		key := stripDiacritics(canon(h.name))
		if seen[key] {
			ps.fail(fmt.Sprintf("Hàm '%s' bị khai báo hai lần trong 'giao_diện %s'", h.name, name), nil)
		}
		seen[key] = true
		if h.coThan {
			g.defaults = append(g.defaults, MethodDef{h.name, h.params, h.body, h.info})
		}
		g.sigs = append(g.sigs, IfaceSig{mline, h.name, h.params, h.ptypes, h.ret})
	}
	return g
}

// thucHien: phần 'thực_hiện A, B' sau tên lớp / kiểu liệt kê (không có thì rỗng).
func (ps *Parser) thucHien() []Expr {
	if !laTu(ps.peek(), "thực_hiện") {
		return nil
	}
	ps.next()
	var out []Expr
	for {
		out = append(out, ps.or())
		if !ps.isOp(",") {
			break
		}
		ps.next()
	}
	return out
}

// ---------------------------------------------------------------- Lúc chạy: giao diện
type Iface struct {
	name     string
	parents  []*Iface
	sigs     []IfaceSig
	defaults map[string]*Func
	tg       *theGioi // thế giới tạo ra giao diện; nil = chương trình chính
}

func (g *Iface) extType() string          { return "giao_diện" }
func (g *Iface) extStr(it *Interp) string { return "<giao_diện " + g.name + ">" }

// tatCa: giao diện này và mọi giao diện cha (không trùng).
func (g *Iface) tatCa(out []*Iface) []*Iface {
	for _, x := range out {
		if x == g {
			return out
		}
	}
	out = append(out, g)
	for _, p := range g.parents {
		out = p.tatCa(out)
	}
	return out
}

func coGiaoDien(ds []*Iface, ten string) bool {
	for _, g := range ds {
		if g.name == ten {
			return true
		}
	}
	return false
}

// thuocGiaoDien: giá trị có thực hiện giao diện g không (kể cả qua lớp cha).
func thuocGiaoDien(v Value, g *Iface) bool {
	co := func(ds []*Iface) bool {
		for _, x := range ds {
			if x == g {
				return true
			}
		}
		return false
	}
	switch o := v.(type) {
	case *Object:
		for c := o.cls; c != nil; c = c.parent {
			if co(c.ifaces) {
				return true
			}
		}
	case *EnumVal:
		return co(o.v.typ.ifaces)
	}
	return false
}

func (it *Interp) execIface(s *IfaceDef, env *Env) {
	g := &Iface{name: s.name, sigs: s.sigs, defaults: map[string]*Func{}, tg: it.tg}
	for _, pe := range s.parents {
		pv := it.eval(pe, env)
		p, ok := pv.(*Iface)
		if !ok {
			it.fail(s.line, "Sau 'kế_thừa' của giao_diện phải là một giao_diện, nhưng gặp %s", loai(pv))
		}
		g.parents = append(g.parents, p)
	}
	for _, m := range s.defaults {
		g.defaults[canon(m.name)] = &Func{name: m.name, params: m.params, body: m.body, env: env, mod: it.curMod, info: m.info, tg: it.tg}
	}
	env.setLocal(s.sym, g)
}

// thucHienGiaoDien: gắn các giao diện vào lớp / kiểu liệt kê: chép cách làm mặc định còn thiếu,
// rồi kiểm tra đủ mọi hàm bắt buộc với đúng số tham số.
func (it *Interp) thucHienGiaoDien(loai_, ten string, exprs []Expr, env *Env, line int,
	tim func(string) *Func, them func(string, *Func)) []*Iface {
	var all []*Iface
	for _, e := range exprs {
		v := it.eval(e, env)
		g, ok := v.(*Iface)
		if !ok {
			it.fail(line, "Sau 'thực_hiện' phải là một giao_diện, nhưng gặp %s", loai(v))
		}
		all = g.tatCa(all)
	}
	for _, g := range all {
		for name, f := range g.defaults {
			if tim(name) == nil {
				them(name, f)
			}
		}
	}
	for _, g := range all {
		for _, sig := range g.sigs {
			f := tim(canon(sig.name))
			if f == nil {
				it.fail(line, "%s '%s' thực hiện giao diện '%s' nhưng thiếu hàm '%s'", loai_, ten, g.name, sig.name)
			}
			if len(f.params) != len(sig.params) {
				it.fail(line, "Hàm '%s' của %s '%s' cần %d tham số như giao diện '%s', nhưng có %d",
					sig.name, strings.ToLower(loai_), ten, len(sig.params), g.name, len(f.params))
			}
		}
	}
	return all
}

// ---------------------------------------------------------------- Lúc chạy: biến kiểu
// tvBind: kiểu của từng biến kiểu trong một lần gọi hàm tổng quát. Biến kiểu nhận kiểu của giá
// trị đầu tiên gặp, các chỗ sau phải cùng kiểu đó (giống Rust).
type tvBind struct {
	names  []string
	vals   []*Kieu
	bounds []*Kieu
}

func (b *tvBind) khopTV(v Value, i int) bool {
	if b == nil || i >= len(b.vals) {
		return true
	}
	if bd := b.bounds[i]; bd != nil && !khop(v, bd) {
		return false
	}
	if b.vals[i] == nil {
		switch v.(type) {
		case *Object, *EnumVal:
			// đối tượng: T là ràng buộc (mọi lớp thực hiện ràng buộc đều được), hoặc 'đối_tượng'
			// khi không có ràng buộc, để danh sách lẫn lớp con / lớp cha vẫn dùng được.
			if bd := b.bounds[i]; bd != nil {
				b.vals[i] = bd
				return true
			}
			if _, ok := v.(*Object); ok {
				b.vals[i] = &Kieu{alts: []kieuDon{{ten: "đối_tượng"}}}
				return true
			}
		}
		b.vals[i] = kieuCuaGiaTri(v)
		return true
	}
	return khop(v, b.vals[i])
}

// kieuCuaGiaTri: kiểu đặt cho biến kiểu khi gặp giá trị v. Số nguyên và số thực cùng là 'số'.
func kieuCuaGiaTri(v Value) *Kieu {
	ten := "bất_kỳ"
	switch x := v.(type) {
	case nil:
		ten = "rỗng"
	case int64, float64, *big.Int:
		ten = "số"
	case string:
		ten = "chuỗi"
	case bool:
		ten = "logic"
	case *List:
		ten = "danh_sách"
	case *Dict:
		ten = "từ_điển"
	case *Func, *Bound, *Builtin:
		ten = "hàm"
	case *Object:
		ten = x.cls.name
	case *Class:
		ten = "lớp"
	case *Module:
		ten = "mô_đun"
	case *EnumVal:
		if x.v.typ == ketQua {
			ten = "Kết_quả"
		} else {
			ten = x.v.typ.name
		}
	case extValue:
		ten = loai(v)
	}
	return &Kieu{alts: []kieuDon{{ten: ten}}}
}

// moTaKieuB: kiểu khai báo, kèm kiểu mà các biến kiểu đang mang trong lần gọi này.
func moTaKieuB(k *Kieu, b *tvBind) string {
	s := k.String()
	if b == nil || !k.coTV {
		return s
	}
	var them []string
	for i, n := range b.names {
		if !strings.Contains(s, n) {
			continue
		}
		if b.vals[i] != nil {
			them = append(them, n+" là "+b.vals[i].String())
		} else if b.bounds[i] != nil {
			them = append(them, n+" phải là "+b.bounds[i].String())
		}
	}
	if len(them) > 0 {
		s += " (ở lần gọi này " + strings.Join(them, ", ") + ")"
	}
	return s
}

func timTV(env *Env) *tvBind {
	for e := env; e != nil; e = e.parent {
		if e.tv != nil {
			return e.tv
		}
	}
	return nil
}

// khopE: kiểm tra giá trị với kiểu khai báo trong thân hàm (đặt x: T = ...).
func khopE(v Value, k *Kieu, env *Env) bool {
	if !k.coTV {
		return khop(v, k)
	}
	return khopB(v, k, timTV(env))
}

// kiemThamSoTQ: kiểm tra tham số của hàm tổng quát và ghi kiểu các biến kiểu vào Env của lần gọi.
func (it *Interp) kiemThamSoTQ(f *Func, args []Value, line int, env *Env) {
	n := len(f.info.tparams)
	b := &tvBind{names: f.info.tparams, vals: make([]*Kieu, n), bounds: f.info.tbounds}
	env.tv = b
	for i, t := range f.info.ptypes {
		if t != nil && i < len(args) && !khopB(args[i], t, b) {
			it.fail(line, "Tham số '%s' của hàm '%s' cần kiểu %s nhưng nhận %s", f.params[i], f.name, moTaKieuB(t, b), it.moTa(args[i]))
		}
	}
}

// ---------------------------------------------------------------- Danh sách có kiểu phần tử
// ganKieuPhanTu: biến khai báo 'danh_sách[T]' -> danh sách nhớ T để thêm(), chèn(), ds[i] = ...
// cũng được kiểm tra.
func ganKieuPhanTu(v Value, k *Kieu) {
	if k == nil || len(k.alts) != 1 || k.coTV {
		return
	}
	d := k.alts[0]
	if d.ten != "danh_sách" || len(d.con) != 1 {
		return
	}
	if l, ok := v.(*List); ok {
		if len(d.con[0].alts) == 1 && d.con[0].alts[0].ten == "bất_kỳ" {
			l.datKieu(nil)
			return
		}
		l.datKieu(d.con[0])
	}
}

func (it *Interp) kiemPhanTu(l *List, x Value) {
	if k := l.kieuPT(); k != nil && !khop(x, k) {
		it.bfail("Danh sách này chỉ chứa phần tử kiểu %s (khai báo danh_sách[%s]), không thêm được %s", k, k, it.moTa(x))
	}
}

// ---------------------------------------------------------------- Móc vào bộ thông dịch
func init() {
	extStmtHooks = append(extStmtHooks, execGiaiDoan3)
}

func execGiaiDoan3(it *Interp, st Stmt, env *Env) (int, bool) {
	if s, ok := st.(*IfaceDef); ok {
		it.execIface(s, env)
		return ctlNone, true
	}
	return ctlNone, false
}
