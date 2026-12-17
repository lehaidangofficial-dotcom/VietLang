package main

// Kiểu dữ liệu khai báo (tùy chọn), mới từ 1.4:
//
//	đặt tuổi: nguyên = 20
//	hàm cộng(a: số, b: số): số ... hết
//	đặt ds: danh_sách[chuỗi] = []
//	đặt tên: chuỗi? = rỗng        (dấu ? : được phép rỗng)
//	đặt x: số | chuỗi = 5           (một trong nhiều kiểu)
//
// Mã không khai báo kiểu chạy y như cũ. Chỗ nào có khai báo thì:
//   - trước khi chạy: bộ kiểm tra tĩnh (kiem_tra_kieu.go) báo các chỗ chắc chắn sai kiểu;
//   - lúc chạy: mỗi lần gán / truyền tham số / trả về đều được kiểm tra (file này).

import (
	"fmt"
	"math/big"
	"strings"
)

// Kieu: một kiểu khai báo, gồm một hoặc nhiều lựa chọn (số | chuỗi).
type Kieu struct {
	alts []kieuDon
	coTV bool // có chứa biến kiểu (T của hàm tổng quát) ở đâu đó bên trong
}

// kieuDon: một lựa chọn: tên kiểu và các kiểu con (danh_sách[số], từ_điển[chuỗi, số]).
type kieuDon struct {
	ten    string
	con    []*Kieu
	lopObj bool // chỉ dùng trong kiểm tra tĩnh: đối tượng của lớp có tên 'ten'
	tv     int  // >0: biến kiểu thứ tv của hàm tổng quát (hàm f[T, U](...)); ten là tên của nó
}

// Tên kiểu có sẵn. Khóa là tên chuẩn (có dấu); viết không dấu cũng được.
var tenKieuCoSan = []string{"số", "nguyên", "thực", "chuỗi", "logic", "rỗng", "danh_sách", "từ_điển",
	"hàm", "đối_tượng", "lớp", "mô_đun", "mảng_số", "bất_kỳ", "Kết_quả"}

var tenKieuChuan = map[string]string{}

func init() {
	for _, k := range tenKieuCoSan {
		tenKieuChuan[k] = k
		tenKieuChuan[stripDiacritics(k)] = k
	}
}

func chuanTenKieu(s string) string {
	if c, ok := tenKieuChuan[s]; ok {
		return c
	}
	return s
}

func laTenCoSan(s string) bool {
	_, ok := tenKieuChuan[s]
	return ok
}

func laKieuSo(s string) bool { return s == "số" || s == "nguyên" || s == "thực" }

func (k *Kieu) String() string {
	if k == nil {
		return "?"
	}
	// T? khi có đúng một lựa chọn khác rỗng
	if len(k.alts) == 2 {
		for i, d := range k.alts {
			if d.ten == "rỗng" && k.alts[1-i].ten != "rỗng" {
				return k.alts[1-i].String() + "?"
			}
		}
	}
	parts := make([]string, len(k.alts))
	for i, d := range k.alts {
		parts[i] = d.String()
	}
	return strings.Join(parts, " | ")
}

func (d kieuDon) String() string {
	s := d.ten
	if d.lopObj {
		s = "đối tượng " + d.ten
	}
	if len(d.con) > 0 {
		cs := make([]string, len(d.con))
		for i, c := range d.con {
			cs[i] = c.String()
		}
		s += "[" + strings.Join(cs, ", ") + "]"
	}
	return s
}

func cungKieu(a, b *Kieu) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.String() == b.String()
}

// ---------------------------------------------------------------- Phân tích cú pháp kiểu
// kieu: kiểu := đơn ('|' đơn)* ; đơn := tên ['[' kiểu (',' kiểu)* ']'] ['?']
func (ps *Parser) kieu(ctx string) *Kieu {
	k := &Kieu{}
	for {
		ps.kieuDon(k, ctx)
		if ps.isOp("|") {
			ps.next()
			continue
		}
		break
	}
	for _, d := range k.alts {
		if d.tv > 0 {
			k.coTV = true
		}
		for _, c := range d.con {
			if c.coTV {
				k.coTV = true
			}
		}
	}
	return k
}

func (ps *Parser) kieuDon(k *Kieu, ctx string) {
	ps.enter()
	defer ps.leave()
	tok := ps.peek()
	name := ""
	switch {
	case tok.kind == tId:
		name = tok.s
	case tok.kind == tKw && (tok.s == "rỗng" || tok.s == "hàm" || tok.s == "lớp"):
		name = tok.s
	default:
		ps.fail(fmt.Sprintf("Cần tên kiểu %s (ví dụ: số, chuỗi, danh_sách[số]) nhưng gặp %s", ctx, ps.desc(tok)), tok)
	}
	ps.next()
	// tên lớp trong mô đun: tv.ConNgười -> so theo tên lớp ConNgười
	for ps.isOp(".") && ps.peekN(1).kind == tId {
		ps.next()
		name = ps.next().s
	}
	d := kieuDon{ten: chuanTenKieu(name)}
	if tv, ngoai := ps.timTV(name); tv > 0 {
		d.tv, d.ten = tv, name
	} else if ngoai {
		// biến kiểu của hàm bao ngoài: trong hàm con không biết nó là gì, nên nhận mọi giá trị
		d.ten = "bất_kỳ"
	}
	if ps.isOp("[") {
		open := ps.next()
		ps.depth++
		for {
			d.con = append(d.con, ps.kieu(ctx))
			if ps.isOp(",") {
				ps.next()
				continue
			}
			break
		}
		ps.expectOp("]", " để đóng kiểu")
		ps.depth--
		switch d.ten {
		case "danh_sách":
			if len(d.con) != 1 {
				ps.fail("Kiểu danh_sách chỉ nhận một kiểu phần tử, ví dụ: danh_sách[số]", open)
			}
		case "từ_điển":
			if len(d.con) != 2 {
				ps.fail("Kiểu từ_điển cần hai kiểu (khóa, giá trị), ví dụ: từ_điển[chuỗi, số]", open)
			}
		case "Kết_quả":
			if len(d.con) > 2 {
				ps.fail("Kiểu Kết_quả nhận tối đa hai kiểu (giá trị, lỗi), ví dụ: Kết_quả[số, chuỗi]", open)
			}
		default:
			ps.fail(fmt.Sprintf("Kiểu '%s' không nhận kiểu con trong [ ]; chỉ danh_sách[...] và từ_điển[..., ...] nhận", name), open)
		}
	}
	k.alts = append(k.alts, d)
	if ps.isOp("?") {
		ps.next()
		k.alts = append(k.alts, kieuDon{ten: "rỗng"})
	}
}

// kieuTraVe: phần ': kiểu' hoặc '-> kiểu' sau danh sách tham số (không có thì nil).
func (ps *Parser) kieuTraVe() *Kieu {
	if ps.isOp(":") {
		ps.next()
		return ps.kieu("trả về của hàm")
	}
	if ps.isOp("-") {
		if t := ps.peekN(1); t.kind == tOp && t.s == ">" {
			ps.next()
			ps.next()
			return ps.kieu("trả về của hàm")
		}
	}
	return nil
}

// ganKieuHam: ghi kiểu tham số / kiểu trả về vào FnInfo để kiểm tra lúc chạy.
func ganKieuHam(info *FnInfo, ptypes []*Kieu, ret *Kieu) *FnInfo {
	co := ret != nil
	for _, t := range ptypes {
		if t != nil {
			co = true
		}
	}
	if co {
		info.ptypes = ptypes
		info.ret = ret
		info.typed = true
	}
	return info
}

// ---------------------------------------------------------------- Kiểm tra lúc chạy
func khop(v Value, k *Kieu) bool { return khopB(v, k, nil) }

// khopB: như khop, có thêm cách gán biến kiểu của một lần gọi hàm tổng quát (b có thể nil:
// biến kiểu nhận mọi giá trị).
func khopB(v Value, k *Kieu, b *tvBind) bool {
	for i := range k.alts {
		if khopDon(v, &k.alts[i], b) {
			return true
		}
	}
	return false
}

func khopDon(v Value, d *kieuDon, b *tvBind) bool {
	if d.tv > 0 {
		return b.khopTV(v, d.tv-1)
	}
	switch d.ten {
	case "bất_kỳ":
		return true
	case "số", "thực":
		switch v.(type) {
		case int64, float64, *big.Int:
			return true
		}
		return false
	case "nguyên":
		switch v.(type) {
		case int64, *big.Int:
			return true
		}
		return false
	case "chuỗi":
		_, ok := v.(string)
		return ok
	case "logic":
		_, ok := v.(bool)
		return ok
	case "rỗng":
		return v == nil
	case "danh_sách":
		l, ok := v.(*List)
		if !ok {
			return false
		}
		if len(d.con) == 1 {
			for _, x := range l.items {
				if !khopB(x, d.con[0], b) {
					return false
				}
			}
		}
		return true
	case "từ_điển":
		m, ok := v.(*Dict)
		if !ok {
			return false
		}
		if len(d.con) == 2 {
			for i := range m.keys {
				if !khopB(m.keys[i], d.con[0], b) || !khopB(m.vals[i], d.con[1], b) {
					return false
				}
			}
		}
		return true
	case "hàm":
		switch v.(type) {
		case *Func, *Bound, *Builtin:
			return true
		}
		return false
	case "đối_tượng":
		_, ok := v.(*Object)
		return ok
	case "lớp":
		_, ok := v.(*Class)
		return ok
	case "mô_đun":
		_, ok := v.(*Module)
		return ok
	case "Kết_quả":
		e, ok := laKetQua(v)
		if !ok {
			return false
		}
		if e.v == kqThanhCong && len(d.con) >= 1 {
			return khopB(e.vals[0], d.con[0], b)
		}
		if e.v == kqThatBai && len(d.con) >= 2 {
			return khopB(e.vals[0], d.con[1], b)
		}
		return true
	}
	// loại mở rộng: mảng_số, luồng, kênh, khóa_luồng, ...
	if _, ok := v.(extValue); ok && stripDiacritics(loai(v)) == stripDiacritics(d.ten) {
		return true
	}
	// tên lớp (kể cả lớp cha), hoặc tên giao diện mà lớp thực hiện
	if o, ok := v.(*Object); ok {
		for c := o.cls; c != nil; c = c.parent {
			if c.name == d.ten || coGiaoDien(c.ifaces, d.ten) {
				return true
			}
		}
	}
	if e, ok := v.(*EnumVal); ok && coGiaoDien(e.v.typ.ifaces, d.ten) {
		return true
	}
	return false
}

// moTa: mô tả ngắn một giá trị để báo lỗi: chuỗi "abc", số 3.5, đối tượng lớp A ...
func (it *Interp) moTa(v Value) string {
	switch x := v.(type) {
	case nil:
		return "rỗng"
	case *Object:
		return "đối tượng lớp " + x.cls.name
	case *EnumVal:
		return x.v.typ.name + "." + it.toStr(x)
	case string, int64, float64, *big.Int, bool:
		return loai(v) + " " + shortLine(it.toRepr(v))
	case *List:
		return loai(v) + " " + shortLine(it.toRepr(v))
	}
	return loai(v)
}

func (it *Interp) kiemKieu(v Value, k *Kieu, line int, what string) {
	if !khop(v, k) {
		it.fail(line, "%s cần kiểu %s nhưng nhận %s", what, k, it.moTa(v))
	}
}

// kiemThamSo: kiểm tra kiểu các tham số của hàm có khai báo kiểu.
func (it *Interp) kiemThamSo(f *Func, args []Value, line int) {
	for i, t := range f.info.ptypes {
		if t != nil && i < len(args) && !khop(args[i], t) {
			it.fail(line, "Tham số '%s' của hàm '%s' cần kiểu %s nhưng nhận %s", f.params[i], f.name, t, it.moTa(args[i]))
		}
	}
}

// kiemThuocTinh: thuộc tính khai báo kiểu trong lớp (kể cả lớp cha).
func (it *Interp) kiemThuocTinh(o *Object, name string, v Value, line int) {
	if o.cls.ftypes == nil {
		return
	}
	if t := o.cls.ftypes[name]; t != nil && !khop(v, t) {
		it.fail(line, "Thuộc tính '%s' của lớp '%s' cần kiểu %s nhưng nhận %s", name, o.cls.name, t, it.moTa(v))
	}
}
