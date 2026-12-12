package main

import "fmt"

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
}

type Let struct {
	line int
	name string
	val  Expr
	sym  Sym
}
type Assign struct {
	line   int
	target Expr
	val    Expr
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
}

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
			break
		}
		stmts = append(stmts, ps.statement())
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
	if s := ps.guiStatement(); s != nil {
		return s
	}
	tok := ps.peek()
	line := tok.line
	if tok.kind == tKw {
		switch tok.s {
		case "đặt":
			ps.next()
			name := ps.expectId("biến sau 'đặt'")
			var val Expr
			if ps.isOp("=") {
				ps.next()
				ps.skipNl()
				val = ps.expr()
			}
			return &Let{line, name, val, symOf(name)}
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
				name := ps.next().s
				params := ps.params()
				body := ps.funcBody()
				return &FuncDef{line, name, params, body, symOf(name), newFnInfo(params, body)}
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
			var methods []MethodDef
			for {
				ps.skipSep()
				if ps.isKw("hết") {
					ps.next()
					break
				}
				if ps.isKw("hàm") && ps.peekN(1).kind == tId {
					ps.next()
					mname := ps.next().s
					params := ps.params()
					mbody := ps.funcBody()
					methods = append(methods, MethodDef{mname, params, mbody, newFnInfo(params, mbody)})
				} else {
					ps.fail(fmt.Sprintf("Trong 'lớp' chỉ được khai báo hàm (hàm tên(...) ... hết), nhưng gặp %s",
						ps.desc(ps.peek())), nil)
				}
			}
			return &ClassDef{line, name, parent, methods, symOf(name)}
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
			return &Assign{line, e, rhs}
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
	return &For{line, v, a, b, step, body, symOf(v)}
}

func (ps *Parser) params() []string {
	ps.expectOp("(", " sau tên hàm")
	ps.depth++
	var out []string
	if !ps.isOp(")") {
		for {
			name := ps.expectId("cho tham số")
			for _, o := range out {
				if o == name {
					ps.fail(fmt.Sprintf("Tham số '%s' bị trùng", name), nil)
				}
			}
			out = append(out, name)
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
	}
	ps.expectOp(")", " để đóng danh sách tham số")
	ps.depth--
	return out
}

func (ps *Parser) funcBody() []Stmt {
	body := ps.block(false)
	ps.expectKw("hết", " để đóng hàm")
	return body
}

// ---- biểu thức (độ ưu tiên từ thấp đến cao) ----
func (ps *Parser) expr() Expr {
	e := ps.or()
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
		return &Neg{t.line, ps.unary()}
	}
	if ps.isOp("+") {
		ps.next()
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
			e = &Dot{line, e, name, symOf(name)}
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
			params := ps.params()
			body := ps.funcBody()
			return &Lambda{line, params, body, newFnInfo(params, body)}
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
