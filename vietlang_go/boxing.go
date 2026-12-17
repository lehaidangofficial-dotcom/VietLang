package main

import "unsafe"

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
)

// hopSo: lô số đã cấp phát sẵn của một bộ thông dịch (mỗi luồng / luồng riêng có lô riêng).
type hopSo struct {
	intChunk   []int64
	intPos     int
	floatChunk []float64
	floatPos   int
}

func init() {
	var a Value = int64(1 << 40)
	var b Value = float64(1.5)
	intTyp = (*eface)(unsafe.Pointer(&a)).typ
	floatTyp = (*eface)(unsafe.Pointer(&b)).typ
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
