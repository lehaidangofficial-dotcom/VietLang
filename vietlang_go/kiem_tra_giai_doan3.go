package main

// Kiểm tra tĩnh cho giai đoạn 3: giao diện, hàm tổng quát, kiểu phần tử khi thêm vào danh sách.
// Cùng nguyên tắc: chỉ báo khi chắc chắn sai.

import "fmt"

type ktIface struct {
	ten     string
	sigs    map[string]int // tên (chuẩn) -> số tham số
	thuTu   []string
	macDinh map[string]bool
	chaTen  []string
	daDuyet bool
}

type ktLop struct {
	ten     string
	methods map[string]int
	chaTen  string // tên lớp cha nếu viết đúng một tên; "" nếu không có
	coCha   bool
	ifaces  []string
}

func tenPT(s string) string { return canon(s) }

func (k *ktBoKiem) thuThap3(s Stmt, sc *ktPham) {
	switch n := s.(type) {
	case *IfaceDef:
		sc.them(n.name, nil, nil, false)
		if b := sc.bien[n.name]; b != nil && !b.xungDot {
			g := &ktIface{ten: n.name, sigs: map[string]int{}, macDinh: map[string]bool{}}
			for _, sg := range n.sigs {
				g.sigs[tenPT(sg.name)] = len(sg.params)
				g.thuTu = append(g.thuTu, sg.name)
			}
			for _, m := range n.defaults {
				g.macDinh[tenPT(m.name)] = true
			}
			for _, p := range n.parents {
				if v, ok := p.(*Var); ok {
					g.chaTen = append(g.chaTen, v.name)
				}
			}
			b.iface = g
		}
	}
}

func (k *ktBoKiem) ghiLop(n *ClassDef, sc *ktPham) {
	b := sc.bien[n.name]
	if b == nil || b.xungDot || !b.lop {
		return
	}
	l := &ktLop{ten: n.name, methods: map[string]int{}}
	for _, m := range n.methods {
		l.methods[tenPT(m.name)] = len(m.params)
	}
	if n.parent != nil {
		l.coCha = true
		if v, ok := n.parent.(*Var); ok {
			l.chaTen = v.name
		}
	}
	for _, e := range n.ifaces {
		if v, ok := e.(*Var); ok {
			l.ifaces = append(l.ifaces, v.name)
		}
	}
	b.lopInfo = l
}

// ifaceDayDu: giao diện và mọi giao diện cha (nil nếu có cha không biết chắc).
func (k *ktBoKiem) ifaceDayDu(ten string, sc *ktPham, seen map[string]bool) []*ktIface {
	if seen[ten] {
		return nil
	}
	seen[ten] = true
	b := sc.tim(ten)
	if b == nil || b.iface == nil {
		return nil
	}
	out := []*ktIface{b.iface}
	for _, c := range b.iface.chaTen {
		cs := k.ifaceDayDu(c, sc, seen)
		if cs == nil {
			return nil
		}
		out = append(out, cs...)
	}
	return out
}

// timPhuongThuc: số tham số của phương thức 'ten' của lớp (cả lớp cha). ok=false: không chắc.
func (k *ktBoKiem) timPhuongThuc(l *ktLop, ten string, sc *ktPham, seen map[string]bool) (int, bool, bool) {
	if seen[l.ten] {
		return 0, false, false
	}
	seen[l.ten] = true
	if n, ok := l.methods[ten]; ok {
		return n, true, true
	}
	if !l.coCha {
		return 0, false, true
	}
	if l.chaTen == "" {
		return 0, false, false
	}
	b := sc.tim(l.chaTen)
	if b == nil || b.lopInfo == nil {
		return 0, false, false
	}
	return k.timPhuongThuc(b.lopInfo, ten, sc, seen)
}

func (k *ktBoKiem) kiemLopGiaoDien(n *ClassDef, sc *ktPham) {
	b := sc.tim(n.name)
	if b == nil || b.lopInfo == nil {
		return
	}
	for _, ten := range b.lopInfo.ifaces {
		gs := k.ifaceDayDu(ten, sc, map[string]bool{})
		if gs == nil {
			continue
		}
		macDinh := map[string]bool{}
		for _, g := range gs {
			for m := range g.macDinh {
				macDinh[m] = true
			}
		}
		for _, g := range gs {
			for _, ten := range g.thuTu {
				key := tenPT(ten)
				so, co, chac := k.timPhuongThuc(b.lopInfo, key, sc, map[string]bool{})
				if !chac {
					continue
				}
				if !co {
					if !macDinh[key] {
						k.baoLoi(n.line, "Lớp '%s' thực hiện giao diện '%s' nhưng thiếu hàm '%s'", n.name, g.ten, ten)
					}
					continue
				}
				if so != g.sigs[key] {
					k.baoLoi(n.line, "Hàm '%s' của lớp '%s' cần %d tham số như giao diện '%s', nhưng có %d", ten, n.name, g.sigs[key], g.ten, so)
				}
			}
		}
	}
}

func (k *ktBoKiem) kiemEnumGiaoDien(n *EnumDef, sc *ktPham) {
	for _, e := range n.ifaces {
		v, ok := e.(*Var)
		if !ok {
			continue
		}
		gs := k.ifaceDayDu(v.name, sc, map[string]bool{})
		macDinh := map[string]bool{}
		for _, g := range gs {
			for m := range g.macDinh {
				macDinh[m] = true
			}
		}
		co := map[string]int{}
		for _, m := range n.methods {
			co[tenPT(m.name)] = len(m.params)
		}
		for _, g := range gs {
			for _, ten := range g.thuTu {
				key := tenPT(ten)
				so, ok := co[key]
				if !ok && !macDinh[key] {
					k.baoLoi(n.line, "Kiểu liệt kê '%s' thực hiện giao diện '%s' nhưng thiếu hàm '%s'", n.name, g.ten, ten)
				} else if ok && so != g.sigs[key] {
					k.baoLoi(n.line, "Hàm '%s' của kiểu liệt kê '%s' cần %d tham số như giao diện '%s', nhưng có %d", ten, n.name, g.sigs[key], g.ten, so)
				}
			}
		}
	}
}

// coThucHien: lớp 'lop' chắc chắn thực hiện / chắc chắn không thực hiện giao diện 'g'.
// chac=false khi không biết chắc.
func (k *ktBoKiem) coThucHien(lop, g string, sc *ktPham, seen map[string]bool) (co, chac bool) {
	if seen[lop] {
		return false, false
	}
	seen[lop] = true
	b := sc.tim(lop)
	if b == nil {
		return false, false
	}
	if b.enum != nil {
		return false, false
	}
	if b.lopInfo == nil {
		return false, false
	}
	l := b.lopInfo
	if l.ten == g {
		return true, true
	}
	for _, t := range l.ifaces {
		gs := k.ifaceDayDu(t, sc, map[string]bool{})
		if gs == nil {
			return false, false
		}
		for _, x := range gs {
			if x.ten == g {
				return true, true
			}
		}
	}
	if !l.coCha {
		return false, true
	}
	if l.chaTen == "" {
		return false, false
	}
	return k.coThucHien(l.chaTen, g, sc, seen)
}

func (k *ktBoKiem) cauLenh3(s Stmt, sc *ktPham) {
	switch n := s.(type) {
	case *IfaceDef:
		for _, p := range n.parents {
			k.bieuThuc(p, sc)
		}
		for _, m := range n.defaults {
			k.thanHam(m.name, m.params, m.body, m.info, sc, true)
		}
	case *TestDef:
		k.thanHam("kiểm_thử", nil, n.body, n.info, sc, false)
	case *EnumDef:
		for _, e := range n.ifaces {
			k.bieuThuc(e, sc)
		}
		k.kiemEnumGiaoDien(n, sc)
	}
}

// ---------------------------------------------------------------- hàm tổng quát
// chuanSo: số nguyên / số thực đều là 'số' khi gán cho biến kiểu (giống lúc chạy).
func chuanSo(t *Kieu) *Kieu {
	if t == nil {
		return nil
	}
	out := &Kieu{}
	for _, d := range t.alts {
		if laKieuSo(d.ten) && !d.lopObj {
			d = kieuDon{ten: "số"}
		}
		trung := false
		for _, x := range out.alts {
			if x.String() == d.String() {
				trung = true
			}
		}
		if !trung {
			out.alts = append(out.alts, d)
		}
	}
	return out
}

// thongNhat: đặt biến kiểu theo kiểu tĩnh 'st' của đối số. Trả về thông báo lỗi nếu mâu thuẫn.
func thongNhat(kb, st *Kieu, binds []*Kieu, names []string) string {
	if kb == nil || st == nil || len(kb.alts) != 1 {
		return ""
	}
	d := kb.alts[0]
	if d.tv > 0 {
		i := d.tv - 1
		st = chuanSo(st)
		if len(st.alts) > 1 {
			for _, a := range st.alts[1:] {
				if !coTheKhop(&Kieu{alts: []kieuDon{a}}, &Kieu{alts: []kieuDon{st.alts[0]}}) &&
					!coTheKhop(&Kieu{alts: []kieuDon{st.alts[0]}}, &Kieu{alts: []kieuDon{a}}) {
					return fmt.Sprintf("biến kiểu %s không thể vừa là %s vừa là %s", names[i], moTaTinh(&Kieu{alts: []kieuDon{st.alts[0]}}), moTaTinh(&Kieu{alts: []kieuDon{a}}))
				}
			}
			return ""
		}
		if binds[i] == nil {
			binds[i] = st
			return ""
		}
		if !coTheKhop(st, binds[i]) && !coTheKhop(binds[i], st) {
			return fmt.Sprintf("biến kiểu %s không thể vừa là %s vừa là %s", names[i], moTaTinh(binds[i]), moTaTinh(st))
		}
		return ""
	}
	if len(d.con) == 0 || len(st.alts) != 1 {
		return ""
	}
	s := st.alts[0]
	if s.ten != d.ten || len(s.con) != len(d.con) {
		return ""
	}
	for i := range d.con {
		if m := thongNhat(d.con[i], s.con[i], binds, names); m != "" {
			return m
		}
	}
	return ""
}

// thay: thay biến kiểu bằng kiểu đã biết (nil nếu còn biến kiểu chưa biết).
func thay(t *Kieu, binds []*Kieu) *Kieu {
	if t == nil {
		return nil
	}
	if !t.coTV {
		return t
	}
	out := &Kieu{}
	for _, d := range t.alts {
		if d.tv > 0 {
			b := binds[d.tv-1]
			if b == nil {
				return nil
			}
			out.alts = append(out.alts, b.alts...)
			continue
		}
		if len(d.con) > 0 {
			cs := make([]*Kieu, len(d.con))
			for i, c := range d.con {
				if cs[i] = thay(c, binds); cs[i] == nil {
					return nil
				}
			}
			d.con = cs
		}
		out.alts = append(out.alts, d)
	}
	return out
}

// goiHamTQ: gọi hàm tổng quát: kiểm tra các biến kiểu nhất quán và ràng buộc. Trả về kiểu các
// biến kiểu suy được.
func (k *ktBoKiem) goiHamTQ(n *Call, h *ktHam, sc *ktPham, bao bool) []*Kieu {
	info := h.info
	binds := make([]*Kieu, len(info.tparams))
	if len(n.args) != len(h.params) {
		return binds
	}
	for i, a := range n.args {
		t := info.ptypes[i]
		if t == nil || !t.coTV {
			continue
		}
		if m := thongNhat(t, k.suy(a, sc), binds, info.tparams); m != "" {
			if bao {
				k.bao(n.line, "khi gọi hàm '%s': %s", h.ten, m)
			}
			return binds
		}
	}
	if !bao {
		return binds
	}
	for i, bd := range info.tbounds {
		st := binds[i]
		if bd == nil || st == nil {
			continue
		}
		if !coTheKhop(st, bd) {
			k.bao(n.line, "khi gọi hàm '%s': %s là %s, không thỏa ràng buộc %s", h.ten, info.tparams[i], moTaTinh(st), bd)
			continue
		}
		// đối tượng của lớp đã biết: lớp có thực hiện giao diện không?
		if len(st.alts) == 1 && st.alts[0].lopObj && len(bd.alts) == 1 {
			g := bd.alts[0].ten
			if b := sc.tim(g); b != nil && b.iface != nil {
				if co, chac := k.coThucHien(st.alts[0].ten, g, sc, map[string]bool{}); chac && !co {
					k.bao(n.line, "khi gọi hàm '%s': lớp %s không thực hiện giao diện %s (ràng buộc của %s)", h.ten, st.alts[0].ten, g, info.tparams[i])
				}
			}
		}
	}
	return binds
}

// ---------------------------------------------------------------- thêm / chèn vào danh sách có kiểu
func (k *ktBoKiem) themPhanTu(n *Call, sc *ktPham) {
	var ds Expr
	var x Expr
	ten := ""
	switch f := n.f.(type) {
	case *Var:
		if sc.tim(f.name) != nil {
			return
		}
		ten = stripDiacritics(f.name)
		switch {
		case ten == "them" && len(n.args) == 2:
			ds, x = n.args[0], n.args[1]
		case ten == "chen" && len(n.args) == 3:
			ds, x = n.args[0], n.args[2]
		}
	case *Dot:
		ten = stripDiacritics(f.name)
		switch {
		case ten == "them" && len(n.args) == 1:
			ds, x = f.obj, n.args[0]
		case ten == "chen" && len(n.args) == 2:
			ds, x = f.obj, n.args[1]
		}
	}
	v, ok := ds.(*Var)
	if !ok {
		return
	}
	b := sc.tim(v.name)
	if b == nil || b.kieu == nil || len(b.kieu.alts) != 1 || b.kieu.coTV {
		return
	}
	d := b.kieu.alts[0]
	if d.ten != "danh_sách" || len(d.con) != 1 {
		return
	}
	if st := k.suy(x, sc); st != nil && !coTheKhop(st, d.con[0]) {
		k.bao(n.line, "'%s' là danh_sách[%s], không thêm được %s", v.name, d.con[0], moTaTinh(st))
	}
}
