package main

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

// Value là giá trị lúc chạy:
//
//	nil (rỗng), bool, int64, *big.Int, float64, string,
//	*List, *Dict, *Func, *Builtin, *Class, *Object, *Bound, *Module, *Super
type Value interface{}

// List: danh sách. Giai đoạn 13: danh sách chỉ gồm số nguyên (hoặc chỉ gồm số thực) lưu
// thẳng số trong phu.so (phu.thuc), không bọc mỗi số thành một giá trị riêng: đỡ cấp phát,
// bộ dọn bộ nhớ không phải quét, sắp xếp và mã máy làm việc thẳng trên dãy số. Gặp phần
// tử khác loại thì chuyển hẳn sang dạng chung (vals). Bên ngoài chỉ thấy danh sách như cũ.
// Phần ít dùng nằm trong phu để List vẫn nhỏ (32 byte) như trước: chương trình tạo rất
// nhiều danh sách nhỏ (cây, cặp giá trị) không tốn thêm bộ nhớ.
type List struct {
	vals []Value  // dạng chung
	phu  *listPhu // nil: dạng chung, không ràng buộc kiểu
}

type listPhu struct {
	kieu *Kieu     // kiểu phần tử bắt buộc (đặt ds: danh_sách[T]); nil = không kiểm tra
	loai uint8     // lkChung, lkNguyen, lkThuc
	so   []int64   // loai == lkNguyen
	thuc []float64 // loai == lkThuc
}

const (
	lkChung  = iota // phần tử bất kỳ, nằm trong vals
	lkNguyen        // chỉ số nguyên 64 bit, nằm trong phu.so
	lkThuc          // chỉ số thực, nằm trong phu.thuc
)

// loai: cách lưu hiện tại.
func (l *List) loai() uint8 {
	if l.phu == nil {
		return lkChung
	}
	return l.phu.loai
}

// kieuPT: kiểu phần tử bắt buộc (nil nếu không có).
func (l *List) kieuPT() *Kieu {
	if l.phu == nil {
		return nil
	}
	return l.phu.kieu
}

func (l *List) datKieu(k *Kieu) {
	if k == nil && l.phu == nil {
		return
	}
	if l.phu == nil {
		l.phu = &listPhu{}
	}
	l.phu.kieu = k
}

// ds: các phần tử dạng chung (đổi danh sách sang dạng chung nếu đang lưu thẳng số).
// Dùng ở mọi chỗ cần []Value; chỗ chạy nhiều thì dùng dai / lay / dat / them.
func (l *List) ds() []Value {
	if l.phu != nil && l.phu.loai != lkChung {
		l.chung()
	}
	return l.vals
}

// chung: chuyển hẳn sang dạng chung.
func (l *List) chung() {
	p := l.phu
	if p == nil {
		return
	}
	switch p.loai {
	case lkNguyen:
		v := make([]Value, len(p.so), cap(p.so))
		for i, x := range p.so {
			v[i] = x
		}
		l.vals, p.so = v, nil
	case lkThuc:
		v := make([]Value, len(p.thuc), cap(p.thuc))
		for i, x := range p.thuc {
			v[i] = x
		}
		l.vals, p.thuc = v, nil
	}
	p.loai = lkChung
	if p.kieu == nil {
		l.phu = nil
	}
}

// dai: số phần tử.
func (l *List) dai() int {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			return len(p.so)
		case lkThuc:
			return len(p.thuc)
		}
	}
	return len(l.vals)
}

// lay: phần tử thứ i (0 <= i < dai). h: lô đóng hộp số của bộ thông dịch (nil: cách thường).
func (l *List) lay(i int, h *hopSo) Value {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			if h != nil {
				return h.boxInt(p.so[i])
			}
			return p.so[i]
		case lkThuc:
			if h != nil {
				return h.boxFloat(p.thuc[i])
			}
			return p.thuc[i]
		}
	}
	return l.vals[i]
}

// dat: gán phần tử thứ i (0 <= i < dai).
func (l *List) dat(i int, v Value) {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			if x, ok := v.(int64); ok {
				p.so[i] = x
				return
			}
			l.chung()
		case lkThuc:
			if x, ok := v.(float64); ok {
				p.thuc[i] = x
				return
			}
			l.chung()
		}
	}
	l.vals[i] = v
}

// tangCho: cấp thêm chỗ khi đầy. Danh sách từ 256 phần tử hết chỗ thì cấp thêm một nửa
// (append của Go chỉ tăng khoảng 1,25 lần với danh sách lớn nên phải chép lại nhiều lần;
// tăng gấp đôi thì chép ít nhất nhưng đo thấy bộ dọn bộ nhớ phải quét các vùng lớn hơn;
// 1,5 lần nhanh nhất ở cả bài chuỗi lẫn bài danh sách).
func tangCho[T any](s []T) []T {
	if n := len(s); n == cap(s) && n >= 256 {
		return choRong(s, n+n/2)
	}
	return s
}

// choRong: bản chép của s với sức chứa co (co >= len(s)).
func choRong[T any](s []T, co int) []T {
	n := make([]T, len(s), co)
	chepDan(n, s)
	return n
}

// banChep: bản chép của s (nil nếu s nil).
func banChep[T any](s []T) []T {
	if s == nil {
		return nil
	}
	return choRong(s, len(s))
}

// chepDan: copy(dst, src) từng đoạn 256 KB. Chép một lần cả vùng lớn (vài MB, vùng nhớ
// mới cấp phải chờ hệ điều hành cấp trang) thì bộ dọn bộ nhớ không dừng được goroutine
// giữa chừng và cứ gửi tín hiệu đòi dừng, đo thấy chậm đi tới hàng chục mili giây.
func chepDan[T any](dst, src []T) {
	var z T
	buoc := max(1, (256<<10)/max(1, int(unsafe.Sizeof(z))))
	for i := 0; i < len(src) && i < len(dst); i += buoc {
		copy(dst[i:], src[i:min(i+buoc, len(src))])
	}
}

// them: thêm v vào cuối danh sách. Danh sách rỗng nhận số đầu tiên thì bắt đầu lưu thẳng số.
func (l *List) them(v Value) {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			if x, ok := v.(int64); ok {
				p.so = append(tangCho(p.so), x)
				return
			}
			l.chung()
		case lkThuc:
			if x, ok := v.(float64); ok {
				p.thuc = append(tangCho(p.thuc), x)
				return
			}
			l.chung()
		}
	}
	if len(l.vals) == 0 {
		switch x := v.(type) {
		case int64:
			l.batDauGon(lkNguyen)
			l.phu.so = append(l.phu.so[:0], x)
			return
		case float64:
			l.batDauGon(lkThuc)
			l.phu.thuc = append(l.phu.thuc[:0], x)
			return
		}
	}
	l.vals = append(tangCho(l.vals), v)
}

func (l *List) batDauGon(loai uint8) {
	if l.phu == nil {
		l.phu = &listPhu{}
	}
	l.vals = nil
	l.phu.loai = loai
}

// choSan: bảo đảm còn chỗ cho thêm n phần tử mà không phải cấp lại (không đổi nội dung).
func (l *List) choSan(n int) {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			if cap(p.so)-len(p.so) < n {
				p.so = choRong(p.so, len(p.so)+n)
			}
			return
		case lkThuc:
			if cap(p.thuc)-len(p.thuc) < n {
				p.thuc = choRong(p.thuc, len(p.thuc)+n)
			}
			return
		}
	}
	if cap(l.vals)-len(l.vals) < n {
		l.vals = choRong(l.vals, len(l.vals)+n)
	}
}

// danhSachTu: danh sách gồm các phần tử items (lấy luôn items). Toàn số nguyên (hoặc toàn
// số thực) thì lưu thẳng số.
func danhSachTu(items []Value) *List {
	if len(items) == 0 {
		return &List{vals: items}
	}
	switch items[0].(type) {
	case int64:
		so := make([]int64, len(items))
		for i, v := range items {
			x, ok := v.(int64)
			if !ok {
				return &List{vals: items}
			}
			so[i] = x
		}
		return danhSachSo(so)
	case float64:
		thuc := make([]float64, len(items))
		for i, v := range items {
			x, ok := v.(float64)
			if !ok {
				return &List{vals: items}
			}
			thuc[i] = x
		}
		return &List{phu: &listPhu{loai: lkThuc, thuc: thuc}}
	}
	return &List{vals: items}
}

// danhSachSo: danh sách lưu thẳng các số nguyên (không chép).
func danhSachSo(so []int64) *List { return &List{phu: &listPhu{loai: lkNguyen, so: so}} }

type Func struct {
	name   string
	params []string
	body   []Stmt
	env    *Env
	mod    *ModInfo
	info   *FnInfo
	tg     *theGioi // thế giới (luồng riêng) tạo ra hàm; nil = chương trình chính
}

type Builtin struct {
	name string
	fn   func(it *Interp, args []Value) Value
	lo   int
	hi   int // -1: không giới hạn
}

type Class struct {
	name    string
	parent  *Class
	methods map[string]*Func
	it      *Interp
	fields  []classField
	ftypes  map[string]*Kieu // thuộc tính có khai báo kiểu (gồm cả của lớp cha), nil = không có
	ifaces  []*Iface         // các giao diện lớp này thực hiện (gồm cả giao diện cha)
	tg      *theGioi         // thế giới tạo ra lớp; nil = chương trình chính
	// giai đoạn 8: tính sẵn khi khai báo lớp (lớp không đổi sau đó)
	ktFn    *Func        // phương thức khởi_tạo (kể cả kế thừa), nil = không có
	ktOwner *Class       // lớp khai báo khởi_tạo
	soO     atomic.Int32 // số thuộc tính nhiều nhất từng thấy ở một đối tượng (cấp sẵn ô)
}

// classField: thuộc tính khai báo trong thân lớp, tính lại cho từng đối tượng mới.
type classField struct {
	def FieldDef
	env *Env
	mod *ModInfo
}

type Bound struct {
	fn    *Func
	obj   *Object
	owner *Class
}

type Super struct {
	obj *Object
	cls *Class
}

type Module struct {
	name string
	env  *Env
}

type ModInfo struct {
	name string
	src  string
}

var canonNames = map[string]string{"khoi_tao": "khởi_tạo", "thanh_chuoi": "thành_chuỗi"}

func canon(name string) string {
	if c, ok := canonNames[name]; ok {
		return c
	}
	return name
}

func (c *Class) find(name string) (*Func, *Class) {
	name = canon(name)
	for k := c; k != nil; k = k.parent {
		if f, ok := k.methods[name]; ok {
			return f, k
		}
	}
	return nil, nil
}

// ---------------------------------------------------------------- Dict có thứ tự
type nilKey struct{}
type bigKey string

type Dict struct {
	keys []Value
	vals []Value
	// Chỉ mục khóa -> vị trí. Giai đoạn 8: khi mọi khóa là chuỗi (hoặc mọi khóa là số
	// nguyên) thì dùng bảng băm riêng cho loại đó, băm nhanh hơn nhiều so với bảng băm
	// khóa interface{}. Gặp khóa loại khác thì chuyển hẳn sang idx.
	str map[string]int
	so  map[int64]int
	idx map[interface{}]int
}

func newDict() *Dict { return &Dict{} }

// hashKey đổi một giá trị thành khóa so sánh được; ok=false nếu không dùng làm khóa được.
func hashKey(v Value) (interface{}, bool) {
	switch x := v.(type) {
	case nil:
		return nilKey{}, true
	case bool, int64, string:
		return x, true
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 9e18 {
			return int64(x), true
		}
		return x, true
	case *big.Int:
		return bigKey(x.String()), true
	case *List, *Dict:
		return nil, false
	case *EnumVal:
		if x.v.unit == nil {
			return nil, false
		}
	}
	return v, true
}

// tim: vị trí của khóa đã chuẩn hóa h (từ hashKey).
func (d *Dict) tim(h interface{}) (int, bool) {
	switch {
	case d.idx != nil:
		i, ok := d.idx[h]
		return i, ok
	case d.str != nil:
		if s, ok := h.(string); ok {
			i, ok := d.str[s]
			return i, ok
		}
	case d.so != nil:
		if n, ok := h.(int64); ok {
			i, ok := d.so[n]
			return i, ok
		}
	}
	return 0, false
}

// ghiChiMuc: ghi vị trí i cho khóa đã chuẩn hóa h; chuyển sang idx khi cần.
func (d *Dict) ghiChiMuc(h interface{}, i int) {
	if d.idx == nil {
		switch x := h.(type) {
		case string:
			if d.so == nil {
				if d.str == nil {
					d.str = make(map[string]int)
				}
				d.str[x] = i
				return
			}
		case int64:
			if d.str == nil {
				if d.so == nil {
					d.so = make(map[int64]int)
				}
				d.so[x] = i
				return
			}
		}
		d.idx = make(map[interface{}]int, len(d.keys)+1)
		for k, s := range d.str {
			d.idx[k] = s
		}
		for k, s := range d.so {
			d.idx[k] = s
		}
		d.str, d.so = nil, nil
	}
	d.idx[h] = i
}

func (d *Dict) get(k Value) (Value, bool, bool) {
	if s, ok := k.(string); ok && d.idx == nil {
		i, found := d.str[s]
		if !found {
			return nil, false, true
		}
		return d.vals[i], true, true
	}
	h, ok := hashKey(k)
	if !ok {
		return nil, false, false
	}
	i, found := d.tim(h)
	if !found {
		return nil, false, true
	}
	return d.vals[i], true, true
}

// set trả về false nếu khóa không hợp lệ.
func (d *Dict) set(k, v Value) bool {
	if s, ok := k.(string); ok && d.so == nil && d.idx == nil {
		if i, found := d.str[s]; found {
			d.vals[i] = v
			return true
		}
		if d.str == nil {
			d.str = make(map[string]int)
		}
		d.str[s] = len(d.keys)
		d.keys = append(d.keys, k)
		d.vals = append(d.vals, v)
		return true
	}
	h, ok := hashKey(k)
	if !ok {
		return false
	}
	if i, found := d.tim(h); found {
		d.vals[i] = v
		return true
	}
	d.ghiChiMuc(h, len(d.keys))
	d.keys = append(d.keys, k)
	d.vals = append(d.vals, v)
	return true
}

func (d *Dict) del(k Value) bool {
	h, ok := hashKey(k)
	if !ok {
		return false
	}
	i, found := d.tim(h)
	if !found {
		return true
	}
	d.keys = append(d.keys[:i], d.keys[i+1:]...)
	d.vals = append(d.vals[:i], d.vals[i+1:]...)
	switch {
	case d.idx != nil:
		delete(d.idx, h)
	case d.str != nil:
		delete(d.str, h.(string))
	case d.so != nil:
		delete(d.so, h.(int64))
	}
	for j := i; j < len(d.keys); j++ {
		hh, _ := hashKey(d.keys[j])
		d.ghiChiMuc(hh, j)
	}
	return true
}

func (d *Dict) size() int { return len(d.keys) }

// ---------------------------------------------------------------- Môi trường biến
// ---------------------------------------------------------------- Ký hiệu (tên biến -> số hiệu)
type Sym = int32

var symIDs = make(map[string]Sym, 512)
var symNames []string
var symMu sync.RWMutex // các luồng riêng (giai đoạn 6) chạy song song thật nên bảng tên cần khóa
var symDem int32       // = len(symNames), đọc không cần khóa

func symOf(s string) Sym {
	symMu.RLock()
	id, ok := symIDs[s]
	symMu.RUnlock()
	if ok {
		return id
	}
	symMu.Lock()
	defer symMu.Unlock()
	if id, ok := symIDs[s]; ok {
		return id
	}
	id = Sym(len(symNames))
	symIDs[s] = id
	symNames = append(symNames, s)
	atomic.StoreInt32(&symDem, int32(len(symNames)))
	return id
}

// symCount: số tên đã có số hiệu.
func symCount() int { return int(atomic.LoadInt32(&symDem)) }

// symName: tên ứng với số hiệu (chuỗi rỗng nếu không có).
func symName(s Sym) string {
	symMu.RLock()
	defer symMu.RUnlock()
	if int(s) < 0 || int(s) >= len(symNames) {
		return ""
	}
	return symNames[s]
}

var (
	symThis  = symOf("này")
	symThis2 = symOf("nay")
	symSuper = symOf("cha")
)

type unsetT struct{ _ byte }

// unsetV đánh dấu ô chưa có biến trong bảng đặc (dense).
var unsetV Value = &unsetT{}

// ---------------------------------------------------------------- Môi trường biến
// Mỗi hàm gọi tạo một Env nhỏ (mảng sym/giá trị nằm sẵn trong struct).
// Env gốc, toàn cục và của mô đun dùng bảng đặc theo số hiệu (không băm).
type envExt struct {
	dense []Value
	m     map[Sym]Value
}

const envInline = 6
const envSmallMax = 16

type Env struct {
	parent *Env
	syms   []Sym
	vals   []Value
	ext    *envExt
	consts map[Sym]*Let // tên khai báo bằng 'hằng' (nil = không có)
	tv     *tvBind      // Env của một lần gọi hàm tổng quát: kiểu của các biến kiểu
	inlS   [envInline]Sym
	inlV   [envInline]Value
}

func newEnv(parent *Env, capHint int) *Env {
	e := &Env{parent: parent}
	if capHint <= envInline {
		e.syms = e.inlS[:0]
		e.vals = e.inlV[:0]
	} else {
		e.syms = make([]Sym, 0, capHint)
		e.vals = make([]Value, 0, capHint)
	}
	return e
}

// newDenseEnv: môi trường dùng bảng đặc (gốc, toàn cục, mô đun).
func newDenseEnv(parent *Env) *Env {
	e := &Env{parent: parent}
	d := make([]Value, symCount()+64)
	for i := range d {
		d[i] = unsetV
	}
	e.ext = &envExt{dense: d}
	return e
}

func (e *Env) getLocal(s Sym) (Value, bool) {
	if x := e.ext; x != nil {
		if x.dense != nil {
			if int(s) < len(x.dense) {
				if v := x.dense[s]; v != unsetV {
					return v, true
				}
			}
			return nil, false
		}
		v, ok := x.m[s]
		return v, ok
	}
	for i := len(e.syms) - 1; i >= 0; i-- {
		if e.syms[i] == s {
			return e.vals[i], true
		}
	}
	return nil, false
}

func (e *Env) setLocal(s Sym, v Value) {
	if x := e.ext; x != nil {
		if x.dense != nil {
			if int(s) >= len(x.dense) {
				n := symCount() + 64
				if n <= int(s) {
					n = int(s) + 64
				}
				nd := make([]Value, n)
				copy(nd, x.dense)
				for i := len(x.dense); i < n; i++ {
					nd[i] = unsetV
				}
				x.dense = nd
			}
			x.dense[s] = v
			return
		}
		x.m[s] = v
		return
	}
	for i := len(e.syms) - 1; i >= 0; i-- {
		if e.syms[i] == s {
			e.vals[i] = v
			return
		}
	}
	if len(e.syms) >= envSmallMax {
		m := make(map[Sym]Value, 32)
		for i, n := range e.syms {
			m[n] = e.vals[i]
		}
		m[s] = v
		e.ext = &envExt{m: m}
		e.syms, e.vals = nil, nil
		return
	}
	e.syms = append(e.syms, s)
	e.vals = append(e.vals, v)
}

// Dạng nhận tên chuỗi, dùng cho các đường ít chạy (hàm có sẵn, thuộc tính mô đun).
func (e *Env) getLocalName(name string) (Value, bool) { return e.getLocal(symOf(name)) }
func (e *Env) setLocalName(name string, v Value)      { e.setLocal(symOf(name), v) }

// lookupVal: giá trị của tên s (nil nếu không có).
func (e *Env) lookupVal(s Sym) Value {
	v, _ := e.lookup(s)
	return v
}

func (e *Env) lookup(s Sym) (Value, bool) {
	for k := e; k != nil; k = k.parent {
		if v, ok := k.getLocal(s); ok {
			return v, true
		}
	}
	return nil, false
}

// owner trả về môi trường chứa biến (hoặc nil).
func (e *Env) owner(s Sym) *Env {
	for k := e; k != nil; k = k.parent {
		if _, ok := k.getLocal(s); ok {
			return k
		}
	}
	return nil
}

// ---------------------------------------------------------------- Kiểu và số
func isNum(v Value) bool {
	switch v.(type) {
	case int64, float64, *big.Int:
		return true
	}
	return false
}

func isInt(v Value) bool {
	switch v.(type) {
	case int64, *big.Int:
		return true
	}
	return false
}

func normBig(b *big.Int) Value {
	if b.IsInt64() {
		return b.Int64()
	}
	return b
}

func toBig(v Value) *big.Int {
	switch x := v.(type) {
	case int64:
		return big.NewInt(x)
	case *big.Int:
		return x
	}
	return nil
}

// toFloat đổi số sang float64; ok=false nếu số nguyên quá lớn.
func toFloat(v Value) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case *big.Int:
		f, _ := new(big.Float).SetInt(x).Float64()
		if math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	}
	return 0, false
}

func loai(v Value) string {
	if ev, ok := v.(extValue); ok {
		return ev.extType()
	}
	switch v.(type) {
	case nil:
		return "rỗng"
	case bool:
		return "logic"
	case int64, float64, *big.Int:
		return "số"
	case string:
		return "chuỗi"
	case *List:
		return "danh_sách"
	case *Dict:
		return "từ_điển"
	case *Object:
		return "đối_tượng"
	case *Class:
		return "lớp"
	case *Module:
		return "mô_đun"
	}
	return "hàm"
}

// ---------------------------------------------------------------- Hiển thị
func fmtFloat(f float64) string {
	if f != f {
		return "không_phải_số"
	}
	if math.IsInf(f, 1) {
		return "vô_cực"
	}
	if math.IsInf(f, -1) {
		return "-vô_cực"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', 15, 64)
}

func (it *Interp) toStr(v Value) string { return it.toStrS(v, nil) }

// onStack: v có đang được in ở tầng ngoài không (danh sách / từ điển tự chứa chính nó).
func onStack(seen []Value, v Value) bool {
	for _, s := range seen {
		if s == v {
			return true
		}
	}
	return false
}

// toStrS giống toStr nhưng nhớ các danh sách / từ điển đang in dở, để cấu trúc vòng
// (ví dụ ds chứa chính nó) in ra [...] thay vì đệ quy vô hạn rồi sập.
func (it *Interp) toStrS(v Value, seen []Value) string {
	if ev, ok := v.(extValue); ok {
		return ev.extStr(it)
	}
	switch x := v.(type) {
	case nil:
		return "rỗng"
	case bool:
		if x {
			return "đúng"
		}
		return "sai"
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case *big.Int:
		return x.String()
	case float64:
		return fmtFloat(x)
	case *List:
		if onStack(seen, x) || len(seen) > maxShowDepth {
			return "[...]"
		}
		seen = append(seen, x)
		var sb strings.Builder
		sb.WriteByte('[')
		for i, e := range x.ds() {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(it.toReprS(e, seen))
		}
		sb.WriteByte(']')
		return sb.String()
	case *Dict:
		if onStack(seen, x) || len(seen) > maxShowDepth {
			return "{...}"
		}
		seen = append(seen, x)
		var sb strings.Builder
		sb.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(it.toReprS(k, seen))
			sb.WriteString(": ")
			sb.WriteString(it.toReprS(x.vals[i], seen))
		}
		sb.WriteByte('}')
		return sb.String()
	case *Func:
		return "<hàm " + x.name + ">"
	case *Builtin:
		return "<hàm có sẵn " + x.name + ">"
	case *Object:
		if m, owner := x.cls.find("thành_chuỗi"); m != nil {
			r := it.callFunc(m, nil, 0, &Bound{m, x, owner})
			if s, ok := r.(string); ok {
				return s
			}
			return it.toStr(r)
		}
		return "<đối tượng " + x.cls.name + ">"
	case *Class:
		return "<lớp " + x.name + ">"
	case *Module:
		return "<mô_đun " + x.name + ">"
	case *Bound:
		return "<phương thức " + x.fn.name + ">"
	case *Super:
		return "<cha>"
	}
	return fmt.Sprint(v)
}

func (it *Interp) toRepr(v Value) string { return it.toReprS(v, nil) }

func (it *Interp) toReprS(v Value, seen []Value) string {
	if s, ok := v.(string); ok {
		s = strings.ReplaceAll(s, "\\", "\\\\")
		s = strings.ReplaceAll(s, "\"", "\\\"")
		s = strings.ReplaceAll(s, "\n", "\\n")
		return "\"" + s + "\""
	}
	return it.toStrS(v, seen)
}

// maxShowDepth: lồng sâu hơn mức này thì in [...] để không tràn ngăn xếp.
const maxShowDepth = 1000

// ---------------------------------------------------------------- So sánh
func equals(a, b Value) bool { return equalsS(a, b, nil) }

type cmpPair struct{ a, b Value }

// equalsS so sánh có nhớ các cặp danh sách / từ điển đang so dở: gặp lại cùng cặp thì coi
// là bằng nhau (cấu trúc vòng không còn làm sập chương trình).
func equalsS(a, b Value, seen []cmpPair) bool {
	if x, ok := a.(bool); ok {
		y, ok2 := b.(bool)
		return ok2 && x == y
	}
	if _, ok := b.(bool); ok {
		return false
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case int64:
		switch y := b.(type) {
		case int64:
			return x == y
		case float64:
			return float64(x) == y
		}
		return false
	case float64:
		switch y := b.(type) {
		case int64:
			return x == float64(y)
		case float64:
			return x == y
		case *big.Int:
			f, ok := toFloat(y)
			return ok && f == x
		}
		return false
	case *big.Int:
		switch y := b.(type) {
		case *big.Int:
			return x.Cmp(y) == 0
		case float64:
			f, ok := toFloat(x)
			return ok && f == y
		}
		return false
	case *List:
		y, ok := b.(*List)
		if !ok || x.dai() != y.dai() {
			return false
		}
		if x == y {
			return true
		}
		p := cmpPair{x, y}
		for _, q := range seen {
			if q == p {
				return true
			}
		}
		if len(seen) > maxShowDepth {
			return false
		}
		seen = append(seen, p)
		for i, n := 0, x.dai(); i < n; i++ {
			if !equalsS(x.lay(i, nil), y.lay(i, nil), seen) {
				return false
			}
		}
		return true
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || x.size() != y.size() {
			return false
		}
		if x == y {
			return true
		}
		p := cmpPair{x, y}
		for _, q := range seen {
			if q == p {
				return true
			}
		}
		if len(seen) > maxShowDepth {
			return false
		}
		seen = append(seen, p)
		for i, k := range x.keys {
			v2, found, _ := y.get(k)
			if !found || !equalsS(x.vals[i], v2, seen) {
				return false
			}
		}
		return true
	case *EnumVal:
		y, ok := b.(*EnumVal)
		return ok && enumEquals(x, y, seen)
	}
	return a == b
}

// cmpNum so sánh hai số: -1, 0, 1.
func cmpNum(a, b Value) int {
	switch x := a.(type) {
	case int64:
		switch y := b.(type) {
		case int64:
			if x < y {
				return -1
			} else if x > y {
				return 1
			}
			return 0
		case *big.Int:
			return -y.Sign()
		case float64:
			return cmpF(float64(x), y)
		}
	case *big.Int:
		switch y := b.(type) {
		case int64:
			return x.Sign()
		case *big.Int:
			return x.Cmp(y)
		case float64:
			f, _ := new(big.Float).SetInt(x).Float64()
			return cmpF(f, y)
		}
	case float64:
		switch y := b.(type) {
		case int64:
			return cmpF(x, float64(y))
		case *big.Int:
			f, _ := new(big.Float).SetInt(y).Float64()
			return cmpF(x, f)
		case float64:
			return cmpF(x, y)
		}
	}
	return 0
}

func cmpF(a, b float64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}

// compareValues dùng cho sắp xếp / lớn nhất / nhỏ nhất: số với số, chuỗi với chuỗi, danh sách với danh sách.
func compareValues(a, b Value) (int, bool) { return compareValuesD(a, b, 0) }

func compareValuesD(a, b Value, depth int) (int, bool) {
	if depth > maxShowDepth {
		return 0, false
	}
	if isNum(a) && isNum(b) {
		return cmpNum(a, b), true
	}
	if x, ok := a.(bool); ok {
		var xi Value = int64(0)
		if x {
			xi = int64(1)
		}
		switch y := b.(type) {
		case bool:
			var yi Value = int64(0)
			if y {
				yi = int64(1)
			}
			return cmpNum(xi, yi), true
		default:
			if isNum(b) {
				return cmpNum(xi, b), true
			}
		}
		return 0, false
	}
	if isNum(a) {
		if y, ok := b.(bool); ok {
			var yi Value = int64(0)
			if y {
				yi = int64(1)
			}
			return cmpNum(a, yi), true
		}
		return 0, false
	}
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		if !ok {
			return 0, false
		}
		return strings.Compare(x, y), true
	case *List:
		y, ok := b.(*List)
		if !ok {
			return 0, false
		}
		for i := 0; i < len(x.ds()) && i < len(y.ds()); i++ {
			if equals(x.ds()[i], y.ds()[i]) {
				continue
			}
			return compareValuesD(x.ds()[i], y.ds()[i], depth+1)
		}
		return cmpInt(len(x.ds()), len(y.ds())), true
	}
	return 0, false
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}

func truthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		return len(x) > 0
	case *List:
		return len(x.ds()) > 0
	case *Dict:
		return x.size() > 0
	}
	return true
}

// ---------------------------------------------------------------- Chuỗi theo ký tự (rune)
func runeLen(s string) int { return utf8.RuneCountInString(s) }

// runeAt trả về ký tự thứ i (đã chuẩn hóa chỉ số) của chuỗi.
func runeAt(s string, i int) string {
	n := 0
	for pos, r := range s {
		if n == i {
			return s[pos : pos+utf8.RuneLen(r)]
		}
		n++
	}
	return ""
}

// pyFloatRepr giống repr(float) của Python (dùng cho JSON).
func pyFloatRepr(f float64) string {
	if f != f {
		return "NaN"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // d.ddde±XX
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}
	ePos := strings.IndexByte(s, 'e')
	mant, expS := s[:ePos], s[ePos+1:]
	exp10, _ := strconv.Atoi(expS)
	digits := strings.Replace(mant, ".", "", 1)
	var out string
	if exp10 <= -5 || exp10 >= 16 {
		out = digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		sign := "+"
		if exp10 < 0 {
			sign = "-"
			exp10 = -exp10
		}
		out += fmt.Sprintf("e%s%02d", sign, exp10)
	} else if exp10 >= 0 {
		if len(digits) <= exp10+1 {
			out = digits + strings.Repeat("0", exp10+1-len(digits)) + ".0"
		} else {
			out = digits[:exp10+1] + "." + digits[exp10+1:]
		}
	} else {
		out = "0." + strings.Repeat("0", -exp10-1) + digits
	}
	if neg {
		out = "-" + out
	}
	return out
}
