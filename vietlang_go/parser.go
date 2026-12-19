package main

import (
	"fmt"
	"slices"
	"sync/atomic"
)

// ---------------------------------------------------------------- AST
type Expr interface{}
type Stmt interface{}

const (
	opEq = iota
	opNe
	opLt
	opGt
	opLe
	opGe
	opIn
	opAdd
	opSub
	opMul
	opDiv
	opFloorDiv
	opMod
	opPow
)

var opNames = []string{"==", "!=", "<", ">", "<=", ">=", "trong", "+", "-", "*", "/", "//", "%", "**"}
var opByText = map[string]int{"==": opEq, "!=": opNe, "<": opLt, ">": opGt, "<=": opLe, ">=": opGe,
	"trong": opIn, "+": opAdd, "-": opSub, "*": opMul, "/": opDiv, "//": opFloorDiv, "%": opMod, "**": opPow}

type Lit struct {
	line int
	val  Value
}
type Var struct {
	line int
	name string
	sym  Sym
}
type Bin struct {
	line int
	op   int
	l, r Expr
}
type Neg struct {
	line int
	e    Expr
}
type Not struct {
	line int
	e    Expr
}
type And struct {
	line int
	l, r Expr
}
type Or struct {
	line int
	l, r Expr
}
type Call struct {
	line int
	f    Expr
	args []Expr
}
type Index struct {
	line     int
	obj, idx Expr
}
type ListLit struct {
	line  int
	items []Expr
}
type DictLit struct {
	line       int
	keys, vals []Expr
}
type Lambda struct {
	line   int
	params []string
	body   []Stmt
	info   *FnInfo
}
type Dot struct {
	line int
	obj  Expr
	name string
	sym  Sym
	// giai đoạn 8: bộ nhớ đệm tại chỗ cho đọc / gán thuộc tính đối tượng (hinh_dang.go)
	icDoc, icGhi atomic.Pointer[ghiNhoDot]
	truot        atomic.Uint32
}

type Let struct {
	line int
	name string
	val  Expr
	sym  Sym
	kieu *Kieu // kiểu khai báo (nil = không khai báo)
	hang bool  // khai báo bằng 'hằng': không gán lại được
}
type Assign struct {
	line     int
	target   Expr
	val      Expr
	kieu     *Kieu // do bộ kiểm tra kiểu gắn vào: kiểu của biến / phần tử được gán
	kieuKhoa *Kieu // gán vào từ_điển[K, V]: kiểu khóa
}
type ExprStmt struct {
	line int
	e    Expr
}
type If struct {
	line int
	cond Expr
	body []Stmt
	els  []Stmt
}
type While struct {
	line int
	cond Expr
	body []Stmt
}
type For struct {
	line       int
	v          string
	a, b, step Expr
	body       []Stmt
	vs         Sym
	jit        atomic.Pointer[jitTrangVong] // giai đoạn 13: dịch riêng vòng lặp (jit_vong.go)
	themMoi    []Sym                        // danh sách được thêm phần tử ở mỗi lần lặp (cấp sẵn chỗ)
}
type ForEach struct {
	line int
	v    string
	it   Expr
	body []Stmt
	vs   Sym
}
type FuncDef struct {
	line   int
	name   string
	params []string
	body   []Stmt
	sym    Sym
	info   *FnInfo
}
type Return struct {
	line int
	e    Expr
}
type Break struct{ line int }
type Continue struct{ line int }
type Try struct {
	line    int
	body    []Stmt
	v       string
	handler []Stmt
	vs      Sym
}
type MethodDef struct {
	name   string
	params []string
	body   []Stmt
	info   *FnInfo
}
type ClassDef struct {
	line    int
	name    string
	parent  Expr
	methods []MethodDef
	sym     Sym
	fields  []FieldDef
	ifaces  []Expr // thực_hiện ... (giai đoạn 3)
}

// FieldDef: thuộc tính khai báo trong thân lớp: đặt tên = giá_trị
type FieldDef struct {
	line int
	name string
	val  Expr // nil: giá trị rỗng
	kieu *Kieu
}
type Import struct {
	line  int
	path  Expr
	alias string
}

// ---------------------------------------------------------------- Parser
type Parser struct {
	t     []Token
	p     int
	depth int // >0: đang trong ( [ { nên bỏ qua xuống dòng
	nest  int // độ lồng nhau hiện tại của biểu thức / câu lệnh
	// mới 1.5: đang ở trong thân hàm (cho dấu ?), và thân hàm vừa đọc có dùng dấu ? không
	fnDepth   int
	propCount int
	lastProp  bool
	// mới (giai đoạn 3): tên biến kiểu của các hàm tổng quát đang đọc, trong cùng ở cuối
	tvars [][]string
	// mới (giai đoạn 4): ghi lại các khối lệnh (dòng mở, dòng đóng) cho --dinh-dang
	ghiKhoi bool
	khoi    [][2]int
}

// maxNest giới hạn độ lồng nhau khi phân tích cú pháp. Mã lồng quá sâu (ví dụ
// hàng trăm nghìn dấu '[') sẽ báo lỗi tiếng Việt thay vì làm tràn ngăn xếp và sập chương trình.
const maxNest = 1500

func (ps *Parser) enter() {
	ps.nest++
	if ps.nest > maxNest {
		ps.fail(fmt.Sprintf("Mã lồng nhau quá sâu (hơn %d tầng)", maxNest), nil)
	}
}

func (ps *Parser) leave() { ps.nest-- }

func isEndKw(s string) bool {
	return s == "hết" || s == "khác" || s == "bắt" || s == "trường_hợp"
}

func parseSource(src string) (prog []Stmt, err *VietError) {
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(*VietError); ok {
				err = ve
				return
			}
			panic(r)
		}
	}()
	toks := lex(src)
	ps := &Parser{t: toks}
	prog = ps.parseProgram()
	if loi := kiemTraKieu(prog); len(loi) > 0 {
		e := *loi[0]
		if len(loi) > 1 {
			e.Msg += fmt.Sprintf("\n(còn %d lỗi kiểu khác; xem hết bằng: vietlang --kiem-tra tên_file.viet)", len(loi)-1)
		}
		err = &e
	}
	return
}

// phanTichVaKiemTra: như parseSource nhưng trả về đủ mọi lỗi kiểu (cho lệnh --kiem-tra).
func phanTichVaKiemTra(src string) (prog []Stmt, loi []*VietError) {
	defer func() {
		if r := recover(); r != nil {
			if ve, ok := r.(*VietError); ok {
				loi = []*VietError{ve}
				return
			}
			panic(r)
		}
	}()
	toks := lex(src)
	ps := &Parser{t: toks}
	prog = ps.parseProgram()
	loi = kiemTraKieu(prog)
	return
}

func (ps *Parser) idx(k int) int {
	i := ps.p
	last := len(ps.t) - 1
	for {
		if ps.depth > 0 {
			for i < last && ps.t[i].kind == tNl {
				i++
			}
		}
		if k == 0 || i >= last {
			if i > last {
				return last
			}
			return i
		}
		i++
		k--
	}
}

func (ps *Parser) peek() *Token       { return &ps.t[ps.idx(0)] }
func (ps *Parser) peekN(k int) *Token { return &ps.t[ps.idx(k)] }

func (ps *Parser) next() *Token {
	i := ps.idx(0)
	tok := &ps.t[i]
	if tok.kind == tEOF {
		ps.p = i
	} else {
		ps.p = i + 1
	}
	return tok
}

func (ps *Parser) desc(tok *Token) string {
	switch tok.kind {
	case tNl:
		return "xuống dòng"
	case tEOF:
		return "hết chương trình"
	case tStr:
		return fmt.Sprintf("chuỗi \"%s\"", tok.s)
	case tNum:
		return "'" + tok.s + "'"
	}
	return "'" + tok.s + "'"
}

func (ps *Parser) fail(msg string, tok *Token) {
	if tok == nil {
		tok = ps.peek()
	}
	panic(&VietError{Msg: msg, Line: tok.line, EOF: tok.kind == tEOF})
}

func (ps *Parser) isKw(names ...string) bool {
	tok := ps.peek()
	if tok.kind != tKw {
		return false
	}
	for _, n := range names {
		if tok.s == n {
			return true
		}
	}
	return false
}

func (ps *Parser) isOp(ops ...string) bool {
	tok := ps.peek()
	if tok.kind != tOp {
		return false
	}
	for _, o := range ops {
		if tok.s == o {
			return true
		}
	}
	return false
}

func (ps *Parser) expectKw(name, ctx string) *Token {
	if !ps.isKw(name) {
		ps.fail(fmt.Sprintf("Cần '%s'%s, nhưng gặp %s", name, ctx, ps.desc(ps.peek())), nil)
	}
	return ps.next()
}

func (ps *Parser) expectOp(op, ctx string) *Token {
	if !ps.isOp(op) {
		ps.fail(fmt.Sprintf("Cần '%s'%s, nhưng gặp %s", op, ctx, ps.desc(ps.peek())), nil)
	}
	return ps.next()
}

func (ps *Parser) expectId(ctx string) string {
	tok := ps.peek()
	if tok.kind != tId {
		ps.fail(fmt.Sprintf("Cần một tên %s, nhưng gặp %s", ctx, ps.desc(tok)), nil)
	}
	return ps.next().s
}

func (ps *Parser) skipNl() {
	for ps.peek().kind == tNl {
		ps.next()
	}
}

func (ps *Parser) skipSep() {
	for ps.peek().kind == tNl || ps.isOp(";") {
		ps.next()
	}
}

// ---- chương trình và khối lệnh ----
func (ps *Parser) parseProgram() []Stmt {
	body := ps.block(true)
	tok := ps.peek()
	if tok.kind != tEOF {
		ps.fail(fmt.Sprintf("Thừa '%s': không có khối lệnh nào đang mở", tok.s), tok)
	}
	return body
}

func (ps *Parser) block(top bool) []Stmt {
	saved := ps.depth
	ps.depth = 0
	var stmts []Stmt
	moDong := -1
	if ps.ghiKhoi && !top && ps.p > 0 {
		moDong = ps.t[ps.p-1].line
	}
	for {
		ps.skipSep()
		tok := ps.peek()
		if tok.kind == tEOF {
			if !top {
				ps.fail("Thiếu 'hết' để đóng khối lệnh", nil)
			}
			break
		}
		if tok.kind == tKw && isEndKw(tok.s) {
			if moDong >= 0 {
				ps.khoi = append(ps.khoi, [2]int{moDong, tok.line})
			}
			break
		}
		dau := tok.line
		stmts = append(stmts, ps.statement())
		if ps.ghiKhoi {
			ps.ghiVoKhoi(stmts[len(stmts)-1], dau)
		}
		tok = ps.peek()
		ok := tok.kind == tNl || tok.kind == tEOF || (tok.kind == tOp && tok.s == ";") ||
			(tok.kind == tKw && isEndKw(tok.s))
		if !ok {
			ps.fail(fmt.Sprintf("Không mong đợi %s sau câu lệnh (mỗi lệnh nên nằm trên một dòng)", ps.desc(tok)), nil)
		}
	}
	ps.depth = saved
	return stmts
}

// ---- câu lệnh ----
func (ps *Parser) statement() Stmt {
	ps.enter()
	defer ps.leave()
	if s := ps.guiStatement(); s != nil {
		return s
	}
	if s := ps.cauLenhMoi(); s != nil {
		return s
	}
	tok := ps.peek()
	line := tok.line
	if tok.kind == tKw {
		switch tok.s {
		case "đặt":
			ps.next()
			name := ps.expectId("biến sau 'đặt'")
			var k *Kieu
			if ps.isOp(":") {
				ps.next()
				k = ps.kieu("cho biến '" + name + "'")
			}
			var val Expr
			if ps.isOp("=") {
				ps.next()
				ps.skipNl()
				val = ps.expr()
			}
			return &Let{line, name, val, symOf(name), k, false}
		case "nếu":
			ps.next()
			return ps.ifTail(line)
		case "khi":
			ps.next()
			cond := ps.expr()
			ps.expectKw("làm", " sau điều kiện của 'khi'")
			body := ps.block(false)
			ps.expectKw("hết", " để đóng 'khi'")
			return &While{line, cond, body}
		case "lặp":
			return ps.forStmt(line)
		case "hàm":
			if ps.peekN(1).kind == tId {
				ps.next()
				h := ps.docHam(line, false)
				return &FuncDef{line, h.name, h.params, h.body, symOf(h.name), h.info}
			}
		case "trả":
			ps.next()
			if ps.isKw("về") {
				ps.next()
			}
			nxt := ps.peek()
			if nxt.kind == tNl || nxt.kind == tEOF || (nxt.kind == tOp && nxt.s == ";") ||
				(nxt.kind == tKw && isEndKw(nxt.s)) {
				return &Return{line, nil}
			}
			return &Return{line, ps.expr()}
		case "thoát":
			ps.next()
			return &Break{line}
		case "tiếp":
			ps.next()
			return &Continue{line}
		case "lớp":
			ps.next()
			name := ps.expectId("cho lớp")
			var parent Expr
			if ps.isKw("kế_thừa") {
				ps.next()
				parent = ps.expr()
			}
			ifaces := ps.thucHien()
			var methods []MethodDef
			var fields []FieldDef
			for {
				ps.skipSep()
				if ps.isKw("hết") {
					ps.next()
					break
				}
				if ps.isKw("hàm") && ps.peekN(1).kind == tId {
					h := ps.docHam(ps.next().line, false)
					methods = append(methods, MethodDef{h.name, h.params, h.body, h.info})
				} else if ps.isKw("đặt") {
					// thuộc tính có giá trị ban đầu: mỗi đối tượng mới nhận một bản riêng
					fline := ps.next().line
					fname := ps.expectId("thuộc tính sau 'đặt'")
					var fk *Kieu
					if ps.isOp(":") {
						ps.next()
						fk = ps.kieu("cho thuộc tính '" + fname + "'")
					}
					var fval Expr
					if ps.isOp("=") {
						ps.next()
						ps.skipNl()
						fval = ps.expr()
					}
					fields = append(fields, FieldDef{fline, fname, fval, fk})
				} else {
					ps.fail(fmt.Sprintf("Trong 'lớp' chỉ được khai báo hàm (hàm tên(...) ... hết) hoặc thuộc tính (đặt tên = giá_trị), nhưng gặp %s",
						ps.desc(ps.peek())), nil)
				}
			}
			return &ClassDef{line, name, parent, methods, symOf(name), fields, ifaces}
		case "chọn":
			ps.next()
			return ps.switchStmt(line)
		case "nạp":
			ps.next()
			path := ps.expr()
			alias := ""
			if ps.isKw("là") {
				ps.next()
				alias = ps.expectId("cho mô đun")
			}
			return &Import{line, path, alias}
		case "thử":
			ps.next()
			body := ps.block(false)
			ps.expectKw("bắt", " sau khối 'thử'")
			v := ""
			t0, t1 := ps.peek(), ps.peekN(1)
			if t0.kind == tId && (t1.kind != tOp || t1.s == ";") {
				v = ps.next().s
			}
			handler := ps.block(false)
			ps.expectKw("hết", " để đóng 'thử'")
			return &Try{line, body, v, handler, symOf(v)}
		}
	}
	// câu lệnh biểu thức hoặc gán
	e := ps.expr()
	tok = ps.peek()
	if tok.kind == tOp {
		switch tok.s {
		case "=", "+=", "-=", "*=", "/=", "%=":
			switch e.(type) {
			case *Var, *Index, *Dot:
			default:
				ps.fail("Không thể gán giá trị cho biểu thức này", tok)
			}
			opText := tok.s
			ps.next()
			ps.skipNl()
			rhs := ps.expr()
			if opText != "=" {
				rhs = &Bin{line, opByText[opText[:len(opText)-1]], e, rhs}
			}
			return &Assign{line, e, rhs, nil, nil}
		case "++", "--":
			// x++ / x-- : viết tắt của x += 1 / x -= 1
			switch e.(type) {
			case *Var, *Index, *Dot:
			default:
				ps.fail(fmt.Sprintf("Chỉ dùng '%s' sau một biến, phần tử hoặc thuộc tính", tok.s), tok)
			}
			op := opByText[tok.s[:1]]
			ps.next()
			return &Assign{line, e, &Bin{line, op, e, &Lit{line, int64(1)}}, nil, nil}
		}
	}
	return &ExprStmt{line, e}
}

func (ps *Parser) ifTail(line int) Stmt {
	cond := ps.expr()
	ps.expectKw("thì", " sau điều kiện của 'nếu'")
	body := ps.block(false)
	var other []Stmt
	if ps.isKw("khác") {
		ps.next()
		if ps.isKw("nếu") {
			ln := ps.next().line
			other = []Stmt{ps.ifTail(ln)} // nhánh trong tự đóng bằng 'hết'
			return &If{line, cond, body, other}
		}
		other = ps.block(false)
	}
	ps.expectKw("hết", " để đóng 'nếu'")
	return &If{line, cond, body, other}
}

func (ps *Parser) forStmt(line int) Stmt {
	ps.next() // lặp
	if ps.isKw("mỗi") {
		ps.next()
		v := ps.expectId("cho biến lặp")
		ps.expectKw("trong", " sau tên biến của 'lặp mỗi'")
		it := ps.expr()
		ps.expectKw("làm", " sau 'lặp mỗi ... trong ...'")
		body := ps.block(false)
		ps.expectKw("hết", " để đóng 'lặp'")
		return &ForEach{line, v, it, body, symOf(v)}
	}
	v := ps.expectId("cho biến lặp")
	ps.expectKw("từ", " sau tên biến của 'lặp'")
	a := ps.expr()
	ps.expectKw("đến", " sau giá trị bắt đầu")
	b := ps.expr()
	var step Expr
	if ps.isKw("bước") {
		ps.next()
		step = ps.expr()
	}
	ps.expectKw("làm", " sau 'lặp ... từ ... đến ...'")
	body := ps.block(false)
	ps.expectKw("hết", " để đóng 'lặp'")
	return &For{line: line, v: v, a: a, b: b, step: step, body: body, vs: symOf(v), themMoi: danhSachThemMoiLan(body)}
}

// danhSachThemMoiLan: các biến được 'thêm(x, ...)' ở mỗi lần lặp (câu lệnh đứng thẳng trong
// thân vòng lặp, thân không có 'thoát' / 'tiếp' / 'trả về' của vòng lặp này). Bộ thông dịch
// cấp sẵn chỗ cho các danh sách đó trước khi lặp, khỏi phải chép lại nhiều lần khi lớn dần.
func danhSachThemMoiLan(body []Stmt) []Sym {
	var r []Sym
	for _, st := range body {
		switch x := st.(type) {
		case *ExprStmt:
			if c, ok := x.e.(*Call); ok && len(c.args) == 2 {
				if f, ok := c.f.(*Var); ok && f.name == "thêm" {
					if v, ok := c.args[0].(*Var); ok && !slices.Contains(r, v.sym) {
						r = append(r, v.sym)
					}
				}
			}
		}
	}
	if len(r) == 0 {
		return nil
	}
	thoat := false
	var xet func(ss []Stmt)
	xet = func(ss []Stmt) {
		for _, st := range ss {
			switch x := st.(type) {
			case *Break, *Continue, *Return:
				thoat = true
			case *If:
				xet(x.body)
				xet(x.els)
			case *Try, *Switch, *Match:
				thoat = true // không xét sâu: coi như có thể thoát
			}
		}
	}
	xet(body)
	if thoat {
		return nil
	}
	return r
}

func (ps *Parser) params() ([]string, []*Kieu) {
	ps.expectOp("(", " sau tên hàm")
	ps.depth++
	var out []string
	var types []*Kieu
	if !ps.isOp(")") {
		for {
			name := ps.expectId("cho tham số")
			for _, o := range out {
				if o == name {
					ps.fail(fmt.Sprintf("Tham số '%s' bị trùng", name), nil)
				}
			}
			out = append(out, name)
			var k *Kieu
			if ps.isOp(":") {
				ps.next()
				k = ps.kieu("cho tham số '" + name + "'")
			}
			types = append(types, k)
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
	}
	ps.expectOp(")", " để đóng danh sách tham số")
	ps.depth--
	return out, types
}

func (ps *Parser) funcBody() []Stmt {
	before := ps.propCount
	ps.fnDepth++
	body := ps.block(false)
	ps.fnDepth--
	ps.expectKw("hết", " để đóng hàm")
	ps.lastProp = ps.propCount != before
	return body
}

// fnInfo: thông tin của hàm vừa đọc xong thân (gọi ngay sau funcBody).
func (ps *Parser) fnInfo(params []string, body []Stmt, ptypes []*Kieu, ret *Kieu) *FnInfo {
	info := ganKieuHam(newFnInfo(params, body), ptypes, ret)
	info.hasProp = ps.lastProp
	return info
}

// ---- biểu thức (độ ưu tiên từ thấp đến cao) ----
func (ps *Parser) expr() Expr {
	ps.enter()
	defer ps.leave()
	e := ps.or()
	// a ?? b : dùng b khi a rỗng (hoặc là thất_bại)
	if ps.isOp("??") {
		line := ps.next().line
		ps.skipNl()
		e = &Coalesce{line, e, ps.expr()}
		return e
	}
	// Biểu thức điều kiện: a nếu điều_kiện khác b
	if ps.isKw("nếu") {
		line := ps.next().line
		cond := ps.or()
		ps.expectKw("khác", " trong biểu thức 'a nếu điều_kiện khác b'")
		other := ps.expr()
		return &Ternary{line, cond, e, other}
	}
	return e
}

func (ps *Parser) or() Expr {
	left := ps.and()
	for ps.isKw("hoặc") {
		line := ps.next().line
		ps.skipNl()
		left = &Or{line, left, ps.and()}
	}
	return left
}

func (ps *Parser) and() Expr {
	left := ps.not()
	for ps.isKw("và") {
		line := ps.next().line
		ps.skipNl()
		left = &And{line, left, ps.not()}
	}
	return left
}

func (ps *Parser) not() Expr {
	if ps.isKw("không") {
		line := ps.next().line
		ps.enter()
		defer ps.leave()
		return &Not{line, ps.not()}
	}
	return ps.comp()
}

func (ps *Parser) comp() Expr {
	left := ps.add()
	for {
		if ps.isOp("==", "!=", "<", ">", "<=", ">=") {
			t := ps.next()
			ps.skipNl()
			left = &Bin{t.line, opByText[t.s], left, ps.add()}
		} else if ps.isKw("trong") {
			t := ps.next()
			left = &Bin{t.line, opIn, left, ps.add()}
		} else if ps.isKw("không") && ps.peekN(1).kind == tKw && ps.peekN(1).s == "trong" {
			t := ps.next()
			ps.next()
			left = &Not{t.line, &Bin{t.line, opIn, left, ps.add()}}
		} else {
			return left
		}
	}
}

func (ps *Parser) add() Expr {
	left := ps.mul()
	for ps.isOp("+", "-") {
		t := ps.next()
		ps.skipNl()
		left = &Bin{t.line, opByText[t.s], left, ps.mul()}
	}
	return left
}

func (ps *Parser) mul() Expr {
	left := ps.unary()
	for ps.isOp("*", "/", "//", "%") {
		t := ps.next()
		ps.skipNl()
		left = &Bin{t.line, opByText[t.s], left, ps.unary()}
	}
	return left
}

func (ps *Parser) unary() Expr {
	if ps.isOp("-") {
		t := ps.next()
		ps.enter()
		defer ps.leave()
		return &Neg{t.line, ps.unary()}
	}
	if ps.isOp("+") {
		ps.next()
		ps.enter()
		defer ps.leave()
		return ps.unary()
	}
	return ps.power()
}

func (ps *Parser) power() Expr {
	base := ps.postfix()
	if ps.isOp("**") {
		t := ps.next()
		ps.skipNl()
		return &Bin{t.line, opPow, base, ps.unary()}
	}
	return base
}

func (ps *Parser) postfix() Expr {
	e := ps.primary()
	for {
		if ps.isOp("(") {
			line := ps.next().line
			ps.depth++
			var args []Expr
			if !ps.isOp(")") {
				for {
					args = append(args, ps.expr())
					if ps.isOp(",") {
						ps.next()
						if ps.isOp(")") {
							break
						}
						continue
					}
					break
				}
			}
			ps.expectOp(")", " để đóng lời gọi hàm")
			ps.depth--
			e = &Call{line, e, args}
		} else if ps.isOp("[") {
			line := ps.next().line
			ps.depth++
			var idx Expr
			if !ps.isOp(":") {
				idx = ps.expr()
			}
			if ps.isOp(":") {
				ps.next()
				var hi Expr
				if !ps.isOp("]") {
					hi = ps.expr()
				}
				ps.expectOp("]", " để đóng phép cắt [a:b]")
				ps.depth--
				e = &Slice{line, e, idx, hi}
				continue
			}
			ps.expectOp("]", " để đóng chỉ số")
			ps.depth--
			e = &Index{line, e, idx}
		} else if ps.isOp(".") {
			line := ps.next().line
			name := ps.expectId("sau dấu '.'")
			e = &Dot{line: line, obj: e, name: name, sym: symOf(name)}
		} else if ps.isOp("?") {
			t := ps.next()
			if ps.fnDepth == 0 {
				ps.fail("Dấu ? (chuyển lỗi lên hàm gọi) chỉ dùng được bên trong hàm", t)
			}
			ps.propCount++
			e = &Propagate{t.line, e}
		} else {
			return e
		}
	}
}

func (ps *Parser) primary() Expr {
	tok := ps.peek()
	line := tok.line
	switch tok.kind {
	case tNum:
		ps.next()
		return &Lit{line, tok.num}
	case tStr:
		ps.next()
		return &Lit{line, tok.s}
	case tId:
		ps.next()
		return &Var{line, tok.s, symOf(tok.s)}
	case tKw:
		switch tok.s {
		case "đúng":
			ps.next()
			return &Lit{line, true}
		case "sai":
			ps.next()
			return &Lit{line, false}
		case "rỗng":
			ps.next()
			return &Lit{line, nil}
		case "hàm":
			ps.next()
			ps.tvars = append(ps.tvars, nil) // biến kiểu của hàm bao ngoài: không biết ở đây
			params, ptypes := ps.params()
			ret := ps.kieuTraVe()
			body := ps.funcBody()
			ps.tvars = ps.tvars[:len(ps.tvars)-1]
			return &Lambda{line, params, body, ps.fnInfo(params, body, ptypes, ret)}
		}
	case tOp:
		switch tok.s {
		case "(":
			ps.next()
			ps.depth++
			e := ps.expr()
			ps.expectOp(")", " để đóng ngoặc")
			ps.depth--
			return e
		case "[":
			ps.next()
			ps.depth++
			var items []Expr
			for !ps.isOp("]") {
				items = append(items, ps.expr())
				if ps.isOp(",") {
					ps.next()
					continue
				}
				break
			}
			ps.expectOp("]", " để đóng danh sách")
			ps.depth--
			return &ListLit{line, items}
		case "{":
			ps.next()
			ps.depth++
			var keys, vals []Expr
			for !ps.isOp("}") {
				k := ps.expr()
				ps.expectOp(":", " giữa khóa và giá trị")
				v := ps.expr()
				keys = append(keys, k)
				vals = append(vals, v)
				if ps.isOp(",") {
					ps.next()
					continue
				}
				break
			}
			ps.expectOp("}", " để đóng từ điển")
			ps.depth--
			return &DictLit{line, keys, vals}
		}
	}
	ps.fail(fmt.Sprintf("Không hiểu %s ở đây (cần một giá trị hoặc biểu thức)", ps.desc(tok)), tok)
	return nil
}
