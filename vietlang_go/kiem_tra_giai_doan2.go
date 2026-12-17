package main

// Kiểm tra tĩnh cho giai đoạn 2: hằng, kiểu_liệt_kê, khớp, Kết_quả, dấu ? và ??.
// Cùng nguyên tắc với kiem_tra_kieu.go: chỉ báo lỗi khi chắc chắn sai.

import (
	"fmt"
	"strings"
)

// ktEnum: một kiểu liệt kê đã biết lúc kiểm tra.
type ktEnum struct {
	ten      string
	thuTu    []string       // tên các trường hợp theo thứ tự khai báo
	soDuLieu map[string]int // tên (có dấu và không dấu) -> số dữ liệu
	tenChuan map[string]string
	methods  []MethodDef
}

func (e *ktEnum) tim(ten string) (string, int, bool) {
	c, ok := e.tenChuan[ten]
	if !ok {
		c, ok = e.tenChuan[stripDiacritics(ten)]
	}
	if !ok {
		return "", 0, false
	}
	return c, e.soDuLieu[c], true
}

func moiEnum(ten string) *ktEnum {
	return &ktEnum{ten: ten, soDuLieu: map[string]int{}, tenChuan: map[string]string{}}
}

func (e *ktEnum) them(ten string, so int) {
	e.thuTu = append(e.thuTu, ten)
	e.soDuLieu[ten] = so
	e.tenChuan[ten] = ten
	e.tenChuan[stripDiacritics(ten)] = ten
}

var ktKetQua = func() *ktEnum {
	e := moiEnum("Kết_quả")
	e.them("thành_công", 1)
	e.them("thất_bại", 1)
	return e
}()

type ktHang struct {
	ten  string
	dong int
	sc   *ktPham
}

func (sc *ktPham) timPham(name string) (*ktBien, *ktPham) {
	for s := sc; s != nil; s = s.cha {
		if b, ok := s.bien[name]; ok {
			if b.xungDot {
				return nil, nil
			}
			return b, s
		}
	}
	return nil, nil
}

// enumCuaTen: kiểu liệt kê mà tên 'ten' chắc chắn chỉ tới (nil nếu không chắc).
func (k *ktBoKiem) enumCuaTen(ten string, sc *ktPham) *ktEnum {
	b := sc.tim(ten)
	if b == nil {
		if ten == "Kết_quả" || ten == "Ket_qua" {
			return ktKetQua
		}
		return nil
	}
	return b.enum
}

// enumCuaKieu: kiểu tĩnh là một kiểu liệt kê đã biết.
func (k *ktBoKiem) enumCuaKieu(t *Kieu, sc *ktPham) *ktEnum {
	if t == nil || len(t.alts) != 1 {
		return nil
	}
	d := t.alts[0]
	if d.ten == "Kết_quả" {
		return ktKetQua
	}
	if laTenCoSan(d.ten) {
		return nil
	}
	return k.enumCuaTen(d.ten, sc)
}

func (k *ktBoKiem) laBuiltinKQ(ten string, sc *ktPham) bool {
	if sc.tim(ten) != nil {
		return false
	}
	switch stripDiacritics(ten) {
	case "thanh_cong", "that_bai":
		return true
	}
	return false
}

// ---------------------------------------------------------------- thu thập tên
func (k *ktBoKiem) thuThap2(s Stmt, sc *ktPham) {
	switch n := s.(type) {
	case *EnumDef:
		sc.them(n.name, nil, nil, false)
		if b := sc.bien[n.name]; b != nil && !b.xungDot {
			e := moiEnum(n.name)
			for _, v := range n.variants {
				e.them(v.name, len(v.fields))
			}
			e.methods = n.methods
			b.enum = e
		}
	case *Match:
		for _, a := range n.arms {
			for _, p := range a.pats {
				k.thuThapMau(p, sc)
			}
			k.thuThap(a.body, sc)
		}
		k.thuThap(n.els, sc)
	}
}

func (k *ktBoKiem) thuThapMau(p Pat, sc *ktPham) {
	switch x := p.(type) {
	case *PatName:
		if sc.bien[x.name] == nil && sc.tim(x.name) == nil {
			sc.them(x.name, nil, nil, false)
		}
	case *PatVariant:
		for _, a := range x.args {
			k.thuThapMau(a, sc)
		}
	}
}

// ---------------------------------------------------------------- câu lệnh
func (k *ktBoKiem) timHang(ten string, sc *ktPham) *ktHang {
	_, owner := sc.timPham(ten)
	if owner == nil {
		return nil
	}
	for i := len(k.hangs) - 1; i >= 0; i-- {
		if h := &k.hangs[i]; h.ten == ten && h.sc == owner {
			return h
		}
	}
	return nil
}

func (k *ktBoKiem) khaiBao2(n *Let, sc *ktPham) {
	for i := len(k.hangs) - 1; i >= 0; i-- {
		if h := k.hangs[i]; h.ten == n.name && h.sc == sc && h.dong != n.line {
			k.baoLoi(n.line, "'%s' là hằng (khai báo ở dòng %d), không khai báo lại được", n.name, h.dong)
			return
		}
	}
	if n.hang {
		k.hangs = append(k.hangs, ktHang{n.name, n.line, sc})
	}
}

func (k *ktBoKiem) bienLap(ten string, line int, sc *ktPham) {
	for i := len(k.hangs) - 1; i >= 0; i-- {
		if h := k.hangs[i]; h.ten == ten && h.sc == sc {
			k.baoLoi(line, "'%s' là hằng (khai báo ở dòng %d), không dùng làm biến lặp được", ten, h.dong)
			return
		}
	}
}

func (k *ktBoKiem) cauLenh2(s Stmt, sc *ktPham) {
	switch n := s.(type) {
	case *EnumDef:
		b := sc.tim(n.name)
		for _, m := range n.methods {
			psc := k.phamHam(sc, m.params, m.info, true)
			if b != nil && b.enum != nil {
				for _, ten := range []string{"này", "nay"} {
					psc.bien[ten].kieu = &Kieu{alts: []kieuDon{{ten: n.name, lopObj: true}}}
				}
			}
			k.thuThap(m.body, psc)
			saved := k.hamHT
			k.hamHT = &ktHam{m.name, m.params, m.info}
			k.cauLenh(m.body, psc)
			k.hamHT = saved
		}
	case *Match:
		k.khop(n, sc)
	}
}

func (k *ktBoKiem) khop(n *Match, sc *ktPham) {
	k.bieuThuc(n.subj, sc)
	e := k.enumCuaKieu(k.suy(n.subj, sc), sc)
	if e == nil {
		// đoán từ mẫu có ghi tên kiểu: Hình.Tròn(r)
		for _, a := range n.arms {
			for _, p := range a.pats {
				if v, ok := p.(*PatVariant); ok && v.enumExpr != nil {
					if x, ok := v.enumExpr.(*Var); ok {
						if ee := k.enumCuaTen(x.name, sc); ee != nil {
							e = ee
						}
					}
				}
			}
		}
	}
	vetCan := n.hasEl
	daXet := map[string]bool{}
	for _, a := range n.arms {
		for _, p := range a.pats {
			ten, het := k.mau(p, e, sc)
			if a.guard != nil {
				continue
			}
			if het {
				vetCan = true
			} else if ten != "" {
				daXet[ten] = true
			}
		}
		k.bieuThuc(a.guard, sc)
		mark := len(k.hangs)
		k.cauLenh(a.body, sc)
		k.hangs = k.hangs[:mark]
	}
	mark := len(k.hangs)
	k.cauLenh(n.els, sc)
	k.hangs = k.hangs[:mark]
	if e != nil && !vetCan {
		var thieu []string
		for _, v := range e.thuTu {
			if !daXet[v] {
				thieu = append(thieu, v)
			}
		}
		if len(thieu) > 0 {
			k.baoLoi(n.line, "'khớp' chưa xét hết các trường hợp của %s, còn thiếu: %s (thêm các trường hợp đó hoặc 'khác')", e.ten, strings.Join(thieu, ", "))
		}
	}
}

// mau: kiểm tra một mẫu. Trả về tên trường hợp nó phủ hết (nếu có) và het=true nếu mẫu
// nhận mọi giá trị (_ hoặc một tên mới).
func (k *ktBoKiem) mau(p Pat, e *ktEnum, sc *ktPham) (string, bool) {
	switch x := p.(type) {
	case *PatWild:
		return "", true
	case *PatName:
		if e != nil {
			if c, _, ok := e.tim(x.name); ok {
				return c, false
			}
		}
		return "", true
	case *PatVariant:
		ee := e
		if x.enumExpr != nil {
			v, ok := x.enumExpr.(*Var)
			if !ok {
				return "", false
			}
			ee = k.enumCuaTen(v.name, sc)
			if ee == nil {
				return "", false
			}
			if e != nil && ee != e {
				k.baoLoi(x.line, "mẫu %s.%s không cùng kiểu với giá trị đang khớp (%s)", v.name, x.name, e.ten)
				return "", false
			}
		}
		if ee == nil {
			return "", false
		}
		c, so, ok := ee.tim(x.name)
		if !ok {
			k.baoLoi(x.line, "kiểu liệt kê '%s' không có trường hợp '%s' (có: %s)", ee.ten, x.name, strings.Join(ee.thuTu, ", "))
			return "", false
		}
		if x.hasArgs && len(x.args) != so {
			k.baoLoi(x.line, "trường hợp %s.%s có %d dữ liệu nhưng mẫu ghi %d", ee.ten, c, so, len(x.args))
			return "", false
		}
		phu := true
		for _, a := range x.args {
			switch y := a.(type) {
			case *PatWild:
			case *PatName:
				_ = y
			case *PatVariant:
				k.mau(y, nil, sc)
				phu = false
			default:
				phu = false
			}
		}
		if phu {
			return c, false
		}
	}
	return "", false
}

// ---------------------------------------------------------------- biểu thức
func (k *ktBoKiem) bieuThuc2(e Expr, sc *ktPham) {
	switch n := e.(type) {
	case *Coalesce:
		k.bieuThuc(n.l, sc)
		k.bieuThuc(n.r, sc)
	case *Propagate:
		k.bieuThuc(n.e, sc)
		if h := k.hamHT; h != nil && h.info != nil && h.info.ret != nil {
			if t := k.suy(n.e, sc); t != nil && len(t.alts) == 1 && t.alts[0].ten == "Kết_quả" &&
				!coTheKhop(don("Kết_quả"), h.info.ret) {
				k.baoLoi(n.line, "dấu ? có thể trả về thất_bại nhưng hàm '%s' khai báo trả về %s", h.ten, h.info.ret)
			}
		}
	}
}

// dotEnum: Hình.Tròn với Hình là kiểu liệt kê -> kiểm tra trường hợp có thật.
func (k *ktBoKiem) dotEnum(n *Dot, sc *ktPham, bao bool) (*ktEnum, string, int, bool) {
	v, ok := n.obj.(*Var)
	if !ok {
		return nil, "", 0, false
	}
	e := k.enumCuaTen(v.name, sc)
	if e == nil || e == ktKetQua {
		return nil, "", 0, false
	}
	c, so, ok := e.tim(n.name)
	if ok {
		return e, c, so, true
	}
	for _, m := range e.methods {
		if m.name == n.name {
			return nil, "", 0, false
		}
	}
	if bao {
		k.baoLoi(n.line, "kiểu liệt kê '%s' không có trường hợp '%s' (có: %s)", e.ten, n.name, strings.Join(e.thuTu, ", "))
	}
	return nil, "", 0, false
}

func (k *ktBoKiem) goiEnum(n *Call, sc *ktPham) {
	d, ok := n.f.(*Dot)
	if !ok {
		return
	}
	e, c, so, ok := k.dotEnum(d, sc, false)
	if !ok {
		return
	}
	if so == 0 {
		k.baoLoi(n.line, "%s.%s không có dữ liệu, viết %s.%s (không có ngoặc)", e.ten, c, e.ten, c)
	} else if len(n.args) != so {
		k.baoLoi(n.line, "%s.%s cần %d dữ liệu nhưng được truyền %d", e.ten, c, so, len(n.args))
	}
}

// ---------------------------------------------------------------- suy kiểu
func (k *ktBoKiem) suy2(e Expr, sc *ktPham) *Kieu {
	switch n := e.(type) {
	case *Propagate:
		t := k.suy(n.e, sc)
		if t != nil && len(t.alts) == 1 && t.alts[0].ten == "Kết_quả" && len(t.alts[0].con) == 2 {
			return t.alts[0].con[0]
		}
	case *Coalesce:
		l, r := k.suy(n.l, sc), k.suy(n.r, sc)
		if l == nil || r == nil {
			return nil
		}
		var out []kieuDon
		for _, a := range l.alts {
			switch {
			case a.ten == "rỗng":
			case a.ten == "Kết_quả" && len(a.con) == 2:
				out = append(out, a.con[0].alts...)
			case a.ten == "Kết_quả":
				return nil
			default:
				out = append(out, a)
			}
		}
		return &Kieu{alts: append(out, r.alts...)}
	case *Dot:
		if e, _, so, ok := k.dotEnum(n, sc, false); ok && so == 0 {
			return &Kieu{alts: []kieuDon{{ten: e.ten, lopObj: true}}}
		}
	case *Call:
		if v, ok := n.f.(*Var); ok && k.laBuiltinKQ(v.name, sc) {
			return don("Kết_quả")
		}
		if d, ok := n.f.(*Dot); ok {
			if e, _, so, ok := k.dotEnum(d, sc, false); ok && so > 0 {
				return &Kieu{alts: []kieuDon{{ten: e.ten, lopObj: true}}}
			}
		}
	}
	return nil
}

// baoLoi: lỗi tìm thấy trước khi chạy nhưng không phải lỗi kiểu (hằng, khớp, kiểu liệt kê).
func (k *ktBoKiem) baoLoi(line int, format string, a ...interface{}) {
	if len(k.loi) < maxLoiKieu {
		k.loi = append(k.loi, &VietError{Msg: fmt.Sprintf(format, a...), Line: line})
	}
}
