package main

// Bộ kiểm tra kiểu tĩnh: chạy ngay sau khi phân tích cú pháp, TRƯỚC khi chạy chương trình.
//
// Nguyên tắc: chỉ báo lỗi khi CHẮC CHẮN sai (giống trình biên dịch Rust báo lỗi trước khi chạy),
// và chỉ ở chỗ có khai báo kiểu. Mã không khai báo kiểu không bao giờ bị báo lỗi ở đây,
// nên mọi chương trình cũ chạy y như trước.
//
// Ngoài ra bộ kiểm tra gắn kiểu của biến vào câu lệnh gán (Assign.kieu) để lúc chạy
// kiểm tra được 'x = ...' cho biến đã khai báo 'đặt x: số = ...'.

import "fmt"

const maxLoiKieu = 50

type ktBien struct {
	kieu    *Kieu
	xungDot bool    // khai báo nhiều lần với kiểu khác nhau: không kiểm tra
	ham     *ktHam  // khai báo bằng 'hàm tên(...)' (chỉ khi khai báo đúng một lần)
	enum    *ktEnum // khai báo bằng 'kiểu_liệt_kê' (chỉ khi khai báo đúng một lần)
	lop     bool    // khai báo bằng 'lớp'
	daCo    bool
	iface   *ktIface // khai báo bằng 'giao_diện' (chỉ khi khai báo đúng một lần)
	lopInfo *ktLop   // các hàm của lớp (chỉ khi khai báo đúng một lần)
}

type ktHam struct {
	ten    string
	params []string
	info   *FnInfo
}

type ktPham struct {
	bien map[string]*ktBien
	cha  *ktPham
}

type ktBoKiem struct {
	loi   []*VietError
	hamHT *ktHam   // hàm đang kiểm tra (để kiểm tra 'trả về')
	hangs []ktHang // các hằng đã khai báo, theo khối lệnh đang duyệt
}

// kiemTraKieu: trả về các lỗi kiểu (rỗng nếu không có).
func kiemTraKieu(prog []Stmt) []*VietError {
	k := &ktBoKiem{}
	sc := &ktPham{bien: map[string]*ktBien{}}
	k.thuThap(prog, sc)
	k.cauLenh(prog, sc)
	k.loi = append(k.loi, kiemTraLuongRieng(prog, maxLoiKieu-len(k.loi))...)
	return k.loi
}

func (k *ktBoKiem) bao(line int, format string, a ...interface{}) {
	if len(k.loi) < maxLoiKieu {
		k.loi = append(k.loi, &VietError{Msg: "Sai kiểu: " + fmt.Sprintf(format, a...), Line: line})
	}
}

// ---------------------------------------------------------------- Phạm vi biến
func (sc *ktPham) them(name string, kieu *Kieu, ham *ktHam, lop bool) {
	if name == "" {
		return
	}
	b := sc.bien[name]
	if b == nil {
		sc.bien[name] = &ktBien{kieu: kieu, ham: ham, lop: lop, daCo: true}
		return
	}
	if !cungKieu(b.kieu, kieu) || b.lop != lop || (b.ham != nil) != (ham != nil) {
		b.xungDot = true
		b.kieu = nil
	}
	b.ham = nil // khai báo lại: không chắc là hàm nào
	b.enum = nil
	b.iface = nil
	b.lopInfo = nil
	if !lop {
		b.lop = false
	}
}

func (sc *ktPham) tim(name string) *ktBien {
	for s := sc; s != nil; s = s.cha {
		if b, ok := s.bien[name]; ok {
			if b.xungDot {
				return nil
			}
			return b
		}
	}
	return nil
}

// thuThap: ghi lại mọi tên được khai báo trong phạm vi (không đi vào thân hàm / lớp con).
func (k *ktBoKiem) thuThap(ss []Stmt, sc *ktPham) {
	for _, s := range ss {
		switch n := s.(type) {
		case *Let:
			sc.them(n.name, n.kieu, nil, false)
		case *FuncDef:
			sc.them(n.name, nil, &ktHam{n.name, n.params, n.info}, false)
		case *ClassDef:
			daCo := sc.bien[n.name] != nil
			sc.them(n.name, nil, nil, true)
			if !daCo {
				k.ghiLop(n, sc)
			}
		case *For:
			sc.them(n.v, nil, nil, false)
			k.thuThap(n.body, sc)
		case *ForEach:
			sc.them(n.v, nil, nil, false)
			k.thuThap(n.body, sc)
		case *Try:
			k.thuThap(n.body, sc)
			sc.them(n.v, nil, nil, false)
			k.thuThap(n.handler, sc)
		case *If:
			k.thuThap(n.body, sc)
			k.thuThap(n.els, sc)
		case *While:
			k.thuThap(n.body, sc)
		case *Switch:
			for _, c := range n.cases {
				k.thuThap(c.body, sc)
			}
			k.thuThap(n.els, sc)
		case *Import:
			name := n.alias
			if name == "" {
				if l, ok := n.path.(*Lit); ok {
					if p, ok := l.val.(string); ok {
						name = baseNoExt(p)
					}
				}
			}
			sc.them(name, nil, nil, false)
		default:
			k.thuThap2(s, sc)
			k.thuThap3(s, sc)
		}
	}
}

func (k *ktBoKiem) phamHam(cha *ktPham, params []string, info *FnInfo, laPhuongThuc bool) *ktPham {
	sc := &ktPham{bien: map[string]*ktBien{}, cha: cha}
	if laPhuongThuc {
		for _, n := range []string{"này", "nay", "cha"} {
			sc.them(n, nil, nil, false)
		}
	}
	for i, p := range params {
		var t *Kieu
		if info != nil && i < len(info.ptypes) {
			t = info.ptypes[i]
		}
		sc.them(p, t, nil, false)
	}
	return sc
}

func (k *ktBoKiem) thanHam(ten string, params []string, body []Stmt, info *FnInfo, cha *ktPham, laPhuongThuc bool) {
	sc := k.phamHam(cha, params, info, laPhuongThuc)
	k.thuThap(body, sc)
	saved := k.hamHT
	k.hamHT = &ktHam{ten, params, info}
	k.cauLenh(body, sc)
	k.hamHT = saved
}

// ---------------------------------------------------------------- Duyệt câu lệnh
func (k *ktBoKiem) cauLenh(ss []Stmt, sc *ktPham) {
	mark := len(k.hangs)
	defer func() { k.hangs = k.hangs[:mark] }()
	for _, s := range ss {
		switch n := s.(type) {
		case *Let:
			k.bieuThuc(n.val, sc)
			k.khaiBao2(n, sc)
			if n.kieu != nil && n.val != nil {
				if st := k.suy(n.val, sc); st != nil && !coTheKhop(st, n.kieu) {
					k.bao(n.line, "biến '%s' khai báo kiểu %s nhưng được gán %s", n.name, n.kieu, moTaTinh(st))
				}
			}
		case *Assign:
			k.gan(n, sc)
		case *ExprStmt:
			k.bieuThuc(n.e, sc)
		case *If:
			k.bieuThuc(n.cond, sc)
			k.cauLenh(n.body, sc)
			k.cauLenh(n.els, sc)
		case *While:
			k.bieuThuc(n.cond, sc)
			k.cauLenh(n.body, sc)
		case *For:
			k.bienLap(n.v, n.line, sc)
			k.bieuThuc(n.a, sc)
			k.bieuThuc(n.b, sc)
			k.bieuThuc(n.step, sc)
			k.cauLenh(n.body, sc)
		case *ForEach:
			k.bienLap(n.v, n.line, sc)
			k.bieuThuc(n.it, sc)
			k.cauLenh(n.body, sc)
		case *Try:
			k.cauLenh(n.body, sc)
			k.cauLenh(n.handler, sc)
		case *Switch:
			k.bieuThuc(n.subj, sc)
			for _, c := range n.cases {
				for _, v := range c.vals {
					k.bieuThuc(v, sc)
				}
				k.cauLenh(c.body, sc)
			}
			k.cauLenh(n.els, sc)
		case *Return:
			k.bieuThuc(n.e, sc)
			if h := k.hamHT; h != nil && h.info != nil && h.info.ret != nil {
				st := &Kieu{alts: []kieuDon{{ten: "rỗng"}}}
				if n.e != nil {
					st = k.suy(n.e, sc)
				}
				if st != nil && !coTheKhop(st, h.info.ret) {
					k.bao(n.line, "hàm '%s' phải trả về kiểu %s nhưng trả về %s", h.ten, h.info.ret, moTaTinh(st))
				}
			}
		case *FuncDef:
			k.thanHam(n.name, n.params, n.body, n.info, sc, false)
		case *ClassDef:
			k.bieuThuc(n.parent, sc)
			for _, f := range n.fields {
				k.bieuThuc(f.val, sc)
				if f.kieu != nil && f.val != nil {
					if st := k.suy(f.val, sc); st != nil && !coTheKhop(st, f.kieu) {
						k.bao(f.line, "thuộc tính '%s' khai báo kiểu %s nhưng được gán %s", f.name, f.kieu, moTaTinh(st))
					}
				}
			}
			for _, m := range n.methods {
				k.thanHam(m.name, m.params, m.body, m.info, sc, true)
			}
			for _, e := range n.ifaces {
				k.bieuThuc(e, sc)
			}
			k.kiemLopGiaoDien(n, sc)
		case *Import:
			k.bieuThuc(n.path, sc)
		default:
			k.cauLenh2(s, sc)
			k.cauLenh3(s, sc)
		}
	}
}

func (k *ktBoKiem) gan(n *Assign, sc *ktPham) {
	k.bieuThuc(n.val, sc)
	switch t := n.target.(type) {
	case *Var:
		if h := k.timHang(t.name, sc); h != nil {
			k.baoLoi(n.line, "'%s' là hằng (khai báo ở dòng %d), không gán lại được", t.name, h.dong)
		}
		b := sc.tim(t.name)
		if b == nil || b.kieu == nil {
			return
		}
		n.kieu = b.kieu
		if st := k.suy(n.val, sc); st != nil && !coTheKhop(st, b.kieu) {
			k.bao(n.line, "biến '%s' có kiểu %s, không gán được %s", t.name, b.kieu, moTaTinh(st))
		}
	case *Index:
		k.bieuThuc(t.obj, sc)
		k.bieuThuc(t.idx, sc)
		v, ok := t.obj.(*Var)
		if !ok {
			return
		}
		b := sc.tim(v.name)
		if b == nil || b.kieu == nil || len(b.kieu.alts) != 1 {
			return
		}
		d := b.kieu.alts[0]
		var tp *Kieu
		switch {
		case d.ten == "danh_sách" && len(d.con) == 1:
			tp = d.con[0]
		case d.ten == "từ_điển" && len(d.con) == 2:
			tp = d.con[1]
			n.kieuKhoa = d.con[0]
			if st := k.suy(t.idx, sc); st != nil && !coTheKhop(st, d.con[0]) {
				k.bao(n.line, "khóa của '%s' cần kiểu %s nhưng nhận %s", v.name, d.con[0], moTaTinh(st))
			}
		default:
			return
		}
		n.kieu = tp
		if st := k.suy(n.val, sc); st != nil && !coTheKhop(st, tp) {
			k.bao(n.line, "phần tử của '%s' cần kiểu %s nhưng được gán %s", v.name, tp, moTaTinh(st))
		}
	case *Dot:
		k.bieuThuc(t.obj, sc)
	}
}

// ---------------------------------------------------------------- Duyệt biểu thức
func (k *ktBoKiem) bieuThuc(e Expr, sc *ktPham) {
	switch n := e.(type) {
	case nil, *Lit, *Var:
	case *Bin:
		k.bieuThuc(n.l, sc)
		k.bieuThuc(n.r, sc)
	case *Neg:
		k.bieuThuc(n.e, sc)
	case *Not:
		k.bieuThuc(n.e, sc)
	case *And:
		k.bieuThuc(n.l, sc)
		k.bieuThuc(n.r, sc)
	case *Or:
		k.bieuThuc(n.l, sc)
		k.bieuThuc(n.r, sc)
	case *Index:
		k.bieuThuc(n.obj, sc)
		k.bieuThuc(n.idx, sc)
	case *Dot:
		k.bieuThuc(n.obj, sc)
		k.dotEnum(n, sc, true)
	case *ListLit:
		for _, x := range n.items {
			k.bieuThuc(x, sc)
		}
	case *DictLit:
		for i := range n.keys {
			k.bieuThuc(n.keys[i], sc)
			k.bieuThuc(n.vals[i], sc)
		}
	case *Ternary:
		k.bieuThuc(n.cond, sc)
		k.bieuThuc(n.yes, sc)
		k.bieuThuc(n.no, sc)
	case *Slice:
		k.bieuThuc(n.obj, sc)
		k.bieuThuc(n.lo, sc)
		k.bieuThuc(n.hi, sc)
	case *Lambda:
		k.thanHam("(vô danh)", n.params, n.body, n.info, sc, false)
	case *Call:
		k.bieuThuc(n.f, sc)
		for _, a := range n.args {
			k.bieuThuc(a, sc)
		}
		k.goiHam(n, sc)
		k.goiEnum(n, sc)
		k.themPhanTu(n, sc)
	default:
		k.bieuThuc2(e, sc)
	}
}

// goiHam: gọi một hàm có khai báo kiểu -> kiểm tra số tham số và kiểu từng tham số.
func (k *ktBoKiem) goiHam(n *Call, sc *ktPham) {
	v, ok := n.f.(*Var)
	if !ok {
		return
	}
	b := sc.tim(v.name)
	if b == nil || b.ham == nil || b.ham.info == nil || !b.ham.info.typed {
		return
	}
	h := b.ham
	if len(n.args) != len(h.params) {
		k.bao(n.line, "hàm '%s' cần %d tham số nhưng được truyền %d", h.ten, len(h.params), len(n.args))
		return
	}
	for i, a := range n.args {
		t := h.info.ptypes[i]
		if t == nil {
			continue
		}
		if st := k.suy(a, sc); st != nil && !coTheKhop(st, t) {
			k.bao(n.line, "tham số '%s' của hàm '%s' cần kiểu %s nhưng nhận %s", h.params[i], h.ten, t, moTaTinh(st))
		}
	}
	if len(h.info.tparams) > 0 {
		k.goiHamTQ(n, h, sc, true)
	}
}

// ---------------------------------------------------------------- Suy kiểu tĩnh
// suy: kiểu chắc chắn của biểu thức, hoặc nil nếu không biết.
// Riêng ở đây, "thực" nghĩa là số thực (có phần thập phân), "nguyên" là số nguyên,
// "số" là số chưa rõ nguyên hay thực.
func don(ten string) *Kieu { return &Kieu{alts: []kieuDon{{ten: ten}}} }

func (k *ktBoKiem) suy(e Expr, sc *ktPham) *Kieu {
	switch n := e.(type) {
	case *Lit:
		switch n.val.(type) {
		case nil:
			return don("rỗng")
		case bool:
			return don("logic")
		case string:
			return don("chuỗi")
		case int64:
			return don("nguyên")
		case float64:
			return don("thực")
		}
		if _, ok := n.val.(interface{ Sign() int }); ok { // số nguyên lớn
			return don("nguyên")
		}
		return nil
	case *ListLit:
		d := kieuDon{ten: "danh_sách"}
		if pt := k.hop(n.items, sc); pt != nil {
			d.con = []*Kieu{pt}
		}
		return &Kieu{alts: []kieuDon{d}}
	case *DictLit:
		d := kieuDon{ten: "từ_điển"}
		kk, vv := k.hop(n.keys, sc), k.hop(n.vals, sc)
		if kk != nil && vv != nil {
			d.con = []*Kieu{kk, vv}
		}
		return &Kieu{alts: []kieuDon{d}}
	case *Lambda:
		return don("hàm")
	case *Var:
		b := sc.tim(n.name)
		switch {
		case b == nil:
			return nil
		case b.ham != nil:
			return don("hàm")
		case b.lop:
			return don("lớp")
		}
		return tuKhaiBao(b.kieu)
	case *Call:
		v, ok := n.f.(*Var)
		if !ok {
			return k.suy2(e, sc)
		}
		b := sc.tim(v.name)
		switch {
		case b == nil:
			return k.suy2(e, sc)
		case b.ham != nil && b.ham.info != nil:
			if r := b.ham.info.ret; r != nil && r.coTV {
				return tuKhaiBao(thay(r, k.goiHamTQ(n, b.ham, sc, false)))
			}
			return tuKhaiBao(b.ham.info.ret)
		case b.lop:
			return &Kieu{alts: []kieuDon{{ten: v.name, lopObj: true}}}
		}
		return nil
	case *Not:
		return don("logic")
	case *Neg:
		if t := k.suy(n.e, sc); t != nil && len(t.alts) == 1 && laKieuSo(t.alts[0].ten) {
			return t
		}
		return nil
	case *Ternary:
		a, b := k.suy(n.yes, sc), k.suy(n.no, sc)
		if a == nil || b == nil {
			return nil
		}
		return &Kieu{alts: append(append([]kieuDon{}, a.alts...), b.alts...)}
	case *Bin:
		switch n.op {
		case opEq, opNe, opLt, opGt, opLe, opGe, opIn:
			return don("logic")
		}
		l, r := k.suy(n.l, sc), k.suy(n.r, sc)
		if l == nil || r == nil || len(l.alts) != 1 || len(r.alts) != 1 {
			return nil
		}
		a, b := l.alts[0].ten, r.alts[0].ten
		if n.op == opAdd && (a == "chuỗi" || b == "chuỗi") {
			return don("chuỗi")
		}
		if laKieuSo(a) && laKieuSo(b) {
			switch {
			case a == "nguyên" && b == "nguyên" && (n.op == opAdd || n.op == opSub || n.op == opMul || n.op == opMod || n.op == opFloorDiv):
				return don("nguyên")
			case (a == "thực" || b == "thực") && n.op != opFloorDiv:
				return don("thực")
			}
			return don("số")
		}
	default:
		return k.suy2(e, sc)
	}
	return nil
}

// tuKhaiBao: kiểu khai báo -> kiểu tĩnh. Khai báo 'thực' nhận cả số nguyên, nên giá trị của nó
// chỉ biết là "số".
func tuKhaiBao(k *Kieu) *Kieu {
	if k == nil {
		return nil
	}
	out := &Kieu{alts: make([]kieuDon, len(k.alts))}
	for i, d := range k.alts {
		if d.ten == "thực" {
			d.ten = "số"
		}
		if len(d.con) > 0 {
			cs := make([]*Kieu, len(d.con))
			for j, c := range d.con {
				cs[j] = tuKhaiBao(c)
			}
			d.con = cs
		}
		out.alts[i] = d
	}
	return out
}

// hop: kiểu chung của các phần tử (nil nếu danh sách rỗng hoặc có phần tử không rõ kiểu).
func (k *ktBoKiem) hop(es []Expr, sc *ktPham) *Kieu {
	if len(es) == 0 {
		return nil
	}
	out := &Kieu{}
	for _, e := range es {
		t := k.suy(e, sc)
		if t == nil {
			return nil
		}
		for _, a := range t.alts {
			trung := false
			for _, b := range out.alts {
				if a.String() == b.String() {
					trung = true
				}
			}
			if !trung {
				out.alts = append(out.alts, a)
			}
		}
	}
	return out
}

func moTaTinh(t *Kieu) string {
	if len(t.alts) == 1 && !t.alts[0].lopObj {
		switch t.alts[0].ten {
		case "thực":
			return "số thực"
		case "nguyên":
			return "số nguyên"
		}
	}
	return t.String()
}

// coTheKhop: false khi CHẮC CHẮN không giá trị nào có kiểu tĩnh st khớp kiểu khai báo kb.
func coTheKhop(st, kb *Kieu) bool {
	for _, s := range st.alts {
		for _, d := range kb.alts {
			if coTheKhopDon(s, d) {
				return true
			}
		}
	}
	return false
}

func coTheKhopDon(s, d kieuDon) bool {
	if d.tv > 0 || s.tv > 0 {
		// biến kiểu của hàm tổng quát: kiểm tra riêng khi gọi hàm (goiHamTQ)
		return true
	}
	if d.ten == "bất_kỳ" || (s.ten == "bất_kỳ" && !s.lopObj) {
		return true
	}
	if s.lopObj {
		return d.ten == "đối_tượng" || !laTenCoSan(d.ten)
	}
	if !laTenCoSan(s.ten) {
		// kiểu khai báo là tên lớp / loại mở rộng: không đoán
		return true
	}
	if laKieuSo(s.ten) && laKieuSo(d.ten) {
		return !(d.ten == "nguyên" && s.ten == "thực")
	}
	if !laTenCoSan(d.ten) {
		// cần đối tượng của một lớp (hoặc kênh, luồng...) mà giá trị là số, chuỗi, danh sách...
		return false
	}
	if s.ten != d.ten {
		return false
	}
	// so kiểu phần tử: mọi kiểu phần tử có thể có đều phải khớp được
	for i := 0; i < len(s.con) && i < len(d.con); i++ {
		for _, a := range s.con[i].alts {
			if !coTheKhop(&Kieu{alts: []kieuDon{a}}, d.con[i]) {
				return false
			}
		}
	}
	return true
}
