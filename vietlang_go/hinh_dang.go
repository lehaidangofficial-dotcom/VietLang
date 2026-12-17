package main

// Giai đoạn 8: thuộc tính đối tượng lưu theo "hình dạng" (giống hidden class của V8).
//
// Trước đây mỗi đối tượng giữ một bảng băm tên -> giá trị, nên mỗi lần đọc p.x phải
// băm chuỗi "x". Nay mỗi đối tượng giữ:
//   - hinh: hình dạng = danh sách tên thuộc tính theo thứ tự đã gán lần đầu;
//   - o:    các ô giá trị, ô thứ i ứng với tên thứ i của hình dạng.
//
// Các đối tượng gán thuộc tính theo cùng một thứ tự (trường hợp gần như luôn gặp, vì
// thuộc tính được gán trong khởi_tạo) dùng chung một hình dạng. Mỗi nút p.x trong mã
// nhớ lại "hình dạng lần trước gặp -> ô số mấy" (bộ nhớ đệm tại chỗ), nên lần sau chỉ
// cần so một con trỏ rồi đọc thẳng ô, không băm, không dò tìm.
//
// Hình dạng không bao giờ đổi sau khi tạo; chỉ bảng "thêm tên này thì sang hình dạng
// nào" được bổ sung, theo kiểu chép-rồi-thay bằng con trỏ nguyên tử, nên các luồng
// riêng (giai đoạn 6) chạy song song đọc được mà không cần khóa.

import (
	"sync"
	"sync/atomic"
)

// hinhDang: hình dạng của đối tượng (không đổi sau khi tạo).
type hinhDang struct {
	ten   []Sym       // tên thuộc tính, theo thứ tự ô
	viTri map[Sym]int // tên -> ô; chỉ có khi nhiều thuộc tính (ít thì dò tuần tự nhanh hơn)
	tiep  atomic.Pointer[[]buocHinh]
}

// buocHinh: thêm thuộc tính ten vào hình dạng hiện tại thì được hình dạng sau.
type buocHinh struct {
	ten Sym
	sau *hinhDang
}

const hinhDoTuanTu = 8 // từ chừng này thuộc tính trở lên thì dùng bảng băm để tìm ô

var (
	hinhRong = &hinhDang{} // hình dạng của đối tượng chưa có thuộc tính nào
	hinhKhoa sync.Mutex    // chỉ dùng khi tạo hình dạng mới
)

// tim: ô của thuộc tính s, hoặc -1 nếu hình dạng không có thuộc tính đó.
func (h *hinhDang) tim(s Sym) int {
	if h.viTri != nil {
		if i, ok := h.viTri[s]; ok {
			return i
		}
		return -1
	}
	for i, t := range h.ten {
		if t == s {
			return i
		}
	}
	return -1
}

// them: hình dạng có thêm thuộc tính s ở ô cuối (s chưa có trong h).
func (h *hinhDang) them(s Sym) *hinhDang {
	if p := h.tiep.Load(); p != nil {
		for _, b := range *p {
			if b.ten == s {
				return b.sau
			}
		}
	}
	hinhKhoa.Lock()
	defer hinhKhoa.Unlock()
	var cu []buocHinh
	if p := h.tiep.Load(); p != nil {
		cu = *p
		for _, b := range cu {
			if b.ten == s {
				return b.sau
			}
		}
	}
	n := &hinhDang{ten: make([]Sym, len(h.ten)+1)}
	copy(n.ten, h.ten)
	n.ten[len(h.ten)] = s
	if len(n.ten) >= hinhDoTuanTu {
		n.viTri = make(map[Sym]int, len(n.ten))
		for i, t := range n.ten {
			n.viTri[t] = i
		}
	}
	moi := make([]buocHinh, len(cu)+1)
	copy(moi, cu)
	moi[len(cu)] = buocHinh{s, n}
	h.tiep.Store(&moi)
	return n
}

// ---------------------------------------------------------------- Đối tượng
type Object struct {
	cls  *Class
	hinh *hinhDang
	o    []Value
	inl  [oTrongDoiTuong]Value // ô sẵn trong đối tượng: đối tượng nhỏ chỉ cần một lần cấp phát
}

const oTrongDoiTuong = 4

func newObject(cls *Class) *Object {
	obj := &Object{cls: cls, hinh: hinhRong}
	if n := cls.soO.Load(); n > oTrongDoiTuong {
		obj.o = make([]Value, 0, n)
	} else {
		obj.o = obj.inl[:0]
	}
	return obj
}

func (o *Object) layThuocTinh(s Sym) (Value, bool) {
	if i := o.hinh.tim(s); i >= 0 {
		return o.o[i], true
	}
	return nil, false
}

func (o *Object) setAttr(name string, v Value) { o.ganThuocTinh(symOf(name), v) }

func (o *Object) ganThuocTinh(s Sym, v Value) {
	if i := o.hinh.tim(s); i >= 0 {
		o.o[i] = v
		return
	}
	o.hinh = o.hinh.them(s)
	o.o = append(o.o, v)
	if n := int32(len(o.o)); n > o.cls.soO.Load() {
		o.cls.soO.Store(n) // lần sau tạo đối tượng lớp này: cấp sẵn đủ ô
	}
}

// ---------------------------------------------------------------- Bộ nhớ đệm tại chỗ
// ghiNhoDot: điều một nút p.x nhớ về lần tra trước.
//   - o >= 0: p.x là thuộc tính ở ô o của hình dạng hinh;
//   - o <  0: hình dạng hinh không có x, và lớp lop có phương thức fn (khai báo ở lớp owner).
//
// Với phép gán p.x = ..., sau != nil nghĩa là x chưa có: gán xong đối tượng sang hình dạng sau.
type ghiNhoDot struct {
	hinh  *hinhDang
	o     int
	lop   *Class
	fn    *Func
	owner *Class
	sau   *hinhDang
}

// Nút gặp quá nhiều hình dạng khác nhau thì thôi ghi nhớ (tránh cấp phát liên tục).
const dotTruotToiDa = 64

func (n *Dot) nhoDoc(c *ghiNhoDot) {
	if n.truot.Add(1) <= dotTruotToiDa {
		n.icDoc.Store(c)
	}
}

func (n *Dot) nhoGhi(c *ghiNhoDot) {
	if n.truot.Add(1) <= dotTruotToiDa {
		n.icGhi.Store(c)
	}
}

// docDot: giá trị của o.x tại nút n, dùng bộ nhớ đệm tại chỗ.
func (it *Interp) docDot(o *Object, n *Dot) Value {
	if c := n.icDoc.Load(); c != nil && c.hinh == o.hinh {
		if c.o >= 0 {
			return o.o[c.o]
		}
		if c.lop == o.cls {
			return &Bound{c.fn, o, c.owner}
		}
	}
	if i := o.hinh.tim(n.sym); i >= 0 {
		n.nhoDoc(&ghiNhoDot{hinh: o.hinh, o: i})
		return o.o[i]
	}
	if m, owner := o.cls.find(n.name); m != nil {
		n.nhoDoc(&ghiNhoDot{hinh: o.hinh, o: -1, lop: o.cls, fn: m, owner: owner})
		return &Bound{m, o, owner}
	}
	it.fail(n.line, "Đối tượng của lớp '%s' không có thuộc tính hay phương thức '%s'", o.cls.name, n.name)
	return nil
}

// timPhuongThuc: cho lời gọi o.x(...): trả về phương thức (không tạo Bound) hoặc,
// nếu x là thuộc tính, giá trị của thuộc tính đó.
func (it *Interp) timPhuongThuc(o *Object, n *Dot) (fn *Func, owner *Class, v Value) {
	if c := n.icDoc.Load(); c != nil && c.hinh == o.hinh {
		if c.o >= 0 {
			return nil, nil, o.o[c.o]
		}
		if c.lop == o.cls {
			return c.fn, c.owner, nil
		}
	}
	if i := o.hinh.tim(n.sym); i >= 0 {
		n.nhoDoc(&ghiNhoDot{hinh: o.hinh, o: i})
		return nil, nil, o.o[i]
	}
	if m, owner := o.cls.find(n.name); m != nil {
		n.nhoDoc(&ghiNhoDot{hinh: o.hinh, o: -1, lop: o.cls, fn: m, owner: owner})
		return m, owner, nil
	}
	it.fail(n.line, "Đối tượng của lớp '%s' không có thuộc tính hay phương thức '%s'", o.cls.name, n.name)
	return nil, nil, nil
}

// ganDot: o.x = v tại nút n (đã kiểm tra kiểu thuộc tính nếu lớp có khai báo kiểu).
func (it *Interp) ganDot(o *Object, n *Dot, v Value) {
	if c := n.icGhi.Load(); c != nil && c.hinh == o.hinh {
		if c.sau == nil {
			o.o[c.o] = v
			return
		}
		o.hinh = c.sau
		o.o = append(o.o, v)
		if k := int32(len(o.o)); k > o.cls.soO.Load() {
			o.cls.soO.Store(k)
		}
		return
	}
	h := o.hinh
	if i := h.tim(n.sym); i >= 0 {
		o.o[i] = v
		n.nhoGhi(&ghiNhoDot{hinh: h, o: i})
		return
	}
	o.ganThuocTinh(n.sym, v)
	n.nhoGhi(&ghiNhoDot{hinh: h, o: len(o.o) - 1, sau: o.hinh})
}

// giaTriDot: giá trị của x.ten khi x không phải đối tượng (mô đun, từ điển, chuỗi...).
func (it *Interp) giaTriDot(obj Value, n *Dot) Value {
	if m, ok := obj.(*Module); ok {
		if v, ok := m.env.getLocal(n.sym); ok {
			return v
		}
	}
	return it.getAttr(obj, n.name, n.line)
}

// ---------------------------------------------------------------- Gọi phương thức nhanh
// choNay: số ô đầu Env dành cho 'này', 'nay' (và 'cha' nếu phương thức dùng tới).
// Đối số của lời gọi đặt tiếp sau các ô này.
func choNay(m *Func) int {
	if m.info.dungCha {
		return 3
	}
	return 2
}

// datNay: điền các ô 'này' / 'cha' (đã chừa sẵn bằng choNay) và tên tham số vào Env.
func datNay(env *Env, m *Func, owner *Class, o *Object) {
	env.vals[0], env.vals[1] = o, o
	env.syms = append(env.syms[:0], symThis, symThis2)
	if m.info.dungCha {
		env.syms = append(env.syms, symSuper)
		if sup := owner.parent; sup != nil {
			env.vals[2] = &Super{o, sup}
		} else {
			env.vals[2] = nil
		}
	}
	env.syms = append(env.syms, m.info.psyms...)
}

// datDoiSo: chừa ô cho 'này' rồi tính đối số thẳng vào Env mới.
func (it *Interp) datDoiSo(m *Func, n *Call, caller *Env) (*Env, int) {
	env := it.acquireEnv(it.envHam(m), len(n.args)+3)
	k := choNay(m)
	for i := 0; i < k; i++ {
		env.vals = append(env.vals, nil)
	}
	for _, a := range n.args {
		env.vals = append(env.vals, it.eval(a, caller))
	}
	return env, k
}

// goiPhuongThuc: o.m(đối số) với số đối số đúng bằng số tham số: tính đối số thẳng vào
// Env của lời gọi, không tạo giá trị Bound hay mảng đối số trung gian.
func (it *Interp) goiPhuongThuc(m *Func, owner *Class, o *Object, n *Call, caller *Env) Value {
	env, k := it.datDoiSo(m, n, caller)
	datNay(env, m, owner, o)
	it.kiemThamSoPT(m, env, k, n.line)
	return it.runFunc(m, env, n.line)
}

// taoDoiTuong: Lop(đối số). Thứ tự giữ như trước: tính đối số, tạo đối tượng, gán thuộc
// tính khai báo trong lớp, rồi chạy khởi_tạo.
func (it *Interp) taoDoiTuong(cls *Class, n *Call, caller *Env) Value {
	m := cls.ktFn
	if m == nil || len(n.args) != len(m.params) {
		args := make([]Value, len(n.args))
		for i, a := range n.args {
			args[i] = it.eval(a, caller)
		}
		return it.instantiate(cls, args, n.line)
	}
	env, k := it.datDoiSo(m, n, caller)
	obj := newObject(cls)
	it.initFields(cls, obj)
	datNay(env, m, cls.ktOwner, obj)
	it.kiemThamSoPT(m, env, k, n.line)
	it.runFunc(m, env, n.line)
	return obj
}

// kiemThamSoPT: kiểm tra kiểu tham số của phương thức (đối số bắt đầu ở ô k của Env).
func (it *Interp) kiemThamSoPT(m *Func, env *Env, k int, line int) {
	if !m.info.typed {
		return
	}
	if m.info.tparams != nil {
		it.kiemThamSoTQ(m, env.vals[k:], line, env)
	} else {
		it.kiemThamSo(m, env.vals[k:], line)
	}
}
