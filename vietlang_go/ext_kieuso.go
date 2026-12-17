package main

// Phần mở rộng kiểu số (VietLang 1.2): số nguyên/thực có kích thước cố định
// và mảng số liền khối (mảng_số) dùng cho xử lý âm thanh, dữ liệu nhị phân.

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- Giao diện giá trị mở rộng
type extValue interface {
	extType() string
	extStr(it *Interp) string
}

type extIndexable interface {
	extValue
	extLen() int
	extGet(it *Interp, i int, line int) Value
	extSet(it *Interp, i int, v Value, line int)
}

func (it *Interp) extIndex(idx Value, n int, line int) int {
	i := it.toIndex(idx, line)
	if i < 0 {
		i += n
	}
	if i < 0 || i >= n {
		it.fail(line, "Chỉ số %s nằm ngoài phạm vi (độ dài là %d, chỉ số từ 0 đến %d)", it.toStr(idx), n, n-1)
	}
	return i
}

// ---------------------------------------------------------------- Mảng số
const (
	kByte = iota
	kInt16
	kInt32
	kInt64
	kFloat32
	kFloat64
)

var kindNames = []string{"byte", "nguyên16", "nguyên32", "nguyên64", "thực32", "thực64"}

func kindByName(s string) (int, bool) {
	s = strings.ToLower(stripDiacritics(s))
	for i, k := range kindNames {
		if stripDiacritics(k) == s {
			return i, true
		}
	}
	switch s {
	case "u8", "uint8":
		return kByte, true
	case "i16", "int16":
		return kInt16, true
	case "i32", "int32", "int":
		return kInt32, true
	case "i64", "int64":
		return kInt64, true
	case "f32", "float32", "float":
		return kFloat32, true
	case "f64", "float64", "double":
		return kFloat64, true
	}
	return 0, false
}

type NumArray struct {
	kind int
	b    []byte
	i16  []int16
	i32  []int32
	i64  []int64
	f32  []float32
	f64  []float64
}

func newNumArray(kind, n int) *NumArray {
	a := &NumArray{kind: kind}
	switch kind {
	case kByte:
		a.b = make([]byte, n)
	case kInt16:
		a.i16 = make([]int16, n)
	case kInt32:
		a.i32 = make([]int32, n)
	case kInt64:
		a.i64 = make([]int64, n)
	case kFloat32:
		a.f32 = make([]float32, n)
	default:
		a.f64 = make([]float64, n)
	}
	return a
}

func (a *NumArray) extType() string { return "mảng_số" }

func (a *NumArray) extLen() int {
	switch a.kind {
	case kByte:
		return len(a.b)
	case kInt16:
		return len(a.i16)
	case kInt32:
		return len(a.i32)
	case kInt64:
		return len(a.i64)
	case kFloat32:
		return len(a.f32)
	}
	return len(a.f64)
}

func (a *NumArray) isFloat() bool { return a.kind == kFloat32 || a.kind == kFloat64 }

func (a *NumArray) getF(i int) float64 {
	switch a.kind {
	case kByte:
		return float64(a.b[i])
	case kInt16:
		return float64(a.i16[i])
	case kInt32:
		return float64(a.i32[i])
	case kInt64:
		return float64(a.i64[i])
	case kFloat32:
		return float64(a.f32[i])
	}
	return a.f64[i]
}

func (a *NumArray) getV(i int) Value {
	switch a.kind {
	case kByte:
		return int64(a.b[i])
	case kInt16:
		return int64(a.i16[i])
	case kInt32:
		return int64(a.i32[i])
	case kInt64:
		return a.i64[i]
	case kFloat32:
		return float64(a.f32[i])
	}
	return a.f64[i]
}

// setF ghi một số thực; số nguyên bị cắt phần lẻ và quấn vòng theo kích thước kiểu.
func (a *NumArray) setF(i int, f float64) {
	switch a.kind {
	case kByte:
		a.b[i] = byte(wrapInt(f))
	case kInt16:
		a.i16[i] = int16(wrapInt(f))
	case kInt32:
		a.i32[i] = int32(wrapInt(f))
	case kInt64:
		a.i64[i] = wrapInt(f)
	case kFloat32:
		a.f32[i] = float32(f)
	default:
		a.f64[i] = f
	}
}

func (a *NumArray) setI(i int, v int64) {
	switch a.kind {
	case kByte:
		a.b[i] = byte(v)
	case kInt16:
		a.i16[i] = int16(v)
	case kInt32:
		a.i32[i] = int32(v)
	case kInt64:
		a.i64[i] = v
	case kFloat32:
		a.f32[i] = float32(v)
	default:
		a.f64[i] = float64(v)
	}
}

func wrapInt(f float64) int64 {
	if f != f || math.IsInf(f, 0) {
		return 0
	}
	t := math.Trunc(f)
	if t >= -9.2e18 && t <= 9.2e18 {
		return int64(t)
	}
	return int64(uint64(math.Mod(t, 18446744073709551616.0)))
}

func (a *NumArray) setValue(it *Interp, i int, v Value, line int) {
	switch x := v.(type) {
	case int64:
		a.setI(i, x)
	case float64:
		a.setF(i, x)
	case bool:
		if x {
			a.setI(i, 1)
		} else {
			a.setI(i, 0)
		}
	case *big.Int:
		a.setI(i, x.Int64())
	default:
		it.fail(line, "Mảng số chỉ chứa được số, nhưng gặp %s", loai(v))
	}
}

func (a *NumArray) extGet(it *Interp, i int, line int) Value    { return a.getV(i) }
func (a *NumArray) extSet(it *Interp, i int, v Value, line int) { a.setValue(it, i, v, line) }
func (a *NumArray) kindName() string                            { return kindNames[a.kind] }

func (a *NumArray) extStr(it *Interp) string {
	var sb strings.Builder
	sb.WriteString("mảng_số(")
	sb.WriteString(a.kindName())
	sb.WriteString(", [")
	n := a.extLen()
	lim := n
	if lim > 20 {
		lim = 20
	}
	for i := 0; i < lim; i++ {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(it.toStr(a.getV(i)))
	}
	if n > lim {
		sb.WriteString(", ... (" + strconv.Itoa(n) + " phần tử)")
	}
	sb.WriteString("])")
	return sb.String()
}

func (a *NumArray) slice(lo, hi int) *NumArray {
	out := newNumArray(a.kind, hi-lo)
	switch a.kind {
	case kByte:
		copy(out.b, a.b[lo:hi])
	case kInt16:
		copy(out.i16, a.i16[lo:hi])
	case kInt32:
		copy(out.i32, a.i32[lo:hi])
	case kInt64:
		copy(out.i64, a.i64[lo:hi])
	case kFloat32:
		copy(out.f32, a.f32[lo:hi])
	default:
		copy(out.f64, a.f64[lo:hi])
	}
	return out
}

func (it *Interp) needArr(x Value, name string) *NumArray {
	a, ok := x.(*NumArray)
	if !ok {
		it.bfail("'%s' cần mảng_số, nhưng gặp %s", name, loai(x))
	}
	return a
}

func (it *Interp) needKind(x Value, name string) int {
	s, ok := x.(string)
	if ok {
		if k, ok := kindByName(s); ok {
			return k
		}
	}
	it.bfail("'%s': kiểu số phải là một trong %s", name, strings.Join(kindNames, ", "))
	return 0
}

// ---------------------------------------------------------------- Đăng ký
func init() {
	extSliceHooks = append(extSliceHooks, func(it *Interp, obj Value, lo, hi *int) (Value, bool) {
		if a, ok := obj.(*NumArray); ok {
			x, y := sliceBounds(a.extLen(), lo, hi)
			return a.slice(x, y), true
		}
		return nil, false
	})
	extInstallers = append(extInstallers, installNumTypes)
}

func installNumTypes(it *Interp, reg regFn) {
	conv := func(name string, f func(float64, int64, bool) Value) {
		reg(name, 1, 1, func(it *Interp, a []Value) Value {
			switch x := a[0].(type) {
			case int64:
				return f(float64(x), x, true)
			case *big.Int:
				return f(0, x.Int64(), true)
			case float64:
				return f(x, 0, false)
			case bool:
				if x {
					return f(1, 1, true)
				}
				return f(0, 0, true)
			case string:
				if v, err := strconv.ParseInt(strings.TrimSpace(x), 0, 64); err == nil {
					return f(float64(v), v, true)
				}
				if v, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
					return f(v, 0, false)
				}
			}
			it.bfail("'%s' cần một số, nhưng gặp %s", name, loai(a[0]))
			return nil
		})
	}
	conv("nguyên8", func(f float64, i int64, isI bool) Value {
		if !isI {
			i = wrapInt(f)
		}
		return int64(int8(i))
	})
	conv("byte", func(f float64, i int64, isI bool) Value {
		if !isI {
			i = wrapInt(f)
		}
		return int64(uint8(i))
	})
	conv("nguyên16", func(f float64, i int64, isI bool) Value {
		if !isI {
			i = wrapInt(f)
		}
		return int64(int16(i))
	})
	conv("nguyên32", func(f float64, i int64, isI bool) Value {
		if !isI {
			i = wrapInt(f)
		}
		return int64(int32(i))
	})
	conv("nguyên64", func(f float64, i int64, isI bool) Value {
		if !isI {
			i = wrapInt(f)
		}
		return i
	})
	conv("thực32", func(f float64, i int64, isI bool) Value {
		if isI {
			f = float64(i)
		}
		return float64(float32(f))
	})
	conv("thực64", func(f float64, i int64, isI bool) Value {
		if isI {
			f = float64(i)
		}
		return f
	})

	// mảng_số(kiểu, n) hoặc mảng_số(kiểu, danh_sách)
	reg("mảng_số", 2, 2, func(it *Interp, a []Value) Value {
		k := it.needKind(a[0], "mảng_số")
		switch src := a[1].(type) {
		case *List:
			arr := newNumArray(k, len(src.items))
			for i, v := range src.items {
				arr.setValue(it, i, v, it.callLine)
			}
			return arr
		case *NumArray:
			arr := newNumArray(k, src.extLen())
			for i := 0; i < src.extLen(); i++ {
				arr.setValue(it, i, src.getV(i), it.callLine)
			}
			return arr
		case string:
			if k != kByte {
				it.bfail("'mảng_số' chỉ đổi chuỗi sang mảng kiểu byte")
			}
			arr := newNumArray(kByte, 0)
			arr.b = []byte(src)
			return arr
		}
		n := it.needInt(a[1], "mảng_số")
		if n < 0 || n > 1<<31 {
			it.bfail("'mảng_số': số phần tử không hợp lệ: %d", n)
		}
		return newNumArray(k, n)
	})
	reg("kiểu_mảng", 1, 1, func(it *Interp, a []Value) Value {
		return it.needArr(a[0], "kiểu_mảng").kindName()
	})
	reg("thành_danh_sách", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *List:
			return &List{items: append([]Value(nil), x.items...)}
		case string:
			var items []Value
			for _, r := range x {
				items = append(items, string(r))
			}
			return &List{items: items}
		}
		arr := it.needArr(a[0], "thành_danh_sách")
		items := make([]Value, arr.extLen())
		for i := range items {
			items[i] = arr.getV(i)
		}
		return &List{items: items}
	})
	reg("byte_thành_chuỗi", 1, 1, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "byte_thành_chuỗi")
		if arr.kind != kByte {
			it.bfail("'byte_thành_chuỗi' cần mảng_số kiểu byte")
		}
		return string(arr.b)
	})
	reg("mảng_điền", 2, 2, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "mảng_điền")
		for i := 0; i < arr.extLen(); i++ {
			arr.setValue(it, i, a[1], it.callLine)
		}
		return arr
	})
	reg("mảng_sao_chép", 1, 1, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "mảng_sao_chép")
		return arr.slice(0, arr.extLen())
	})
	elementwise := func(name string, op func(x, y float64) float64) {
		reg(name, 2, 2, func(it *Interp, a []Value) Value {
			x := it.needArr(a[0], name)
			n := x.extLen()
			out := newNumArray(x.kind, n)
			switch y := a[1].(type) {
			case *NumArray:
				if y.extLen() != n {
					it.bfail("'%s': hai mảng phải cùng độ dài (%d và %d)", name, n, y.extLen())
				}
				for i := 0; i < n; i++ {
					out.setF(i, op(x.getF(i), y.getF(i)))
				}
			default:
				k, ok := toFloat(a[1])
				if !ok {
					it.bfail("'%s' cần mảng_số hoặc số ở tham số thứ hai", name)
				}
				if x.kind == kFloat32 {
					for i := 0; i < n; i++ {
						out.f32[i] = float32(op(float64(x.f32[i]), k))
					}
				} else if x.kind == kFloat64 {
					for i := 0; i < n; i++ {
						out.f64[i] = op(x.f64[i], k)
					}
				} else {
					for i := 0; i < n; i++ {
						out.setF(i, op(x.getF(i), k))
					}
				}
			}
			return out
		})
	}
	elementwise("mảng_cộng", func(x, y float64) float64 { return x + y })
	elementwise("mảng_trừ", func(x, y float64) float64 { return x - y })
	elementwise("mảng_nhân", func(x, y float64) float64 { return x * y })
	elementwise("mảng_chia", func(x, y float64) float64 { return x / y })
	reduce := func(name string, init func(a *NumArray) float64, op func(acc, x float64) float64) {
		reg(name, 1, 1, func(it *Interp, a []Value) Value {
			arr := it.needArr(a[0], name)
			if arr.extLen() == 0 {
				it.bfail("'%s': mảng rỗng", name)
			}
			acc := init(arr)
			for i := 1; i < arr.extLen(); i++ {
				acc = op(acc, arr.getF(i))
			}
			if !arr.isFloat() {
				return wrapInt(acc)
			}
			return acc
		})
	}
	reduce("mảng_tổng", func(a *NumArray) float64 { return a.getF(0) }, func(acc, x float64) float64 { return acc + x })
	reduce("mảng_lớn_nhất", func(a *NumArray) float64 { return a.getF(0) }, math.Max)
	reduce("mảng_nhỏ_nhất", func(a *NumArray) float64 { return a.getF(0) }, math.Min)
}
