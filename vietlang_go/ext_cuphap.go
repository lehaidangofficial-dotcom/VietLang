package main

// Phần mở rộng cú pháp (VietLang 1.2): chọn/trường_hợp, biểu thức điều kiện,
// phép cắt ds[a:b], và gọi hàm có sẵn theo kiểu phương thức (ds.độ_dài()).

import "fmt"

// ---------------------------------------------------------------- AST
type Ternary struct {
	line          int
	cond, yes, no Expr
}

type Slice struct {
	line        int
	obj, lo, hi Expr
}

type SwitchCase struct {
	vals []Expr
	body []Stmt
}

type Switch struct {
	line  int
	subj  Expr
	cases []SwitchCase
	els   []Stmt
	hasEl bool
}

// ---------------------------------------------------------------- Phân tích
// chọn x
//
//	trường_hợp 1, 2 thì ...
//	trường_hợp "a" thì ...
//	khác ...
//
// hết
func (ps *Parser) switchStmt(line int) Stmt {
	subj := ps.expr()
	sw := &Switch{line: line, subj: subj}
	ps.skipSep()
	for ps.isKw("trường_hợp") {
		ps.next()
		var vals []Expr
		for {
			vals = append(vals, ps.expr())
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
		ps.expectKw("thì", " sau giá trị của 'trường_hợp'")
		body := ps.block(false)
		sw.cases = append(sw.cases, SwitchCase{vals, body})
	}
	if ps.isKw("khác") {
		ps.next()
		sw.els = ps.block(false)
		sw.hasEl = true
	}
	if len(sw.cases) == 0 && !sw.hasEl {
		ps.fail(fmt.Sprintf("Sau 'chọn' cần ít nhất một 'trường_hợp', nhưng gặp %s", ps.desc(ps.peek())), nil)
	}
	ps.expectKw("hết", " để đóng 'chọn'")
	return sw
}

// ---------------------------------------------------------------- Chạy
func (it *Interp) execExt(st Stmt, env *Env) (int, bool) {
	switch s := st.(type) {
	case *Switch:
		v := it.eval(s.subj, env)
		for _, c := range s.cases {
			for _, ce := range c.vals {
				if equals(v, it.eval(ce, env)) {
					return it.switchBody(c.body, env), true
				}
			}
		}
		if s.hasEl {
			return it.switchBody(s.els, env), true
		}
		return ctlNone, true
	}
	return it.execExtMore(st, env)
}

// 'thoát' trong 'chọn' chỉ ra khỏi 'chọn' khi không nằm trong vòng lặp; giữ đúng ngữ nghĩa
// đơn giản: chuyển tiếp mọi tín hiệu lên khối ngoài.
func (it *Interp) switchBody(body []Stmt, env *Env) int {
	return it.execBlock(body, env)
}

func (it *Interp) evalExt(e Expr, env *Env) (Value, bool) {
	switch n := e.(type) {
	case *Ternary:
		if truthy(it.eval(n.cond, env)) {
			return it.eval(n.yes, env), true
		}
		return it.eval(n.no, env), true
	case *Slice:
		obj := it.eval(n.obj, env)
		var lo, hi *int
		if n.lo != nil {
			v := it.toSliceInt(it.eval(n.lo, env), n.line)
			lo = &v
		}
		if n.hi != nil {
			v := it.toSliceInt(it.eval(n.hi, env), n.line)
			hi = &v
		}
		return it.sliceValue(obj, lo, hi, n.line), true
	}
	return it.evalExtMore(e, env)
}

func (it *Interp) toSliceInt(v Value, line int) int {
	switch x := v.(type) {
	case int64:
		return int(x)
	case nil:
		return 0
	}
	if f, ok := toFloat(v); ok && f == float64(int64(f)) {
		return int(f)
	}
	it.fail(line, "Chỉ số cắt phải là số nguyên, nhưng gặp %s", loai(v))
	return 0
}

func (it *Interp) sliceValue(obj Value, lo, hi *int, line int) Value {
	switch x := obj.(type) {
	case *List:
		a, b := sliceBounds(x.dai(), lo, hi)
		switch x.loai() {
		case lkNguyen:
			return danhSachSo(banChep(x.phu.so[a:b]))
		case lkThuc:
			return &List{phu: &listPhu{loai: lkThuc, thuc: banChep(x.phu.thuc[a:b])}}
		}
		return &List{vals: append([]Value(nil), x.ds()[a:b]...)}
	case string:
		if c := it.chiMuc(x); c.dung {
			a, b := sliceBounds(c.dem, lo, hi)
			if b <= a {
				return ""
			}
			return it.boxStr(x[c.viTri(x, a):c.viTri(x, b)])
		}
		rs := []rune(x)
		a, b := sliceBounds(len(rs), lo, hi)
		return string(rs[a:b])
	}
	if v, ok := it.sliceExt(obj, lo, hi); ok {
		return v
	}
	it.fail(line, "Chỉ cắt [a:b] được danh sách hoặc chuỗi, nhưng gặp %s", loai(obj))
	return nil
}

// builtinMethod: x.tên(...) với x là giá trị có sẵn (danh sách, chuỗi, từ điển, số...)
// sẽ gọi hàm có sẵn tên(x, ...). Ví dụ ds.độ_dài(), s.chữ_hoa(), ds.thêm(5).
func (it *Interp) builtinMethod(obj Value, name string) Value {
	switch obj.(type) {
	case *Object, *Module, *Super, *Class:
		return nil
	}
	v, ok := it.root.getLocalName(name)
	if !ok {
		v, ok = it.root.getLocalName(methodAlias(name))
		if !ok {
			return nil
		}
	}
	b, ok := v.(*Builtin)
	if !ok || b.lo == 0 && b.hi == 0 {
		return nil
	}
	lo, hi := b.lo-1, b.hi
	if lo < 0 {
		lo = 0
	}
	if hi > 0 {
		hi--
	}
	fn := b.fn
	return &Builtin{name: b.name, lo: lo, hi: hi, fn: func(it *Interp, a []Value) Value {
		args := make([]Value, 0, len(a)+1)
		args = append(args, obj)
		args = append(args, a...)
		return fn(it, args)
	}}
}

// Một vài tên quen thuộc từ ngôn ngữ khác.
var methodAliases = map[string]string{
	"length": "độ_dài", "len": "độ_dài", "upper": "chữ_hoa", "lower": "chữ_thường",
	"split": "tách", "join": "nối", "replace": "thay", "strip": "bỏ_khoảng_trắng",
	"append": "thêm", "insert": "chèn", "pop": "lấy_ra", "keys": "khóa", "values": "giá_trị",
	"contains": "chứa", "find": "tìm", "count": "đếm", "map": "ánh_xạ", "filter": "lọc",
	"reverse": "đảo", "sort": "sắp_xếp",
}

func methodAlias(name string) string {
	if a, ok := methodAliases[name]; ok {
		return a
	}
	return name
}
