package main

// Kiểm tra tĩnh cho luồng riêng (giai đoạn 6), chạy cùng bộ kiểm tra kiểu, trước khi chạy.
//
// luồng_riêng / song_song chạy hàm trên BẢN SAO dữ liệu của chương trình (giống Rust:
// mỗi luồng giữ phần dữ liệu của mình). Vì vậy câu 'x = ...' với x là biến ở ngoài hàm
// chỉ đổi bản sao và bị mất khi luồng xong. Đó gần như chắc chắn là lỗi, nên báo ngay
// trước khi chạy, như trình biên dịch Rust từ chối đổi biến ngoài trong luồng.
//
// Chỉ báo khi chắc chắn: hàm truyền vào là 'hàm(...) ... hết' viết ngay tại chỗ, hoặc tên
// của một hàm khai báo đúng một lần bằng 'hàm tên(...)'. Gặp loại câu lệnh lạ thì bỏ qua.

import "fmt"

type ktLuong struct {
	hamTen  map[string][]*FuncDef // tên -> các 'hàm tên(...)' khai báo bằng tên đó
	tenKhac map[string]bool       // tên còn được khai báo theo cách khác (đặt, tham số, lặp...)
	daBao   map[*Assign]bool
	loi     []*VietError
}

func kiemTraLuongRieng(prog []Stmt, conCho int) []*VietError {
	if conCho <= 0 {
		return nil
	}
	k := &ktLuong{hamTen: map[string][]*FuncDef{}, tenKhac: map[string]bool{}, daBao: map[*Assign]bool{}}
	// Lượt 1: ghi lại mọi khai báo tên.
	if !duyetCay(prog, func(n interface{}) {
		switch x := n.(type) {
		case *FuncDef:
			k.hamTen[x.name] = append(k.hamTen[x.name], x)
		}
		for _, t := range tenKhaiBao(n, false) {
			k.tenKhac[t] = true
		}
	}) {
		return nil
	}
	// Lượt 2: tìm các lời gọi luồng_riêng / song_song.
	duyetCay(prog, func(n interface{}) {
		c, ok := n.(*Call)
		if !ok {
			return
		}
		v, ok := c.f.(*Var)
		if !ok {
			return
		}
		ten := stripDiacritics(v.name)
		if (ten != "luong_rieng" && ten != "song_song") || len(k.hamTen[v.name]) > 0 || k.tenKhac[v.name] {
			return // người dùng tự đặt tên trùng: không phải hàm có sẵn
		}
		soDoi := 1
		if ten == "song_song" {
			soDoi = 2
		}
		for i := 0; i < soDoi && i < len(c.args); i++ {
			switch f := c.args[i].(type) {
			case *Lambda:
				k.kiemHam(f.params, f.body, v.name, conCho)
			case *Var:
				ds := k.hamTen[f.name]
				if len(ds) == 1 && !k.tenKhac[f.name] {
					k.kiemHam(ds[0].params, ds[0].body, v.name, conCho)
				}
			}
		}
	})
	return k.loi
}

// kiemHam: báo mọi câu 'x = ...' trong hàm với x không khai báo trong hàm.
func (k *ktLuong) kiemHam(params []string, body []Stmt, goi string, conCho int) {
	co := map[string]bool{}
	for _, p := range params {
		co[p] = true
	}
	var gan []*Assign
	if !duyetCay(body, func(n interface{}) {
		for _, t := range tenKhaiBao(n, true) {
			co[t] = true
		}
		if a, ok := n.(*Assign); ok {
			if _, ok := a.target.(*Var); ok {
				gan = append(gan, a)
			}
		}
	}) {
		return
	}
	for _, a := range gan {
		t := a.target.(*Var).name
		// tên không khai báo ở đâu cả: lúc chạy đã báo 'chưa được khai báo', không báo thêm
		if co[t] || k.daBao[a] || len(k.loi) >= conCho || (!k.tenKhac[t] && len(k.hamTen[t]) == 0) {
			continue
		}
		k.daBao[a] = true
		k.loi = append(k.loi, &VietError{Line: a.line, Msg: fmt.Sprintf(
			"Hàm chạy bằng '%s' gán biến '%s' ở ngoài hàm. Mỗi luồng riêng chạy trên bản sao dữ liệu, "+
				"nên thay đổi này sẽ mất khi luồng xong. Hãy trả kết quả ra bằng 'trả về', gửi qua kênh, "+
				"hoặc dùng số_chung / dữ_liệu_chung để các luồng cùng sửa một chỗ", goi, t)})
	}
}

// tenKhaiBao: các tên mà nút n tự khai báo. trongHam = true khi đang xét thân hàm chạy luồng
// (khi đó tên lớp / kiểu liệt kê / giao diện cũng tính là khai báo).
func tenKhaiBao(n interface{}, trongHam bool) []string {
	switch x := n.(type) {
	case *Let:
		return []string{x.name}
	case *For:
		return []string{x.v}
	case *ForEach:
		return []string{x.v}
	case *Try:
		if x.v != "" {
			return []string{x.v}
		}
	case *FuncDef:
		if trongHam {
			return append([]string{x.name}, x.params...)
		}
		return x.params
	case *Lambda:
		return x.params
	case *ClassDef:
		return []string{x.name}
	case *EnumDef:
		return []string{x.name}
	case *IfaceDef:
		return []string{x.name}
	case *Import:
		if x.alias != "" {
			return []string{x.alias}
		}
		return []string{"?"} // không biết tên mô-đun đặt ra: an toàn thì coi như có
	case *PatName:
		return []string{x.name}
	}
	return nil
}

// duyetCay: gọi f cho mọi câu lệnh, biểu thức và mẫu trong ss (kể cả hàm lồng bên trong,
// trừ thân lớp / kiểu liệt kê / giao diện). Trả false nếu gặp loại nút không biết.
func duyetCay(ss []Stmt, f func(interface{})) bool {
	ok := true
	var stmt func(s Stmt)
	var expr func(e Expr)
	var pat func(p Pat)
	stmts := func(ss []Stmt) {
		for _, s := range ss {
			stmt(s)
		}
	}
	pat = func(p Pat) {
		if p == nil {
			return
		}
		f(p)
		switch x := p.(type) {
		case *PatWild, *PatLit, *PatRange, *PatName:
		case *PatVariant:
			if x.enumExpr != nil {
				expr(x.enumExpr)
			}
			for _, a := range x.args {
				pat(a)
			}
		default:
			ok = false
		}
	}
	expr = func(e Expr) {
		if e == nil || !ok {
			return
		}
		f(e)
		switch x := e.(type) {
		case *Lit, *Var:
		case *Bin:
			expr(x.l)
			expr(x.r)
		case *Neg:
			expr(x.e)
		case *Not:
			expr(x.e)
		case *And:
			expr(x.l)
			expr(x.r)
		case *Or:
			expr(x.l)
			expr(x.r)
		case *Call:
			expr(x.f)
			for _, a := range x.args {
				expr(a)
			}
		case *Index:
			expr(x.obj)
			expr(x.idx)
		case *Dot:
			expr(x.obj)
		case *ListLit:
			for _, a := range x.items {
				expr(a)
			}
		case *DictLit:
			for i := range x.keys {
				expr(x.keys[i])
				expr(x.vals[i])
			}
		case *Lambda:
			stmts(x.body)
		case *Ternary:
			expr(x.cond)
			expr(x.yes)
			expr(x.no)
		case *Slice:
			expr(x.obj)
			expr(x.lo)
			expr(x.hi)
		case *Coalesce:
			expr(x.l)
			expr(x.r)
		case *Propagate:
			expr(x.e)
		default:
			ok = false
		}
	}
	stmt = func(s Stmt) {
		if s == nil || !ok {
			return
		}
		f(s)
		switch x := s.(type) {
		case *Let:
			expr(x.val)
		case *Assign:
			expr(x.target)
			expr(x.val)
		case *ExprStmt:
			expr(x.e)
		case *If:
			expr(x.cond)
			stmts(x.body)
			stmts(x.els)
		case *While:
			expr(x.cond)
			stmts(x.body)
		case *For:
			expr(x.a)
			expr(x.b)
			expr(x.step)
			stmts(x.body)
		case *ForEach:
			expr(x.it)
			stmts(x.body)
		case *FuncDef:
			stmts(x.body)
		case *Return:
			expr(x.e)
		case *Break, *Continue:
		case *Try:
			stmts(x.body)
			stmts(x.handler)
		case *Import:
			expr(x.path)
		case *TestDef:
			stmts(x.body)
		case *ClassDef, *EnumDef, *IfaceDef:
			// thân lớp không xét: phương thức chạy với đối tượng, không chắc là biến ngoài
		case *Switch:
			expr(x.subj)
			for _, c := range x.cases {
				for _, v := range c.vals {
					expr(v)
				}
				stmts(c.body)
			}
			stmts(x.els)
		case *Match:
			expr(x.subj)
			for _, a := range x.arms {
				for _, p := range a.pats {
					pat(p)
				}
				expr(a.guard)
				stmts(a.body)
			}
			stmts(x.els)
		default:
			ok = false
		}
	}
	stmts(ss)
	return ok
}
