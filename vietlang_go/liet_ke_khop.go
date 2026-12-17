package main

// Giai đoạn 2 của lộ trình Rust (VietLang 1.5): xử lý lỗi và rẽ nhánh kiểu Rust.
//
//	hằng PI = 3.14159                  (không gán lại được, giống 'let' của Rust)
//
//	kiểu_liệt_kê Hình                  (giống 'enum' của Rust: mỗi trường hợp có thể mang dữ liệu)
//	    Tròn(bán_kính: số)
//	    Vuông(cạnh: số)
//	    Trống
//	hết
//
//	khớp h                             (giống 'match': tách dữ liệu ra, phải xét đủ mọi trường hợp)
//	    trường_hợp Tròn(r) thì in(3.14 * r * r)
//	    trường_hợp Vuông(c) nếu c > 0 thì in(c * c)
//	    trường_hợp _ thì in(0)
//	hết
//
//	Kết_quả: thành_công(giá_trị) / thất_bại(lý_do)   (giống Result<T, E>: Ok / Err)
//	x = đọc_số(s)?                     (dấu ?: gặp thất_bại thì trả nó về hàm gọi ngay)
//	tên = tìm_tên(id) ?? "khách"       (dấu ??: rỗng hoặc thất_bại thì dùng giá trị thay thế)
//
// Các từ mới (hằng, kiểu_liệt_kê, khớp) chỉ được hiểu là từ khóa ở đầu câu lệnh và đúng
// dạng câu ở trên, nên mã cũ dùng chúng làm tên biến / tên hàm vẫn chạy như trước.

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------- AST
type Coalesce struct {
	line int
	l, r Expr
}

type Propagate struct {
	line int
	e    Expr
}

type EnumDef struct {
	line     int
	name     string
	variants []EnumVariantDef
	methods  []MethodDef
	sym      Sym
	ifaces   []Expr // thực_hiện ...
}

type EnumVariantDef struct {
	line   int
	name   string
	fields []string
	ftypes []*Kieu
}

type Match struct {
	line  int
	subj  Expr
	arms  []MatchArm
	els   []Stmt
	hasEl bool
}

type MatchArm struct {
	line  int
	pats  []Pat
	guard Expr
	body  []Stmt
}

type Pat interface{}

type PatWild struct{ line int }
type PatLit struct {
	line int
	val  Value
}
type PatRange struct {
	line   int
	lo, hi Value
}

// PatName: một tên đứng riêng. Nếu giá trị đang xét là kiểu liệt kê có trường hợp trùng tên
// thì so trường hợp; nếu không, tên đó nhận giá trị (giống 'x' trong match của Rust).
type PatName struct {
	line int
	name string
	sym  Sym
}

// PatVariant: Tròn(r), Hình.Tròn(r), thành_công(x)
type PatVariant struct {
	line     int
	enumExpr Expr // Hình trong Hình.Tròn(...); nil nếu viết trống
	name     string
	args     []Pat
	hasArgs  bool
}

// ---------------------------------------------------------------- Từ khóa theo ngữ cảnh
// laTu: token là tên 'w' (có dấu, hoặc viết không dấu).
func laTu(t *Token, w string) bool {
	if t.kind != tId {
		return false
	}
	s := strings.ToLower(t.s)
	return s == w || s == stripDiacritics(w)
}

func (ps *Parser) cauLenhMoi() Stmt {
	tok := ps.peek()
	if tok.kind != tId {
		return nil
	}
	line := tok.line
	switch {
	case laTu(tok, "hằng"):
		t1, t2 := ps.peekN(1), ps.peekN(2)
		if t1.kind == tId && t2.kind == tOp && (t2.s == "=" || t2.s == ":") {
			ps.next()
			name := ps.next().s
			var k *Kieu
			if ps.isOp(":") {
				ps.next()
				k = ps.kieu("cho hằng '" + name + "'")
			}
			ps.expectOp("=", " sau tên hằng (hằng phải có giá trị: hằng "+name+" = ...)")
			ps.skipNl()
			val := ps.expr()
			return &Let{line, name, val, symOf(name), k, true}
		}
	case laTu(tok, "kiểu_liệt_kê"):
		t1, t2 := ps.peekN(1), ps.peekN(2)
		if t1.kind == tId && (t2.kind == tNl || t2.kind == tEOF || laTu(t2, "thực_hiện")) {
			ps.next()
			return ps.enumDef(line)
		}
	case laTu(tok, "giao_diện"):
		t1, t2 := ps.peekN(1), ps.peekN(2)
		if t1.kind == tId && (t2.kind == tNl || t2.kind == tEOF || (t2.kind == tKw && t2.s == "kế_thừa")) {
			ps.next()
			return ps.giaoDienDef(line)
		}
	case laTu(tok, "kiểm_thử"):
		if st := ps.kiemThuDef(); st != nil {
			return st
		}
	case laTu(tok, "khớp"):
		if ps.laKhop() {
			ps.next()
			return ps.matchStmt(line)
		}
	}
	return nil
}

// laKhop: 'khớp <biểu thức>' và dòng sau bắt đầu bằng 'trường_hợp'.
func (ps *Parser) laKhop() bool {
	i := ps.idx(0) + 1
	if i >= len(ps.t) || ps.t[i].kind == tNl || ps.t[i].kind == tEOF {
		return false
	}
	depth := 0
	for ; i < len(ps.t); i++ {
		t := &ps.t[i]
		if t.kind == tEOF {
			return false
		}
		if t.kind == tOp {
			switch t.s {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				depth--
			}
		}
		if t.kind == tNl && depth <= 0 {
			break
		}
	}
	for ; i < len(ps.t); i++ {
		t := &ps.t[i]
		if t.kind == tNl || (t.kind == tOp && t.s == ";") {
			continue
		}
		return t.kind == tKw && t.s == "trường_hợp"
	}
	return false
}

// ---------------------------------------------------------------- kiểu_liệt_kê
func (ps *Parser) enumDef(line int) Stmt {
	name := ps.next().s
	ed := &EnumDef{line: line, name: name, sym: symOf(name)}
	ed.ifaces = ps.thucHien()
	seen := map[string]bool{}
	for {
		ps.skipSep()
		if ps.isKw("hết") {
			ps.next()
			break
		}
		if ps.isOp(",") {
			ps.next()
			continue
		}
		if ps.isKw("hàm") && ps.peekN(1).kind == tId {
			h := ps.docHam(ps.next().line, false)
			ed.methods = append(ed.methods, MethodDef{h.name, h.params, h.body, h.info})
			continue
		}
		t := ps.peek()
		if t.kind != tId {
			ps.fail(fmt.Sprintf("Trong 'kiểu_liệt_kê %s' cần tên các trường hợp (ví dụ: Tròn(bán_kính) hoặc Trống), nhưng gặp %s", name, ps.desc(t)), t)
		}
		ps.next()
		key := stripDiacritics(t.s)
		if seen[key] {
			ps.fail(fmt.Sprintf("Trường hợp '%s' bị trùng trong 'kiểu_liệt_kê %s'", t.s, name), t)
		}
		seen[key] = true
		v := EnumVariantDef{line: t.line, name: t.s}
		if ps.isOp("(") {
			v.fields, v.ftypes = ps.params()
		}
		ed.variants = append(ed.variants, v)
	}
	if len(ed.variants) == 0 {
		ps.fail(fmt.Sprintf("'kiểu_liệt_kê %s' cần ít nhất một trường hợp", name), nil)
	}
	return ed
}

// ---------------------------------------------------------------- khớp
func (ps *Parser) matchStmt(line int) Stmt {
	subj := ps.expr()
	m := &Match{line: line, subj: subj}
	ps.skipSep()
	for ps.isKw("trường_hợp") {
		al := ps.next().line
		arm := MatchArm{line: al}
		for {
			arm.pats = append(arm.pats, ps.pattern())
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
		if ps.isKw("nếu") {
			ps.next()
			arm.guard = ps.or()
		}
		ps.expectKw("thì", " sau mẫu của 'trường_hợp' (ví dụ: trường_hợp Tròn(r) thì ...)")
		arm.body = ps.block(false)
		m.arms = append(m.arms, arm)
	}
	if ps.isKw("khác") {
		ps.next()
		m.els = ps.block(false)
		m.hasEl = true
	}
	ps.expectKw("hết", " để đóng 'khớp'")
	return m
}

func (ps *Parser) litPattern() (Value, bool) {
	tok := ps.peek()
	switch tok.kind {
	case tNum:
		ps.next()
		return tok.num, true
	case tStr:
		ps.next()
		return tok.s, true
	case tKw:
		switch tok.s {
		case "đúng":
			ps.next()
			return true, true
		case "sai":
			ps.next()
			return false, true
		case "rỗng":
			ps.next()
			return nil, true
		}
	case tOp:
		if tok.s == "-" && ps.peekN(1).kind == tNum {
			ps.next()
			n := ps.next()
			it := &Interp{}
			return it.eval(&Neg{n.line, &Lit{n.line, n.num}}, nil), true
		}
	}
	return nil, false
}

func (ps *Parser) pattern() Pat {
	ps.enter()
	defer ps.leave()
	tok := ps.peek()
	line := tok.line
	if v, ok := ps.litPattern(); ok {
		if isNum(v) && ps.isKw("đến") {
			ps.next()
			hi, ok2 := ps.litPattern()
			if !ok2 || !isNum(hi) {
				ps.fail("Sau 'đến' trong mẫu cần một số (ví dụ: trường_hợp 1 đến 5 thì ...)", nil)
			}
			return &PatRange{line, v, hi}
		}
		return &PatLit{line, v}
	}
	if tok.kind != tId {
		ps.fail(fmt.Sprintf("Cần một mẫu sau 'trường_hợp' (giá trị, tên, _ hoặc Tên_trường_hợp(...)), nhưng gặp %s", ps.desc(tok)), tok)
	}
	ps.next()
	if tok.s == "_" {
		return &PatWild{line}
	}
	var prefix Expr
	name := tok.s
	for ps.isOp(".") && ps.peekN(1).kind == tId {
		ps.next()
		if prefix == nil {
			prefix = &Var{line, name, symOf(name)}
		} else {
			prefix = &Dot{line: line, obj: prefix, name: name, sym: symOf(name)}
		}
		name = ps.next().s
	}
	pv := &PatVariant{line: line, enumExpr: prefix, name: name}
	if ps.isOp("(") {
		ps.next()
		ps.depth++
		pv.hasArgs = true
		for !ps.isOp(")") {
			pv.args = append(pv.args, ps.pattern())
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
		ps.expectOp(")", " để đóng mẫu")
		ps.depth--
	}
	if prefix == nil && !pv.hasArgs {
		return &PatName{line, name, symOf(name)}
	}
	return pv
}

// ---------------------------------------------------------------- Giá trị kiểu liệt kê
type EnumType struct {
	name     string
	variants []*EnumVariant
	byName   map[string]*EnumVariant // tên có dấu và không dấu
	methods  map[string]*Func
	ifaces   []*Iface
	tg       *theGioi // thế giới tạo ra kiểu; nil = chương trình chính
}

type EnumVariant struct {
	typ    *EnumType
	name   string
	fields []string
	ftypes []*Kieu
	unit   *EnumVal // trường hợp không mang dữ liệu: dùng chung một giá trị
	ctor   *Builtin
}

type EnumVal struct {
	v    *EnumVariant
	vals []Value
}

func (t *EnumType) extType() string          { return "kiểu_liệt_kê" }
func (t *EnumType) extStr(it *Interp) string { return "<kiểu_liệt_kê " + t.name + ">" }

func (e *EnumVal) extType() string { return e.v.typ.name }
func (e *EnumVal) extStr(it *Interp) string {
	if len(e.v.fields) == 0 {
		return e.v.name
	}
	var sb strings.Builder
	sb.WriteString(e.v.name)
	sb.WriteByte('(')
	for i, x := range e.vals {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(it.toRepr(x))
	}
	sb.WriteByte(')')
	return sb.String()
}

func (t *EnumType) find(name string) *EnumVariant {
	if v := t.byName[name]; v != nil {
		return v
	}
	return t.byName[stripDiacritics(name)]
}

func newEnumType(name string) *EnumType {
	return &EnumType{name: name, byName: map[string]*EnumVariant{}, methods: map[string]*Func{}}
}

func (t *EnumType) addVariant(it *Interp, name string, fields []string, ftypes []*Kieu) *EnumVariant {
	v := &EnumVariant{typ: t, name: name, fields: fields, ftypes: ftypes}
	t.variants = append(t.variants, v)
	t.byName[name] = v
	t.byName[stripDiacritics(name)] = v
	if len(fields) == 0 {
		v.unit = &EnumVal{v: v}
		return v
	}
	n := len(fields)
	v.ctor = &Builtin{name: name, lo: n, hi: n, fn: func(it *Interp, a []Value) Value {
		for i, k := range v.ftypes {
			if k != nil && !khop(a[i], k) {
				it.bfail("Dữ liệu '%s' của %s.%s cần kiểu %s nhưng nhận %s", v.fields[i], t.name, v.name, k, it.moTa(a[i]))
			}
		}
		return &EnumVal{v: v, vals: append([]Value(nil), a...)}
	}}
	return v
}

// extAttr: giá trị mở rộng có thuộc tính riêng (Hình.Tròn, h.bán_kính, h.diện_tích()).
type extAttr interface {
	extGetAttr(it *Interp, name string, line int) (Value, bool)
}

// extSetAttr: giá trị mở rộng cho phép gán thuộc tính (vd: trường của cấu_trúc_c).
type extSetAttr interface {
	extSetAttr(it *Interp, name string, val Value, line int) bool
}

// extCallable: giá trị mở rộng gọi được như hàm (vd: cấu_trúc_c tạo giá trị mới).
type extCallable interface {
	extCall(it *Interp, args []Value, line int) Value
}

func (t *EnumType) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	if v := t.find(name); v != nil {
		if v.unit != nil {
			return v.unit, true
		}
		return v.ctor, true
	}
	it.fail(line, "Kiểu liệt kê '%s' không có trường hợp '%s' (có: %s)", t.name, name, t.tenCacTruongHop())
	return nil, false
}

func (t *EnumType) tenCacTruongHop() string {
	ns := make([]string, len(t.variants))
	for i, v := range t.variants {
		ns[i] = v.name
	}
	return strings.Join(ns, ", ")
}

func (e *EnumVal) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	for i, f := range e.v.fields {
		if f == name || stripDiacritics(f) == stripDiacritics(name) {
			return e.vals[i], true
		}
	}
	if m, ok := e.v.typ.methods[canon(name)]; ok {
		return it.enumMethod(e, m), true
	}
	return nil, false
}

// enumMethod: phương thức khai báo trong kiểu_liệt_kê, gọi với 'này' là giá trị đang xét.
func (it *Interp) enumMethod(e *EnumVal, m *Func) Value {
	n := len(m.params)
	return &Builtin{name: m.name, lo: n, hi: n, fn: func(it *Interp, a []Value) Value {
		env := it.acquireEnv(it.envHam(m), n+3)
		env.setLocal(symThis, e)
		env.setLocal(symThis2, e)
		env.setLocal(symSuper, nil)
		if m.info.typed {
			it.kiemThamSo(m, a, it.callLine)
		}
		for i, p := range m.info.psyms {
			env.setLocal(p, a[i])
		}
		return it.runFunc(m, env, it.callLine)
	}}
}

func enumEquals(a, b *EnumVal, seen []cmpPair) bool {
	if a.v != b.v {
		return false
	}
	for i := range a.vals {
		if !equalsS(a.vals[i], b.vals[i], seen) {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- Kết_quả
var (
	ketQua                 *EnumType
	kqThanhCong, kqThatBai *EnumVariant
)

func init() {
	ketQua = newEnumType("Kết_quả")
	ketQua.addVariant(nil, "thành_công", []string{"giá_trị"}, []*Kieu{nil})
	ketQua.addVariant(nil, "thất_bại", []string{"lỗi"}, []*Kieu{nil})
	kqThanhCong, kqThatBai = ketQua.variants[0], ketQua.variants[1]
}

func thanhCong(v Value) *EnumVal { return &EnumVal{v: kqThanhCong, vals: []Value{v}} }
func thatBai(v Value) *EnumVal   { return &EnumVal{v: kqThatBai, vals: []Value{v}} }

func laKetQua(v Value) (*EnumVal, bool) {
	e, ok := v.(*EnumVal)
	if ok && e.v.typ == ketQua {
		return e, true
	}
	return nil, false
}

func init() {
	extInstallers = append(extInstallers, installKetQua)
	extStmtHooks = append(extStmtHooks, execGiaiDoan2)
	extExprHooks = append(extExprHooks, evalGiaiDoan2)
}

func installKetQua(it *Interp, reg regFn) {
	it.root.setLocalName("Kết_quả", ketQua)
	it.root.setLocalName("Ket_qua", ketQua)
	reg("thành_công", 0, 1, func(it *Interp, a []Value) Value {
		var v Value
		if len(a) > 0 {
			v = a[0]
		}
		return thanhCong(v)
	})
	reg("thất_bại", 1, 1, func(it *Interp, a []Value) Value { return thatBai(a[0]) })
	reg("là_thành_công", 1, 1, func(it *Interp, a []Value) Value {
		e, ok := laKetQua(a[0])
		return ok && e.v == kqThanhCong
	})
	reg("là_thất_bại", 1, 1, func(it *Interp, a []Value) Value {
		e, ok := laKetQua(a[0])
		return ok && e.v == kqThatBai
	})
	// lấy_giá_trị: giống unwrap() của Rust: thất_bại hoặc rỗng thì báo lỗi.
	reg("lấy_giá_trị", 1, 2, func(it *Interp, a []Value) Value {
		if a[0] == nil {
			if len(a) > 1 {
				it.bfail("%s", it.toStr(a[1]))
			}
			it.bfail("lấy_giá_trị: giá trị đang là rỗng")
		}
		if e, ok := laKetQua(a[0]); ok {
			if e.v == kqThanhCong {
				return e.vals[0]
			}
			if len(a) > 1 {
				it.bfail("%s: %s", it.toStr(a[1]), it.toStr(e.vals[0]))
			}
			it.bfail("lấy_giá_trị gặp thất_bại: %s", it.toStr(e.vals[0]))
		}
		return a[0]
	})
	reg("giá_trị_hoặc", 2, 2, func(it *Interp, a []Value) Value { return giaTriHoac(a[0], a[1]) })
	reg("lấy_lỗi", 1, 1, func(it *Interp, a []Value) Value {
		if e, ok := laKetQua(a[0]); ok && e.v == kqThatBai {
			return e.vals[0]
		}
		return nil
	})
	// thử_gọi(f, ...): chạy f; lỗi lúc chạy được đổi thành thất_bại(thông báo lỗi).
	reg("thử_gọi", 1, -1, func(it *Interp, a []Value) Value {
		line := it.callLine
		var res Value
		var msg string
		failed := false
		func() {
			depth, mod, asp := it.depth, it.curMod, it.asp
			defer func() {
				if r := recover(); r != nil {
					if ve, ok := r.(*VietError); ok {
						it.depth, it.curMod, it.asp = depth, mod, asp
						failed, msg = true, ve.Msg
						return
					}
					panic(r)
				}
			}()
			res = it.call(a[0], append([]Value(nil), a[1:]...), line)
		}()
		if failed {
			return thatBai(msg)
		}
		if _, ok := laKetQua(res); ok {
			return res
		}
		return thanhCong(res)
	})
}

func giaTriHoac(v, def Value) Value {
	if v == nil {
		return def
	}
	if e, ok := laKetQua(v); ok {
		if e.v == kqThanhCong {
			return e.vals[0]
		}
		return def
	}
	return v
}

// ---------------------------------------------------------------- Chạy
func execGiaiDoan2(it *Interp, st Stmt, env *Env) (int, bool) {
	switch s := st.(type) {
	case *Match:
		return it.execMatch(s, env), true
	case *EnumDef:
		it.execEnum(s, env)
		return ctlNone, true
	}
	return ctlNone, false
}

func evalGiaiDoan2(it *Interp, e Expr, env *Env) (Value, bool) {
	switch n := e.(type) {
	case *Coalesce:
		l := it.eval(n.l, env)
		if l == nil {
			return it.eval(n.r, env), true
		}
		if k, ok := laKetQua(l); ok {
			if k.v == kqThanhCong {
				return k.vals[0], true
			}
			return it.eval(n.r, env), true
		}
		return l, true
	case *Propagate:
		v := it.eval(n.e, env)
		if v == nil {
			panic(&propSignal{nil, n.line})
		}
		if k, ok := laKetQua(v); ok {
			if k.v == kqThanhCong {
				return k.vals[0], true
			}
			panic(&propSignal{k, n.line})
		}
		return v, true
	}
	return nil, false
}

func (it *Interp) execEnum(s *EnumDef, env *Env) {
	t := newEnumType(s.name)
	t.tg = it.tg
	for _, v := range s.variants {
		t.addVariant(it, v.name, v.fields, v.ftypes)
	}
	for _, m := range s.methods {
		t.methods[canon(m.name)] = &Func{name: m.name, params: m.params, body: m.body, env: env, mod: it.curMod, info: m.info, tg: it.tg}
	}
	if len(s.ifaces) > 0 {
		t.ifaces = it.thucHienGiaoDien("Kiểu liệt kê", s.name, s.ifaces, env, s.line,
			func(n string) *Func { return t.methods[n] },
			func(n string, f *Func) { t.methods[n] = f })
	}
	env.setLocal(s.sym, t)
}

func (it *Interp) execMatch(s *Match, env *Env) int {
	v := it.eval(s.subj, env)
	for _, arm := range s.arms {
		for _, p := range arm.pats {
			if !it.matchPat(p, v, env) {
				continue
			}
			if arm.guard != nil && !truthy(it.eval(arm.guard, env)) {
				continue
			}
			return it.execBlock(arm.body, env)
		}
	}
	if s.hasEl {
		return it.execBlock(s.els, env)
	}
	it.fail(s.line, "'khớp' không có trường hợp nào hợp với giá trị %s", it.moTaDai(v))
	return ctlNone
}

func (it *Interp) moTaDai(v Value) string {
	if e, ok := v.(*EnumVal); ok {
		return e.v.typ.name + "." + it.toStr(e)
	}
	return it.moTa(v)
}

func (it *Interp) matchPat(p Pat, v Value, env *Env) bool {
	switch q := p.(type) {
	case *PatWild:
		return true
	case *PatLit:
		return equals(v, q.val)
	case *PatRange:
		return isNum(v) && cmpNum(v, q.lo) >= 0 && cmpNum(v, q.hi) <= 0
	case *PatName:
		if e, ok := v.(*EnumVal); ok {
			if vr := e.v.typ.find(q.name); vr != nil {
				return e.v == vr
			}
		}
		if env.consts != nil && env.consts[q.sym] != nil {
			it.fail(q.line, "'%s' là hằng, không dùng làm tên nhận giá trị trong 'khớp' được", q.name)
		}
		env.setLocal(q.sym, v)
		return true
	case *PatVariant:
		e, ok := v.(*EnumVal)
		var vr *EnumVariant
		if q.enumExpr != nil {
			tv := it.eval(q.enumExpr, env)
			t, ok2 := tv.(*EnumType)
			if !ok2 {
				it.fail(q.line, "Trong mẫu '...%s', phần trước dấu chấm phải là một kiểu liệt kê, nhưng gặp %s", q.name, loai(tv))
			}
			vr = t.find(q.name)
			if vr == nil {
				it.fail(q.line, "Kiểu liệt kê '%s' không có trường hợp '%s' (có: %s)", t.name, q.name, t.tenCacTruongHop())
			}
		} else {
			if !ok {
				return false
			}
			vr = e.v.typ.find(q.name)
			if vr == nil {
				return false
			}
		}
		if !ok || e.v != vr {
			return false
		}
		if !q.hasArgs {
			return true
		}
		if len(q.args) != len(vr.fields) {
			it.fail(q.line, "Trường hợp '%s' mang %d dữ liệu nhưng mẫu viết %d", vr.name, len(vr.fields), len(q.args))
		}
		for i, sp := range q.args {
			if !it.matchPat(sp, e.vals[i], env) {
				return false
			}
		}
		return true
	}
	return false
}

// ---------------------------------------------------------------- hằng
func (it *Interp) khaiBaoHang(s *Let, env *Env) {
	if env.consts != nil {
		if d := env.consts[s.sym]; d != nil && d != s {
			it.fail(s.line, "'%s' là hằng (khai báo ở dòng %d), không khai báo lại được", s.name, d.line)
		}
	}
	if !s.hang {
		return
	}
	if env.consts == nil {
		env.consts = map[Sym]*Let{}
	}
	env.consts[s.sym] = s
}

func (it *Interp) kiemBienLap(name string, sym Sym, env *Env, line int) {
	if env.consts != nil && env.consts[sym] != nil {
		it.fail(line, "'%s' là hằng, không dùng làm biến lặp được", name)
	}
}

// ---------------------------------------------------------------- dấu ?
type propSignal struct {
	v    Value
	line int
}

// runFuncProp: chạy hàm có dùng dấu ?. Gặp thất_bại / rỗng thì hàm trả ngay giá trị đó.
func (it *Interp) runFuncProp(f *Func, env *Env, line int) (res Value) {
	depth, asp, mod := it.depth, it.asp, it.curMod
	var sig *propSignal
	func() {
		defer func() {
			if r := recover(); r != nil {
				if p, ok := r.(*propSignal); ok {
					it.depth, it.asp, it.curMod = depth, asp, mod
					sig = p
					return
				}
				panic(r)
			}
		}()
		res = it.runFuncBody(f, env, line)
	}()
	if sig != nil {
		res = sig.v
		if f.info.ret != nil && !khopB(res, f.info.ret, env.tv) {
			it.fail(sig.line, "Hàm '%s' phải trả về kiểu %s nhưng dấu ? trả về %s", f.name, moTaKieuB(f.info.ret, env.tv), it.moTa(res))
		}
	}
	return res
}
