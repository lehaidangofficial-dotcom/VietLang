//go:build windows || linux || darwin

package main

// Gọi hàm trong thư viện C (FFI) trên Windows (.dll), Linux (.so) và macOS (.dylib),
// không cần cgo (dùng github.com/ebitengine/purego).
//
// Cách cũ (giữ nguyên):   gọi_dll(k, "GetTickCount")  — tham số nguyên / con trỏ / chuỗi
// Cách mới, có kiểu:
//   đặt m = nạp_thư_viện("m")
//   đặt sin = hàm_c(m, "sin", ["thực"], "thực")
//   in(sin(1.0))
//   đặt Điểm = cấu_trúc_c("Điểm", ["x: nguyên32", "y: nguyên32"])
//   đặt so_sánh = gọi_lại(hàm(a, b) ... hết, ["con_trỏ", "con_trỏ"], "nguyên32")

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ---------------------------------------------------------------- Thư viện
type DLL struct {
	name   string
	handle uintptr
	procs  map[string]uintptr
}

func (d *DLL) extType() string          { return "thư_viện_dll" }
func (d *DLL) extStr(it *Interp) string { return "<dll " + d.name + ">" }

func (d *DLL) tim(it *Interp, fname string) uintptr {
	if p, ok := d.procs[fname]; ok {
		return p
	}
	p, err := ffiTim(d.handle, fname)
	if err != nil || p == 0 {
		it.bfail("DLL '%s' không có hàm '%s'", d.name, fname)
	}
	d.procs[fname] = p
	return p
}

// ---------------------------------------------------------------- Kiểu C
const (
	ckI8 = iota
	ckI16
	ckI32
	ckI64
	ckU8
	ckU16
	ckU32
	ckU64
	ckF32
	ckF64
	ckPtr   // con trỏ: số nguyên, mảng_số, cấu trúc, hàm gọi lại, chuỗi
	ckStr   // char* UTF-8; trả về thì đọc thành chuỗi
	ckStr16 // wchar_t* UTF-16 (Windows)
	ckBool  // bool của C (1 byte)
	ckVoid
	ckStruct
	ckArray // chỉ dùng làm trường của cấu trúc: "nguyên8[16]"
)

type ctype struct {
	kind  int
	ten   string
	size  uintptr
	align uintptr
	st    *CStruct
	elem  *ctype
	n     int
}

var ctypeTheoTen = map[string]*ctype{}

func init() {
	them := func(kind int, size uintptr, names ...string) {
		for _, n := range names {
			ct := &ctype{kind: kind, ten: names[0], size: size, align: size}
			ctypeTheoTen[n] = ct
			ctypeTheoTen[boDau(n)] = ct
		}
	}
	ps := unsafe.Sizeof(uintptr(0))
	them(ckI8, 1, "nguyên8", "char")
	them(ckI16, 2, "nguyên16", "short")
	them(ckI32, 4, "nguyên32", "nguyên", "int")
	them(ckI64, 8, "nguyên64", "long long", "int64")
	them(ckU8, 1, "không_dấu8", "byte", "uint8")
	them(ckU16, 2, "không_dấu16", "uint16")
	them(ckU32, 4, "không_dấu32", "uint32")
	them(ckU64, 8, "không_dấu64", "uint64")
	them(ckF32, 4, "thực32", "float")
	them(ckF64, 8, "thực64", "thực", "double")
	them(ckPtr, ps, "con_trỏ", "void*")
	them(ckStr, ps, "chuỗi", "char*")
	them(ckStr16, ps, "chuỗi16", "wchar_t*")
	them(ckBool, 1, "logic", "bool")
	them(ckVoid, 0, "rỗng", "void")
	// size_t, long: theo hệ điều hành
	them(ckU64, 8, "kích_thước", "size_t")
	if ps == 4 {
		them(ckU32, 4, "kích_thước", "size_t")
	}
	if runtime.GOOS == "windows" || ps == 4 {
		them(ckI32, 4, "dài", "long")
	} else {
		them(ckI64, 8, "dài", "long")
	}
}

// boDau bỏ dấu tiếng Việt để "nguyen32" cũng dùng được.
func boDau(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteString(boDauRune(r))
	}
	return b.String()
}

func boDauRune(r rune) string {
	const co = "àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ"
	const khong = "aaaaaaaaaaaaaaaaaeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyyd"
	i := 0
	for _, c := range co {
		if c == r {
			return string(khong[i])
		}
		i++
	}
	return string(r)
}

func (it *Interp) ctypeOf(v Value, ten string, choTruong bool) *ctype {
	switch x := v.(type) {
	case *CStruct:
		return &ctype{kind: ckStruct, ten: x.ten, size: x.size, align: x.align, st: x}
	case string:
		s := strings.TrimSpace(x)
		if choTruong && strings.HasSuffix(s, "]") {
			if i := strings.LastIndex(s, "["); i > 0 {
				n, err := strconv.Atoi(strings.TrimSpace(s[i+1 : len(s)-1]))
				if err != nil || n <= 0 || n > 1<<20 {
					it.bfail("'%s': độ dài mảng không hợp lệ trong '%s'", ten, s)
				}
				e := it.ctypeOf(strings.TrimSpace(s[:i]), ten, false)
				if e.kind == ckVoid {
					it.bfail("'%s': mảng không thể có phần tử 'rỗng'", ten)
				}
				return &ctype{kind: ckArray, ten: s, size: e.size * uintptr(n), align: e.align, elem: e, n: n}
			}
		}
		if ct, ok := ctypeTheoTen[s]; ok {
			return ct
		}
		if ct, ok := ctypeTheoTen[boDau(s)]; ok {
			return ct
		}
		it.bfail("'%s': không biết kiểu C '%s' (dùng nguyên8/16/32/64, không_dấu8/16/32/64, thực32, thực64, con_trỏ, chuỗi, chuỗi16, logic, kích_thước, dài, rỗng, hoặc một cấu_trúc_c)", ten, s)
	}
	it.bfail("'%s': kiểu C phải là chuỗi tên kiểu hoặc cấu_trúc_c, nhưng gặp %s", ten, loai(v))
	return nil
}

// goType: kiểu Go dùng cho purego (khi gọi hàm C).
func (ct *ctype) goType() reflect.Type {
	switch ct.kind {
	case ckI8:
		return reflect.TypeOf(int8(0))
	case ckI16:
		return reflect.TypeOf(int16(0))
	case ckI32:
		return reflect.TypeOf(int32(0))
	case ckI64:
		return reflect.TypeOf(int64(0))
	case ckU8:
		return reflect.TypeOf(uint8(0))
	case ckU16:
		return reflect.TypeOf(uint16(0))
	case ckU32:
		return reflect.TypeOf(uint32(0))
	case ckU64:
		return reflect.TypeOf(uint64(0))
	case ckF32:
		return reflect.TypeOf(float32(0))
	case ckF64:
		return reflect.TypeOf(float64(0))
	case ckBool:
		return reflect.TypeOf(false)
	case ckStruct:
		return ct.st.goType()
	case ckArray:
		return reflect.ArrayOf(ct.n, ct.elem.goType())
	}
	return reflect.TypeOf(uintptr(0))
}

// ---------------------------------------------------------------- Cấu trúc
type cfield struct {
	ten string
	ct  *ctype
	off uintptr
}

type CStruct struct {
	ten    string
	fields []cfield
	byName map[string]int
	size   uintptr
	align  uintptr
	gt     reflect.Type
}

func (s *CStruct) extType() string          { return "cấu_trúc_c" }
func (s *CStruct) extStr(it *Interp) string { return "<cấu_trúc_c " + s.ten + ">" }

func (s *CStruct) goType() reflect.Type {
	if s.gt == nil {
		fs := make([]reflect.StructField, len(s.fields))
		for i, f := range s.fields {
			fs[i] = reflect.StructField{Name: "F" + strconv.Itoa(i), Type: f.ct.goType()}
		}
		s.gt = reflect.StructOf(fs)
	}
	return s.gt
}

// khopGo: bố cục của kiểu Go trùng với bố cục C đã tính (để truyền theo giá trị).
func (s *CStruct) khopGo() bool {
	t := s.goType()
	if t.Size() != s.size {
		return false
	}
	for i, f := range s.fields {
		if t.Field(i).Offset != f.off {
			return false
		}
		if f.ct.kind == ckStruct && !f.ct.st.khopGo() {
			return false
		}
	}
	return true
}

func (s *CStruct) truong(it *Interp, name string) *cfield {
	if i, ok := s.byName[name]; ok {
		return &s.fields[i]
	}
	if i, ok := s.byName[boDau(name)]; ok {
		return &s.fields[i]
	}
	return nil
}

func (s *CStruct) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	switch boDau(name) {
	case "co", "kich_thuoc":
		return int64(s.size), true
	}
	return nil, false
}

// callable: Điểm(1, 2) tạo một giá trị cấu trúc mới.
func (s *CStruct) extCall(it *Interp, args []Value, line int) Value {
	if len(args) > len(s.fields) {
		it.fail(line, "Cấu trúc '%s' có %d trường nhưng được truyền %d giá trị", s.ten, len(s.fields), len(args))
	}
	v := newCStructVal(s)
	for i, a := range args {
		v.datTruong(it, &s.fields[i], a, line)
	}
	return v
}

type CStructVal struct {
	t    *CStruct
	buf  []uint64 // giữ căn lề 8 byte
	base unsafe.Pointer
	keep []interface{}
	cha  *CStructVal // cấu trúc lồng: dùng chung bộ nhớ với cấu trúc cha
}

func newCStructVal(s *CStruct) *CStructVal {
	n := (s.size + 7) / 8
	if n == 0 {
		n = 1
	}
	buf := make([]uint64, n)
	return &CStructVal{t: s, buf: buf, base: unsafe.Pointer(&buf[0])}
}

func (v *CStructVal) goc() *CStructVal {
	for v.cha != nil {
		v = v.cha
	}
	return v
}

func (v *CStructVal) bytes() []byte { return unsafe.Slice((*byte)(v.base), v.t.size) }

func (v *CStructVal) extType() string { return v.t.ten }
func (v *CStructVal) extStr(it *Interp) string {
	var b strings.Builder
	b.WriteString(v.t.ten + "(")
	for i := range v.t.fields {
		if i > 0 {
			b.WriteString(", ")
		}
		f := &v.t.fields[i]
		b.WriteString(f.ten + "=")
		b.WriteString(it.toRepr(v.layTruong(it, f)))
	}
	b.WriteString(")")
	return b.String()
}

func (v *CStructVal) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	if f := v.t.truong(it, name); f != nil {
		return v.layTruong(it, f), true
	}
	return nil, false
}

func (v *CStructVal) extSetAttr(it *Interp, name string, val Value, line int) bool {
	f := v.t.truong(it, name)
	if f == nil {
		return false
	}
	v.datTruong(it, f, val, line)
	return true
}

func (v *CStructVal) layTruong(it *Interp, f *cfield) Value {
	p := unsafe.Add(v.base, f.off)
	switch f.ct.kind {
	case ckStruct:
		return &CStructVal{t: f.ct.st, base: p, cha: v}
	case ckArray:
		return &CArrayView{ct: f.ct, base: p, cha: v}
	}
	return docGiaTri(p, f.ct)
}

func (v *CStructVal) datTruong(it *Interp, f *cfield, val Value, line int) {
	p := unsafe.Add(v.base, f.off)
	root := v.goc()
	switch f.ct.kind {
	case ckStruct:
		src, ok := val.(*CStructVal)
		if !ok || src.t != f.ct.st {
			it.fail(line, "Trường '%s' cần cấu trúc '%s', nhưng gặp %s", f.ten, f.ct.st.ten, loai(val))
		}
		copy(unsafe.Slice((*byte)(p), f.ct.size), src.bytes())
		root.keep = append(root.keep, src.goc().keep...)
		return
	case ckArray:
		av := &CArrayView{ct: f.ct, base: p, cha: v}
		items := it.danhSachGiaTri(val, line)
		if len(items) > f.ct.n {
			it.fail(line, "Trường '%s' chỉ chứa %d phần tử, nhưng gặp %d", f.ten, f.ct.n, len(items))
		}
		for i, x := range items {
			av.extSet(it, i, x, line)
		}
		return
	}
	it.ghiGiaTri(p, f.ct, val, &root.keep, "trường '"+f.ten+"'")
}

func (it *Interp) danhSachGiaTri(v Value, line int) []Value {
	switch x := v.(type) {
	case *List:
		return x.items
	case extIndexable:
		out := make([]Value, x.extLen())
		for i := range out {
			out[i] = x.extGet(it, i, line)
		}
		return out
	case string:
		out := []Value{}
		for _, b := range []byte(x) {
			out = append(out, int64(b))
		}
		return out
	}
	it.fail(line, "Cần danh sách, nhưng gặp %s", loai(v))
	return nil
}

// CArrayView: mảng nằm trong một cấu trúc (dùng chung bộ nhớ).
type CArrayView struct {
	ct   *ctype
	base unsafe.Pointer
	cha  *CStructVal
}

func (a *CArrayView) extType() string { return "mảng_c" }
func (a *CArrayView) extStr(it *Interp) string {
	parts := make([]string, a.ct.n)
	for i := range parts {
		parts[i] = it.toRepr(a.extGet(it, i, 0))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
func (a *CArrayView) extLen() int { return a.ct.n }
func (a *CArrayView) extGet(it *Interp, i int, line int) Value {
	return docGiaTri(unsafe.Add(a.base, uintptr(i)*a.ct.elem.size), a.ct.elem)
}
func (a *CArrayView) extSet(it *Interp, i int, v Value, line int) {
	if i < 0 || i >= a.ct.n {
		it.fail(line, "Chỉ số %d nằm ngoài mảng C (độ dài %d)", i, a.ct.n)
	}
	root := a.cha.goc()
	it.ghiGiaTri(unsafe.Add(a.base, uintptr(i)*a.ct.elem.size), a.ct.elem, v, &root.keep, "phần tử mảng")
}

// ---------------------------------------------------------------- Đọc / ghi giá trị C
func docGiaTri(p unsafe.Pointer, ct *ctype) Value {
	switch ct.kind {
	case ckI8:
		return int64(*(*int8)(p))
	case ckI16:
		return int64(*(*int16)(p))
	case ckI32:
		return int64(*(*int32)(p))
	case ckI64:
		return *(*int64)(p)
	case ckU8:
		return int64(*(*uint8)(p))
	case ckU16:
		return int64(*(*uint16)(p))
	case ckU32:
		return int64(*(*uint32)(p))
	case ckU64:
		u := *(*uint64)(p)
		if u > math.MaxInt64 {
			return new(big.Int).SetUint64(u)
		}
		return int64(u)
	case ckF32:
		return float64(*(*float32)(p))
	case ckF64:
		return *(*float64)(p)
	case ckBool:
		return *(*uint8)(p) != 0
	case ckStr:
		return docChuoiC(*(*uintptr)(p), false)
	case ckStr16:
		return docChuoiC(*(*uintptr)(p), true)
	}
	return int64(*(*uintptr)(p))
}

func docChuoiC(ptr uintptr, wide bool) Value {
	if ptr == 0 {
		return nil
	}
	const max = 1 << 24
	if wide {
		var u []uint16
		for i := 0; i < max; i++ {
			c := *(*uint16)(ptrAt(ptr + uintptr(i*2)))
			if c == 0 {
				break
			}
			u = append(u, c)
		}
		return string(utf16.Decode(u))
	}
	var b []byte
	for i := 0; i < max; i++ {
		c := *(*byte)(ptrAt(ptr + uintptr(i)))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}

func (it *Interp) soNguyenC(v Value, ten string) uint64 {
	switch x := v.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case int64:
		return uint64(x)
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) && !math.IsNaN(x) {
			if x >= 0 {
				return uint64(x)
			}
			return uint64(int64(x))
		}
		it.bfail("%s cần số nguyên, nhưng gặp số thực %s", ten, it.toStr(x))
	case *big.Int:
		if x.IsUint64() {
			return x.Uint64()
		}
		if x.IsInt64() {
			return uint64(x.Int64())
		}
		it.bfail("%s: số %s quá lớn cho kiểu C", ten, x.String())
	}
	it.bfail("%s cần số nguyên, nhưng gặp %s", ten, loai(v))
	return 0
}

func (it *Interp) soThucC(v Value, ten string) float64 {
	if f, ok := toFloat(v); ok {
		return f
	}
	it.bfail("%s cần số, nhưng gặp %s", ten, loai(v))
	return 0
}

// conTroC: địa chỉ của giá trị, giữ giá trị sống trong keep.
func (it *Interp) conTroC(v Value, wide bool, keep *[]interface{}, ten string) uintptr {
	switch x := v.(type) {
	case nil:
		return 0
	case string:
		if wide {
			u := utf16.Encode([]rune(x + "\x00"))
			*keep = append(*keep, u)
			return uintptr(unsafe.Pointer(&u[0]))
		}
		b := append([]byte(x), 0)
		*keep = append(*keep, b)
		return uintptr(unsafe.Pointer(&b[0]))
	case *NumArray:
		if x.extLen() == 0 {
			return 0
		}
		*keep = append(*keep, x)
		switch x.kind {
		case kByte:
			return uintptr(unsafe.Pointer(&x.b[0]))
		case kInt16:
			return uintptr(unsafe.Pointer(&x.i16[0]))
		case kInt32:
			return uintptr(unsafe.Pointer(&x.i32[0]))
		case kInt64:
			return uintptr(unsafe.Pointer(&x.i64[0]))
		case kFloat32:
			return uintptr(unsafe.Pointer(&x.f32[0]))
		default:
			return uintptr(unsafe.Pointer(&x.f64[0]))
		}
	case *CStructVal:
		*keep = append(*keep, x.goc())
		return uintptr(x.base)
	case *CArrayView:
		*keep = append(*keep, x.cha.goc())
		return uintptr(x.base)
	case *CCallback:
		return x.addr
	case *Func, *Bound:
		it.bfail("%s: muốn truyền hàm VietLang cho C, hãy bọc bằng gọi_lại(hàm, [kiểu tham số], kiểu trả về)", ten)
	}
	n := it.soNguyenC(v, ten)
	p, ok := soThanhConTro(n)
	if !ok {
		it.bfail("%s: số %d quá lớn cho con trỏ", ten, n)
	}
	return p
}

// soNguyenCVua: số nguyên vừa với kiểu C rộng 'bit' bit (nhận cả dạng có dấu lẫn không dấu),
// báo lỗi thay vì cắt bớt lặng lẽ.
func (it *Interp) soNguyenCVua(v Value, ten string, bit int, ct *ctype) int64 {
	s := int64(it.soNguyenC(v, ten))
	var nho, lon int64
	switch bit {
	case 8:
		nho, lon = math.MinInt8, math.MaxUint8
	case 16:
		nho, lon = math.MinInt16, math.MaxUint16
	default:
		nho, lon = math.MinInt32, math.MaxUint32
	}
	if s < nho || s > lon {
		it.bfail("%s: số %s không vừa kiểu C '%s'", ten, it.toStr(v), ct.ten)
	}
	return s
}

func (it *Interp) ghiGiaTri(p unsafe.Pointer, ct *ctype, v Value, keep *[]interface{}, ten string) {
	switch ct.kind {
	case ckI8, ckU8:
		s := it.soNguyenCVua(v, ten, 8, ct)
		if s > math.MaxUint8 || s < math.MinInt8 {
			return
		}
		*(*uint8)(p) = uint8(s)
	case ckI16, ckU16:
		s := it.soNguyenCVua(v, ten, 16, ct)
		if s > math.MaxUint16 || s < math.MinInt16 {
			return
		}
		*(*uint16)(p) = uint16(s)
	case ckI32, ckU32:
		s := it.soNguyenCVua(v, ten, 32, ct)
		if s > math.MaxUint32 || s < math.MinInt32 {
			return
		}
		*(*uint32)(p) = uint32(s)
	case ckI64, ckU64:
		*(*uint64)(p) = it.soNguyenC(v, ten)
	case ckF32:
		*(*float32)(p) = float32(it.soThucC(v, ten))
	case ckF64:
		*(*float64)(p) = it.soThucC(v, ten)
	case ckBool:
		if truthy(v) {
			*(*uint8)(p) = 1
		} else {
			*(*uint8)(p) = 0
		}
	case ckPtr, ckStr, ckStr16:
		*(*uintptr)(p) = it.conTroC(v, ct.kind == ckStr16, keep, ten)
	default:
		it.bfail("%s: không ghi được kiểu '%s'", ten, ct.ten)
	}
}

// ---------------------------------------------------------------- Hàm C có kiểu
type ffiLoiGoiLai struct{ r interface{} }

// Trạng thái FFI của chương trình chính (mỗi luồng riêng có bộ của mình trong theGioi).
var ffiDangGoi int32         // số lời gọi C đang chạy
var ffiLoiCho []ffiLoiGoiLai // lỗi xảy ra trong hàm gọi lại, báo lại khi lời gọi C trả về (giữ khóa gil)

// ffiTT: trạng thái FFI của thế giới chứa it (chỉ dùng khi giữ khóa của thế giới đó,
// trừ dangGoi đọc/ghi bằng atomic).
func (it *Interp) ffiTT() (dangGoi *int32, loiCho *[]ffiLoiGoiLai, ranh *[]*Interp) {
	if t := it.tg; t != nil {
		return &t.ffiDangGoi, &t.ffiLoiCho, &t.goiLaiRanh
	}
	return &ffiDangGoi, &ffiLoiCho, &goiLaiRanh
}

// goiC: chạy f (lời gọi C) khi đã nhả khóa toàn cục để hàm gọi lại chạy được, rồi
// báo lại lỗi (nếu có) xảy ra trong hàm gọi lại.
func (it *Interp) goiC(f func()) {
	dangGoi, loiCho, _ := it.ffiTT()
	k := it.khoa()
	atomic.AddInt32(dangGoi, 1)
	var loiGo interface{}
	func() {
		k.Unlock()
		defer func() {
			loiGo = recover()
			k.Lock()
			atomic.AddInt32(dangGoi, -1)
		}()
		f()
	}()
	if loiGo != nil {
		it.bfail("Lỗi khi gọi hàm C: %v", loiGo)
	}
	if len(*loiCho) > 0 {
		e := (*loiCho)[0]
		*loiCho = nil
		panic(e.r)
	}
}

func (it *Interp) hamC(d *DLL, fname string, ptypes []*ctype, rtype *ctype) *Builtin {
	addr := d.tim(it, fname)
	in := make([]reflect.Type, len(ptypes))
	for i, ct := range ptypes {
		if ct.kind == ckVoid || ct.kind == ckArray {
			it.bfail("'hàm_c': tham số %d không thể có kiểu '%s'", i+1, ct.ten)
		}
		if ct.kind == ckStruct && !ct.st.khopGo() {
			it.bfail("'hàm_c': cấu trúc '%s' không truyền theo giá trị được trên máy này; hãy truyền con_trỏ", ct.st.ten)
		}
		in[i] = ct.goType()
	}
	var out []reflect.Type
	if rtype.kind != ckVoid {
		if rtype.kind == ckArray {
			it.bfail("'hàm_c': kiểu trả về không thể là mảng")
		}
		if rtype.kind == ckStruct && !rtype.st.khopGo() {
			it.bfail("'hàm_c': cấu trúc '%s' không trả về theo giá trị được trên máy này", rtype.st.ten)
		}
		out = []reflect.Type{rtype.goType()}
	}
	ft := reflect.FuncOf(in, out, false)
	fp := reflect.New(ft)
	func() {
		defer func() {
			if r := recover(); r != nil {
				it.bfail("'hàm_c': không tạo được hàm '%s': %v", fname, r)
			}
		}()
		purego.RegisterFunc(fp.Interface(), addr)
	}()
	fn := fp.Elem()
	ten := fname
	return &Builtin{name: fname, lo: len(ptypes), hi: len(ptypes), fn: func(it *Interp, a []Value) Value {
		var keep []interface{}
		args := make([]reflect.Value, len(ptypes))
		for i, ct := range ptypes {
			tt := fmt.Sprintf("'%s' tham số %d", ten, i+1)
			switch ct.kind {
			case ckStruct:
				sv, ok := a[i].(*CStructVal)
				if !ok || sv.t != ct.st {
					it.bfail("%s cần cấu trúc '%s', nhưng gặp %s", tt, ct.st.ten, loai(a[i]))
				}
				rv := reflect.New(in[i]).Elem()
				copy(unsafe.Slice((*byte)(rv.Addr().UnsafePointer()), ct.size), sv.bytes())
				keep = append(keep, sv.goc())
				args[i] = rv
			case ckF32, ckF64:
				args[i] = reflect.ValueOf(it.soThucC(a[i], tt)).Convert(in[i])
			case ckBool:
				args[i] = reflect.ValueOf(truthy(a[i]))
			case ckPtr, ckStr, ckStr16:
				args[i] = reflect.ValueOf(it.conTroC(a[i], ct.kind == ckStr16, &keep, tt))
			default:
				u := it.soNguyenC(a[i], tt)
				rv := reflect.New(in[i]).Elem()
				switch ct.kind {
				case ckI8, ckI16, ckI32, ckI64:
					rv.SetInt(int64(u))
				default:
					rv.SetUint(u)
				}
				args[i] = rv
			}
		}
		var res []reflect.Value
		it.goiC(func() { res = fn.Call(args) })
		runtime.KeepAlive(keep)
		if rtype.kind == ckVoid {
			return nil
		}
		r := res[0]
		switch rtype.kind {
		case ckStruct:
			sv := newCStructVal(rtype.st)
			tmp := reflect.New(r.Type())
			tmp.Elem().Set(r)
			copy(sv.bytes(), unsafe.Slice((*byte)(tmp.UnsafePointer()), rtype.size))
			return sv
		case ckF32, ckF64:
			return r.Float()
		case ckBool:
			return r.Bool()
		case ckI8, ckI16, ckI32, ckI64:
			return r.Int()
		case ckStr:
			return docChuoiC(uintptr(r.Uint()), false)
		case ckStr16:
			return docChuoiC(uintptr(r.Uint()), true)
		}
		u := r.Uint()
		if u > math.MaxInt64 && rtype.kind == ckU64 {
			return new(big.Int).SetUint64(u)
		}
		return int64(u)
	}}
}

// ---------------------------------------------------------------- Hàm gọi lại (callback)
type CCallback struct {
	addr uintptr
	ten  string
}

func (c *CCallback) extType() string          { return "hàm_gọi_lại" }
func (c *CCallback) extStr(it *Interp) string { return "<hàm_gọi_lại " + c.ten + ">" }

var goiLaiDaTao = map[string]*CCallback{}
var goiLaiMu sync.Mutex  // bảo vệ goiLaiDaTao (các luồng riêng tạo hàm gọi lại song song)
var goiLaiRanh []*Interp // bộ thông dịch con dùng lại cho hàm gọi lại (chỉ dùng khi giữ gil)

func (it *Interp) goiLai(f Value, ptypes []*ctype, rtype *ctype) *CCallback {
	switch f.(type) {
	case *Func, *Bound, *Builtin:
	default:
		it.bfail("'gọi_lại' cần một hàm, nhưng gặp %s", loai(f))
	}
	win := runtime.GOOS == "windows"
	ky := ""
	if fn, ok := f.(*Func); ok {
		ky = fmt.Sprintf("%p@%p", fn, it.tg)
		for _, ct := range ptypes {
			ky += "|" + ct.ten
		}
		ky += ">" + rtype.ten
		goiLaiMu.Lock()
		c, ok := goiLaiDaTao[ky]
		goiLaiMu.Unlock()
		if ok {
			return c
		}
	}
	in := make([]reflect.Type, len(ptypes))
	for i, ct := range ptypes {
		switch ct.kind {
		case ckVoid, ckArray, ckStruct:
			it.bfail("'gọi_lại': tham số %d không thể có kiểu '%s' (cấu trúc hãy nhận bằng con_trỏ)", i+1, ct.ten)
		case ckF32, ckF64:
			if win {
				it.bfail("'gọi_lại': trên Windows hàm gọi lại chưa nhận được số thực; hãy dùng con_trỏ tới số thực")
			}
		}
		if win {
			in[i] = reflect.TypeOf(uintptr(0))
		} else {
			in[i] = ct.goType()
		}
	}
	var out []reflect.Type
	switch rtype.kind {
	case ckF32, ckF64, ckStruct, ckArray, ckStr16:
		it.bfail("'gọi_lại': hàm gọi lại chưa trả về được kiểu '%s'; hãy ghi kết quả qua con_trỏ", rtype.ten)
	case ckStr:
		it.bfail("'gọi_lại': hàm gọi lại không trả về chuỗi được (bộ nhớ sẽ bị thu hồi); hãy dùng con_trỏ")
	case ckVoid:
		if win {
			out = []reflect.Type{reflect.TypeOf(uintptr(0))}
		}
	default:
		if win {
			out = []reflect.Type{reflect.TypeOf(uintptr(0))}
		} else {
			out = []reflect.Type{rtype.goType()}
		}
	}
	ft := reflect.FuncOf(in, out, false)
	line := it.callLine
	k := it.khoa()
	dangGoi, loiCho, ranh := it.ffiTT()
	impl := reflect.MakeFunc(ft, func(args []reflect.Value) (ret []reflect.Value) {
		k.Lock()
		defer k.Unlock()
		var child *Interp
		if n := len(*ranh); n > 0 {
			child, *ranh = (*ranh)[n-1], (*ranh)[:n-1]
		} else {
			child = it.newChild()
		}
		ret = make([]reflect.Value, len(out))
		for i := range out {
			ret[i] = reflect.Zero(out[i])
		}
		defer func() {
			if r := recover(); r != nil {
				if atomic.LoadInt32(dangGoi) > 0 {
					*loiCho = append(*loiCho, ffiLoiGoiLai{r})
				} else {
					flushOut()
					switch x := r.(type) {
					case exitSignal:
						k.Unlock()
						osExit(x.code)
					case *VietError:
						fmt.Fprintln(os.Stderr, "Lỗi trong hàm gọi lại:", x.Error())
					default:
						fmt.Fprintln(os.Stderr, "Lỗi trong hàm gọi lại:", r)
					}
				}
				return
			}
			*ranh = append(*ranh, child)
		}()
		if len(*loiCho) > 0 && atomic.LoadInt32(dangGoi) > 0 {
			// đã có lỗi trong lời gọi C này: không chạy tiếp hàm VietLang nữa
			*ranh = append(*ranh, child)
			return ret
		}
		vals := make([]Value, len(args))
		for i, a := range args {
			vals[i] = giaTriGoiLai(a, ptypes[i])
		}
		r := child.call(f, vals, line)
		if len(out) == 1 && rtype.kind != ckVoid {
			var u uint64
			switch rtype.kind {
			case ckBool:
				if truthy(r) {
					u = 1
				}
			case ckPtr:
				var keep []interface{}
				u = uint64(child.conTroC(r, false, &keep, "giá trị trả về của hàm gọi lại"))
				if len(keep) > 0 {
					child.bfail("hàm gọi lại không trả về chuỗi / mảng / cấu trúc được (bộ nhớ sẽ bị thu hồi); hãy trả về số")
				}
			default:
				u = child.soNguyenC(r, "giá trị trả về của hàm gọi lại")
			}
			rv := reflect.New(out[0]).Elem()
			switch out[0].Kind() {
			case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				rv.SetInt(int64(u))
			case reflect.Bool:
				rv.SetBool(u != 0)
			default:
				if win && (rtype.kind == ckI8 || rtype.kind == ckI16 || rtype.kind == ckI32) {
					u = uint64(int64(u)) // giữ dấu khi mở rộng
				}
				rv.SetUint(u)
			}
			ret[0] = rv
		}
		return ret
	})
	var addr uintptr
	func() {
		defer func() {
			if r := recover(); r != nil {
				it.bfail("'gọi_lại': không tạo được hàm gọi lại: %v", r)
			}
		}()
		addr = purego.NewCallback(impl.Interface())
	}()
	c := &CCallback{addr: addr, ten: it.toStr(f)}
	if ky != "" {
		goiLaiMu.Lock()
		goiLaiDaTao[ky] = c
		goiLaiMu.Unlock()
	}
	return c
}

// giaTriGoiLai đổi tham số C (trong hàm gọi lại) thành giá trị VietLang.
func giaTriGoiLai(a reflect.Value, ct *ctype) Value {
	switch a.Kind() {
	case reflect.Float32, reflect.Float64:
		return a.Float()
	case reflect.Bool:
		return a.Bool()
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int()
	}
	u := a.Uint()
	switch ct.kind {
	case ckI8:
		return int64(int8(u))
	case ckI16:
		return int64(int16(u))
	case ckI32:
		return int64(int32(u))
	case ckI64:
		return int64(u)
	case ckU8:
		return int64(uint8(u))
	case ckU16:
		return int64(uint16(u))
	case ckU32:
		return int64(uint32(u))
	case ckBool:
		return uint8(u) != 0
	case ckStr:
		return docChuoiC(uintptr(u), false)
	case ckStr16:
		return docChuoiC(uintptr(u), true)
	case ckU64:
		if u > math.MaxInt64 {
			return new(big.Int).SetUint64(u)
		}
	}
	return int64(u)
}

// ---------------------------------------------------------------- Hàm có sẵn
func init() { extInstallers = append(extInstallers, installFFI) }

func (it *Interp) needDLL(v Value, ten string) *DLL {
	d, ok := v.(*DLL)
	if !ok {
		it.bfail("'%s' cần thư viện (từ nạp_thư_viện / nạp_dll) ở tham số đầu, nhưng gặp %s", ten, loai(v))
	}
	return d
}

func (it *Interp) dsKieuC(v Value, ten string) []*ctype {
	l, ok := v.(*List)
	if !ok {
		it.bfail("'%s' cần danh sách kiểu tham số, ví dụ [\"thực\", \"con_trỏ\"], nhưng gặp %s", ten, loai(v))
	}
	out := make([]*ctype, len(l.items))
	for i, x := range l.items {
		out[i] = it.ctypeOf(x, ten, false)
	}
	return out
}

func installFFI(it *Interp, reg regFn) {
	nap := func(ten string) func(it *Interp, a []Value) Value {
		return func(it *Interp, a []Value) Value {
			name := it.needStr(a[0], ten)
			h, err := ffiMo(name)
			if err != nil {
				it.bfail("Không nạp được DLL '%s': %v", name, err)
			}
			return &DLL{name: name, handle: h, procs: map[string]uintptr{}}
		}
	}
	reg("nạp_dll", 1, 1, nap("nạp_dll"))
	reg("nạp_thư_viện", 1, 1, nap("nạp_thư_viện"))
	reg("gọi_dll", 2, -1, func(it *Interp, a []Value) Value {
		d := it.needDLL(a[0], "gọi_dll")
		fname := it.needStr(a[1], "gọi_dll")
		p := d.tim(it, fname)
		wide := runtime.GOOS == "windows" && strings.HasSuffix(fname, "W")
		var keep []interface{}
		args := make([]uintptr, 0, len(a)-2)
		for _, v := range a[2:] {
			if _, ok := v.(float64); ok {
				it.bfail("'gọi_dll' chưa hỗ trợ tham số số thực; hãy dùng số nguyên, hoặc khai báo hàm bằng hàm_c(thư_viện, \"%s\", [kiểu...], kiểu_trả_về)", fname)
			}
			args = append(args, it.conTroC(v, wide, &keep, "'gọi_dll'"))
		}
		if len(args) > 15 {
			it.bfail("'gọi_dll' chỉ hỗ trợ tối đa 15 tham số")
		}
		var r uintptr
		it.goiC(func() { r = ffiGoiThuong(p, args) })
		runtime.KeepAlive(keep)
		return int64(r)
	})
	reg("hàm_c", 4, 4, func(it *Interp, a []Value) Value {
		d := it.needDLL(a[0], "hàm_c")
		fname := it.needStr(a[1], "hàm_c")
		return it.hamC(d, fname, it.dsKieuC(a[2], "hàm_c"), it.ctypeOf(a[3], "hàm_c", false))
	})
	reg("gọi_lại", 3, 3, func(it *Interp, a []Value) Value {
		return it.goiLai(a[0], it.dsKieuC(a[1], "gọi_lại"), it.ctypeOf(a[2], "gọi_lại", false))
	})
	reg("cấu_trúc_c", 2, 2, func(it *Interp, a []Value) Value {
		ten := it.needStr(a[0], "cấu_trúc_c")
		l, ok := a[1].(*List)
		if !ok || len(l.items) == 0 {
			it.bfail("'cấu_trúc_c' cần danh sách trường, ví dụ [\"x: nguyên32\", \"y: nguyên32\"]")
		}
		s := &CStruct{ten: ten, byName: map[string]int{}, align: 1}
		var off uintptr
		for _, x := range l.items {
			var tenT string
			var kieu Value
			switch f := x.(type) {
			case string:
				i := strings.Index(f, ":")
				if i <= 0 {
					it.bfail("'cấu_trúc_c': trường '%s' phải viết dạng \"tên: kiểu\"", f)
				}
				tenT, kieu = strings.TrimSpace(f[:i]), strings.TrimSpace(f[i+1:])
			case *List:
				if len(f.items) != 2 {
					it.bfail("'cấu_trúc_c': trường dạng danh sách phải là [tên, kiểu]")
				}
				tenT, kieu = it.needStr(f.items[0], "cấu_trúc_c"), f.items[1]
			default:
				it.bfail("'cấu_trúc_c': trường phải là chuỗi \"tên: kiểu\", nhưng gặp %s", loai(x))
			}
			ct := it.ctypeOf(kieu, "cấu_trúc_c", true)
			if ct.kind == ckVoid {
				it.bfail("'cấu_trúc_c': trường '%s' không thể có kiểu rỗng", tenT)
			}
			if _, trung := s.byName[tenT]; trung {
				it.bfail("'cấu_trúc_c': trường '%s' bị trùng", tenT)
			}
			if r := off % ct.align; r != 0 {
				off += ct.align - r
			}
			s.byName[tenT] = len(s.fields)
			if _, trung := s.byName[boDau(tenT)]; !trung {
				s.byName[boDau(tenT)] = len(s.fields)
			}
			s.fields = append(s.fields, cfield{ten: tenT, ct: ct, off: off})
			off += ct.size
			if ct.align > s.align {
				s.align = ct.align
			}
		}
		if r := off % s.align; r != 0 {
			off += s.align - r
		}
		s.size = off
		return s
	})
	reg("cỡ_c", 1, 1, func(it *Interp, a []Value) Value {
		return int64(it.ctypeOf(a[0], "cỡ_c", true).size)
	})
	reg("địa_chỉ", 1, 1, func(it *Interp, a []Value) Value {
		switch a[0].(type) {
		case *NumArray, *CStructVal, *CArrayView, *CCallback:
		default:
			it.bfail("'địa_chỉ' cần mảng_số, cấu trúc C hoặc hàm gọi lại, nhưng gặp %s", loai(a[0]))
		}
		var keep []interface{}
		return int64(it.conTroC(a[0], false, &keep, "'địa_chỉ'"))
	})
	reg("đọc_cấu_trúc", 2, 2, func(it *Interp, a []Value) Value {
		s, ok := a[0].(*CStruct)
		if !ok {
			it.bfail("'đọc_cấu_trúc' cần cấu_trúc_c ở tham số đầu, nhưng gặp %s", loai(a[0]))
		}
		p := uintptr(it.soNguyenC(a[1], "'đọc_cấu_trúc'"))
		if p == 0 {
			return nil
		}
		v := newCStructVal(s)
		copy(v.bytes(), unsafe.Slice((*byte)(ptrAt(p)), s.size))
		return v
	})
	reg("đọc_bộ_nhớ", 2, 3, func(it *Interp, a []Value) Value {
		p := uintptr(it.soNguyenC(a[0], "'đọc_bộ_nhớ'"))
		ct := it.ctypeOf(a[1], "đọc_bộ_nhớ", false)
		if ct.kind == ckVoid || ct.kind == ckStruct {
			it.bfail("'đọc_bộ_nhớ' đọc kiểu số / con_trỏ / chuỗi; cấu trúc hãy dùng đọc_cấu_trúc")
		}
		if p == 0 {
			it.bfail("'đọc_bộ_nhớ': con trỏ bằng 0")
		}
		i := 0
		if len(a) > 2 {
			i = it.needInt(a[2], "đọc_bộ_nhớ")
		}
		return docGiaTri(ptrAt(p+uintptr(i)*ct.size), ct)
	})
	reg("ghi_bộ_nhớ", 3, 4, func(it *Interp, a []Value) Value {
		p := uintptr(it.soNguyenC(a[0], "'ghi_bộ_nhớ'"))
		ct := it.ctypeOf(a[1], "ghi_bộ_nhớ", false)
		switch ct.kind {
		case ckVoid, ckStruct, ckStr, ckStr16:
			it.bfail("'ghi_bộ_nhớ' chỉ ghi kiểu số / logic / con_trỏ")
		}
		if p == 0 {
			it.bfail("'ghi_bộ_nhớ': con trỏ bằng 0")
		}
		i := 0
		if len(a) > 3 {
			i = it.needInt(a[3], "ghi_bộ_nhớ")
		}
		var keep []interface{}
		it.ghiGiaTri(ptrAt(p+uintptr(i)*ct.size), ct, a[2], &keep, "'ghi_bộ_nhớ'")
		if len(keep) > 0 {
			it.bfail("'ghi_bộ_nhớ' không ghi địa chỉ của chuỗi / mảng vào bộ nhớ C được (bộ nhớ đó sẽ bị thu hồi)")
		}
		return nil
	})
	reg("lỗi_hệ_thống", 0, 0, func(it *Interp, a []Value) Value {
		return ffiLoiHeThong(it)
	})
	reg("utf16_thành_chuỗi", 1, 1, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "utf16_thành_chuỗi")
		if arr.kind != kInt16 {
			it.bfail("'utf16_thành_chuỗi' cần mảng_số kiểu nguyên16")
		}
		u := make([]uint16, 0, len(arr.i16))
		for _, c := range arr.i16 {
			if c == 0 {
				break
			}
			u = append(u, uint16(c))
		}
		return string(utf16.Decode(u))
	})
	reg("đọc_chuỗi_con_trỏ", 1, 2, func(it *Interp, a []Value) Value {
		ptr, ok := a[0].(int64)
		if !ok || ptr == 0 {
			return nil
		}
		return docChuoiC(uintptr(ptr), len(a) > 1 && truthy(a[1]))
	})
}

// ptrAt biến một địa chỉ do thư viện C trả về (bộ nhớ ngoài Go) thành con trỏ.
// Viết qua biến trung gian để go vet không báo nhầm "possible misuse of unsafe.Pointer".
func ptrAt(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}
