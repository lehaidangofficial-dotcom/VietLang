package main

import (
	"strconv"
	"unsafe"
)

// Đóng hộp số nguyên/số thực theo từng lô nhỏ.
//
// Gán một int64 hoặc float64 vào interface thường tốn một lần cấp phát bộ nhớ (~25 ns).
// Ở đây ta cấp phát một lô 32 số một lúc rồi chia dần, nên mỗi lần chỉ tốn vài ns.
// Giá trị trong lô không bao giờ bị ghi đè sau khi đã trao ra ngoài.
// Nếu kiểm tra khởi động thấy cách này không hoạt động thì tự động quay về cách thường.

type eface struct {
	typ  unsafe.Pointer
	data unsafe.Pointer
}

const boxBatch = 32

var (
	fastBoxOK bool
	intTyp    unsafe.Pointer
	floatTyp  unsafe.Pointer
	strTyp    unsafe.Pointer
)

// hopSo: lô số đã cấp phát sẵn của một bộ thông dịch (mỗi luồng / luồng riêng có lô riêng).
type hopSo struct {
	intChunk   []int64
	intPos     int
	floatChunk []float64
	floatPos   int

	// Giai đoạn 14: chuỗi. Phần đầu chuỗi (con trỏ + độ dài) cấp theo lô như số; nội dung
	// chuỗi ngắn (tới chuoiNgan byte) cắt dần từ một vùng 4 KB. Nội dung đã trao ra không
	// bao giờ bị ghi đè.
	strChunk  []string
	strPos    int
	byteChunk []byte
	// noiDai: vùng của chuỗi dài vừa nối; noiDai[:len] đã trao ra, phần còn lại chưa ai
	// dùng nên nối tiếp vào chuỗi kết thúc đúng ở cuối phần đã trao ra thì ghi thẳng vào đó
	// (s = s + x lặp nhiều lần không phải chép lại cả chuỗi mỗi lần)
	noiDai []byte
}

const chuoiNgan = 64

func init() {
	var a Value = int64(1 << 40)
	var b Value = float64(1.5)
	var c Value = "chuỗi"
	intTyp = (*eface)(unsafe.Pointer(&a)).typ
	floatTyp = (*eface)(unsafe.Pointer(&b)).typ
	strTyp = (*eface)(unsafe.Pointer(&c)).typ
	fastBoxOK = true
	// kiểm tra lại
	var h hopSo
	for _, x := range []int64{0, 1, -1, 255, 256, 1 << 40, -(1 << 62)} {
		v := h.boxInt(x)
		y, ok := v.(int64)
		if !ok || y != x || v != Value(x) {
			fastBoxOK = false
		}
	}
	for _, x := range []float64{0, 1.5, -2.25, 1e300} {
		v := h.boxFloat(x)
		y, ok := v.(float64)
		if !ok || y != x || v != Value(x) {
			fastBoxOK = false
		}
	}
	for _, x := range []string{"", "a", "chuỗi dài hơn một chút"} {
		v := h.boxStr(x)
		y, ok := v.(string)
		if !ok || y != x || v != Value(x) {
			fastBoxOK = false
		}
	}
	if v := h.noiChuoi("ab", "cd"); v != Value("abcd") {
		fastBoxOK = false
	}
	if v := h.chuoiSo(-1234567); v != Value("-1234567") {
		fastBoxOK = false
	}
}

func (h *hopSo) boxInt(i int64) Value {
	if !fastBoxOK {
		return i
	}
	if h.intPos == len(h.intChunk) {
		h.intChunk = make([]int64, boxBatch)
		h.intPos = 0
	}
	p := &h.intChunk[h.intPos]
	h.intPos++
	*p = i
	var v Value
	e := (*eface)(unsafe.Pointer(&v))
	e.typ = intTyp
	e.data = unsafe.Pointer(p)
	return v
}

func (h *hopSo) boxFloat(f float64) Value {
	if !fastBoxOK {
		return f
	}
	if h.floatPos == len(h.floatChunk) {
		h.floatChunk = make([]float64, boxBatch)
		h.floatPos = 0
	}
	p := &h.floatChunk[h.floatPos]
	h.floatPos++
	*p = f
	var v Value
	e := (*eface)(unsafe.Pointer(&v))
	e.typ = floatTyp
	e.data = unsafe.Pointer(p)
	return v
}

func (h *hopSo) boxStr(s string) Value {
	if !fastBoxOK {
		return s
	}
	if h.strPos == len(h.strChunk) {
		h.strChunk = make([]string, boxBatch)
		h.strPos = 0
	}
	p := &h.strChunk[h.strPos]
	h.strPos++
	*p = s
	var v Value
	e := (*eface)(unsafe.Pointer(&v))
	e.typ = strTyp
	e.data = unsafe.Pointer(p)
	return v
}

// choByte: n byte (0 < n <= chuoiNgan) cắt từ vùng chung, chưa ai dùng.
func (h *hopSo) choByte(n int) []byte {
	if len(h.byteChunk) < n {
		h.byteChunk = make([]byte, 4096)
	}
	b := h.byteChunk[:n:n]
	h.byteChunk = h.byteChunk[n:]
	return b
}

// noiChuoi: x + y.
func (h *hopSo) noiChuoi(x, y string) Value {
	n := len(x) + len(y)
	if !fastBoxOK || n == 0 {
		return h.boxStr(x + y)
	}
	if n > chuoiNgan {
		return h.boxStr(h.noiChuoiDai(x, y))
	}
	b := h.choByte(n)
	copy(b, x)
	copy(b[len(x):], y)
	return h.boxStr(unsafe.String(&b[0], n))
}

// chuoiSo: chuỗi thập phân của số nguyên i (như strconv.FormatInt(i, 10)).
func (h *hopSo) chuoiSo(i int64) Value {
	if !fastBoxOK {
		return strconv.FormatInt(i, 10)
	}
	var tam [24]byte
	s := strconv.AppendInt(tam[:0], i, 10)
	b := h.choByte(len(s))
	copy(b, s)
	return h.boxStr(unsafe.String(&b[0], len(b)))
}

// noiChuoiDai: x + y với chuỗi dài. Chuỗi kết quả nằm trong h.noiDai.
func (h *hopSo) noiChuoiDai(x, y string) string {
	n := len(x) + len(y)
	if len(y) == 0 {
		return x
	}
	b := h.noiDai
	if len(x) > 0 && len(b) > 0 && cap(b)-len(b) >= len(y) {
		dau := uintptr(unsafe.Pointer(unsafe.SliceData(b)))
		xd := uintptr(unsafe.Pointer(unsafe.StringData(x)))
		if xd >= dau && xd+uintptr(len(x)) == dau+uintptr(len(b)) {
			// x kết thúc đúng ở cuối phần đã trao ra: ghi y tiếp vào chỗ trống
			b = append(b, y...)
			h.noiDai = b
			return unsafe.String(unsafe.StringData(x), n)
		}
	}
	co := n
	if len(x) > 0 && len(b) > 0 && uintptr(unsafe.Pointer(unsafe.StringData(x)))+uintptr(len(x)) == uintptr(unsafe.Pointer(unsafe.SliceData(b)))+uintptr(len(b)) {
		co = 2 * n // đang nối dài dần một chuỗi: để dư chỗ cho các lần sau
	}
	nb := make([]byte, 0, co)
	nb = append(nb, x...)
	nb = append(nb, y...)
	h.noiDai = nb
	return unsafe.String(unsafe.SliceData(nb), n)
}
