package main

import (
	"math"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---------------------------------------------------------------- Kiểm tra đối số
func (it *Interp) needList(x Value, name string) *List {
	l, ok := x.(*List)
	if !ok {
		it.bfail("'%s' cần một danh sách, nhưng gặp %s", name, loai(x))
	}
	return l
}

func (it *Interp) needStr(x Value, name string) string {
	s, ok := x.(string)
	if !ok {
		it.bfail("'%s' cần một chuỗi, nhưng gặp %s", name, loai(x))
	}
	return s
}

func (it *Interp) needNum(x Value, name string) Value {
	if !isNum(x) {
		it.bfail("'%s' cần một số, nhưng gặp %s", name, loai(x))
	}
	return x
}

const clampInt = 1 << 60

func (it *Interp) needInt(x Value, name string) int {
	switch v := x.(type) {
	case int64:
		if v > clampInt {
			return clampInt
		}
		if v < -clampInt {
			return -clampInt
		}
		return int(v)
	case float64:
		if v == math.Trunc(v) && !math.IsInf(v, 0) {
			if v > clampInt {
				return clampInt
			}
			if v < -clampInt {
				return -clampInt
			}
			return int(v)
		}
	case *big.Int:
		if v.Sign() < 0 {
			return -clampInt
		}
		return clampInt
	}
	it.bfail("'%s' cần một số nguyên, nhưng gặp %s", name, it.toRepr(x))
	return 0
}

func (it *Interp) needFunc(x Value, name string) {
	switch x.(type) {
	case *Func, *Builtin, *Bound:
		return
	}
	it.bfail("'%s' cần một hàm, nhưng gặp %s", name, loai(x))
}

func (it *Interp) badArg(name string) {
	it.bfail("Đối số không hợp lệ cho hàm '%s'", name)
}

func floatToInt(f float64) Value {
	if f >= -9.2e18 && f <= 9.2e18 {
		return int64(f)
	}
	b, _ := new(big.Float).SetFloat64(f).Int(nil)
	return normBig(b)
}

// sliceBounds: chỉ số cắt kiểu Python.
func sliceBounds(n int, a, b *int) (int, int) {
	lo, hi := 0, n
	if a != nil {
		lo = *a
		if lo < 0 {
			lo += n
			if lo < 0 {
				lo = 0
			}
		}
		if lo > n {
			lo = n
		}
	}
	if b != nil {
		hi = *b
		if hi < 0 {
			hi += n
			if hi < 0 {
				hi = 0
			}
		}
		if hi > n {
			hi = n
		}
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

func optInt(it *Interp, a []Value, i int, name string) *int {
	if i >= len(a) || a[i] == nil {
		return nil
	}
	v := it.needInt(a[i], name)
	return &v
}

// ---------------------------------------------------------------- Đăng ký
func installBuiltins(it *Interp) {
	reg := func(name string, lo, hi int, fn func(it *Interp, a []Value) Value) {
		b := &Builtin{name: name, fn: fn, lo: lo, hi: hi}
		it.root.setLocalName(name, b)
		alias := stripDiacritics(name)
		if alias != name {
			if _, exists := it.root.getLocalName(alias); exists {
				panic("Trùng tên không dấu: " + alias)
			}
			it.root.setLocalName(alias, b)
		}
	}
	it.root.setLocalName("pi", math.Pi)

	// --- vào / ra ---
	reg("in", 0, -1, func(it *Interp, a []Value) Value {
		parts := make([]string, len(a))
		for i, x := range a {
			parts[i] = it.toStr(x)
		}
		writeOut(strings.Join(parts, " ") + "\n")
		return nil
	})
	reg("viết", 0, -1, func(it *Interp, a []Value) Value {
		var sb strings.Builder
		for _, x := range a {
			sb.WriteString(it.toStr(x))
		}
		writeOut(sb.String())
		flushOut()
		return nil
	})
	reg("nhập", 0, 1, func(it *Interp, a []Value) Value {
		prompt := ""
		if len(a) > 0 {
			prompt = it.toStr(a[0])
		}
		writeOut(prompt)
		flushOut()
		var line string
		var ok bool
		it.unblocked(func() { line, ok = readStdinLine() })
		if !ok {
			return nil
		}
		return line
	})

	// --- kiểu dữ liệu ---
	reg("số", 1, 1, func(it *Interp, a []Value) Value {
		x := a[0]
		if isNum(x) {
			return x
		}
		if b, ok := x.(bool); ok {
			if b {
				return int64(1)
			}
			return int64(0)
		}
		if s, ok := x.(string); ok {
			s = strings.TrimSpace(s)
			if iv, err := strconv.ParseInt(s, 10, 64); err == nil {
				return iv
			}
			if bi, ok := new(big.Int).SetString(s, 10); ok && s != "" {
				return normBig(bi)
			}
			if s != "" && !strings.ContainsAny(s, "xXpP_") {
				if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsInf(f, 0) && !math.IsNaN(f) {
					return f
				}
			}
		}
		it.bfail("Không thể đổi %s thành số", it.toRepr(x))
		return nil
	})
	reg("chuỗi", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case int64:
			return it.chuoiSo(x)
		case string:
			return a[0]
		}
		return it.boxStr(it.toStr(a[0]))
	})
	reg("loại", 1, 1, func(it *Interp, a []Value) Value { return loai(a[0]) })

	// --- danh sách / chuỗi / từ điển ---
	reg("độ_dài", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *List:
			return int64(x.dai())
		case string:
			return int64(it.chiMuc(x).dem)
		case *Dict:
			return int64(x.size())
		case extIndexable:
			return int64(x.extLen())
		}
		it.bfail("'độ_dài' cần danh sách, chuỗi hoặc từ điển, nhưng gặp %s", loai(a[0]))
		return nil
	})
	reg("thêm", 2, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "thêm")
		if l.phu != nil && l.phu.kieu != nil {
			it.kiemPhanTu(l, a[1])
		}
		l.them(a[1])
		return nil
	})
	reg("chèn", 3, 3, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "chèn")
		if l.phu != nil && l.phu.kieu != nil {
			it.kiemPhanTu(l, a[2])
		}
		i := it.needInt(a[1], "chèn")
		n := len(l.ds())
		if i < 0 {
			i += n
			if i < 0 {
				i = 0
			}
		}
		if i > n {
			i = n
		}
		l.vals = append(l.ds(), nil)
		copy(l.ds()[i+1:], l.ds()[i:])
		l.ds()[i] = a[2]
		return nil
	})
	reg("lấy_ra", 1, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "lấy_ra")
		if len(l.ds()) == 0 {
			it.bfail("Không thể lấy phần tử từ danh sách rỗng")
		}
		i := -1
		if len(a) > 1 {
			i = it.needInt(a[1], "lấy_ra")
		}
		n := len(l.ds())
		j := i
		if j < 0 {
			j += n
		}
		if j < 0 || j >= n {
			it.bfail("Chỉ số %s nằm ngoài phạm vi", it.toStr(a[len(a)-1]))
		}
		v := l.ds()[j]
		l.vals = append(l.ds()[:j], l.ds()[j+1:]...)
		return v
	})
	reg("xóa_khóa", 2, 2, func(it *Interp, a []Value) Value {
		d, ok := a[0].(*Dict)
		if !ok {
			it.bfail("'xóa_khóa' cần một từ điển, nhưng gặp %s", loai(a[0]))
		}
		if !d.del(a[1]) {
			it.badArg("xóa_khóa")
		}
		return nil
	})
	reg("đảo", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *List:
			switch x.loai() {
			case lkNguyen:
				so := banChep(x.phu.so)
				slices.Reverse(so)
				return danhSachSo(so)
			case lkThuc:
				thuc := banChep(x.phu.thuc)
				slices.Reverse(thuc)
				return &List{phu: &listPhu{loai: lkThuc, thuc: thuc}}
			}
			n := len(x.ds())
			out := make([]Value, n)
			for i, v := range x.ds() {
				out[n-1-i] = v
			}
			return &List{vals: out}
		case string:
			rs := []rune(x)
			for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
				rs[i], rs[j] = rs[j], rs[i]
			}
			return string(rs)
		}
		it.bfail("'đảo' cần danh sách hoặc chuỗi, nhưng gặp %s", loai(a[0]))
		return nil
	})
	reg("sắp_xếp", 1, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "sắp_xếp")
		desc := len(a) > 1 && truthy(a[1])
		if l.loai() == lkNguyen {
			// danh sách lưu thẳng số nguyên: sắp xếp thẳng dãy số
			so := sapXepSo(l.phu.so)
			if desc {
				slices.Reverse(so)
			}
			return danhSachSo(so)
		}
		out := append([]Value(nil), l.ds()...)
		if sortUniform(out, desc) {
			return &List{vals: out}
		}
		bad := false
		slices.SortStableFunc(out, func(x, y Value) int { return cmpForSort(x, y, desc, &bad) })
		if bad {
			it.bfail("Không thể sắp xếp danh sách có nhiều loại giá trị khác nhau")
		}
		return &List{vals: out}
	})
	reg("dải", 1, 3, func(it *Interp, a []Value) Value {
		lo, hi, step := 0, 0, 1
		if len(a) == 1 {
			hi = it.needInt(a[0], "dải")
		} else {
			lo = it.needInt(a[0], "dải")
			if a[1] == nil {
				lo, hi = 0, lo
			} else {
				hi = it.needInt(a[1], "dải")
			}
		}
		if len(a) > 2 {
			step = it.needInt(a[2], "dải")
		}
		if step == 0 {
			it.bfail("Bước của 'dải' không được bằng 0")
		}
		var count int
		if step > 0 && hi > lo {
			count = (hi - lo + step - 1) / step
		} else if step < 0 && hi < lo {
			count = (lo - hi + (-step) - 1) / (-step)
		}
		if count > 10000000 {
			it.bfail("Dải quá lớn")
		}
		out := make([]int64, count)
		for i := 0; i < count; i++ {
			out[i] = int64(lo + i*step)
		}
		return danhSachSo(out)
	})
	reg("tổng", 1, 1, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "tổng")
		switch l.loai() {
		case lkNguyen:
			// cộng thẳng dãy số; tràn số 64 bit thì cộng lại theo cách thường (ra số nguyên lớn)
			var t int64
			tran := false
			for _, x := range l.phu.so {
				s := t + x
				if (s > t) != (x > 0) {
					tran = true
					break
				}
				t = s
			}
			if !tran {
				return t
			}
		case lkThuc:
			if len(l.phu.thuc) > 0 {
				t := 0.0
				for _, x := range l.phu.thuc {
					t += x
				}
				return t
			}
		}
		for _, x := range l.ds() {
			it.needNum(x, "tổng")
		}
		var acc Value = int64(0)
		line := it.callLine
		for _, x := range l.ds() {
			acc = it.numOp(opAdd, acc, x, line)
		}
		return acc
	})
	extreme := func(name string, wantMax bool) func(it *Interp, a []Value) Value {
		return func(it *Interp, a []Value) Value {
			items := a
			if len(a) == 1 {
				if l, ok := a[0].(*List); ok {
					if l.loai() == lkNguyen && len(l.phu.so) > 0 {
						// danh sách lưu thẳng số nguyên: so thẳng
						best := l.phu.so[0]
						for _, x := range l.phu.so[1:] {
							if (wantMax && x > best) || (!wantMax && x < best) {
								best = x
							}
						}
						return best
					}
					items = l.ds()
				}
			}
			if len(items) == 0 {
				it.bfail("'%s' cần ít nhất một giá trị", name)
			}
			best := items[0]
			for _, x := range items[1:] {
				c, ok := compareValues(x, best)
				if !ok {
					it.bfail("'%s' không so sánh được các giá trị này", name)
				}
				if (wantMax && c > 0) || (!wantMax && c < 0) {
					best = x
				}
			}
			if len(items) == 1 {
				// Python vẫn so sánh được một phần tử: không cần kiểm tra
				return best
			}
			return best
		}
	}
	reg("lớn_nhất", 0, -1, extreme("lớn_nhất", true))
	reg("nhỏ_nhất", 0, -1, extreme("nhỏ_nhất", false))
	reg("khóa", 1, 1, func(it *Interp, a []Value) Value {
		d, ok := a[0].(*Dict)
		if !ok {
			it.bfail("'khóa' cần một từ điển, nhưng gặp %s", loai(a[0]))
		}
		return &List{vals: append([]Value(nil), d.keys...)}
	})
	reg("giá_trị", 1, 1, func(it *Interp, a []Value) Value {
		d, ok := a[0].(*Dict)
		if !ok {
			it.bfail("'giá_trị' cần một từ điển, nhưng gặp %s", loai(a[0]))
		}
		return &List{vals: append([]Value(nil), d.vals...)}
	})
	reg("chứa", 2, 2, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case string:
			y := it.needStr(a[1], "chứa")
			return strings.Contains(x, y)
		case *List:
			if x.loai() == lkNguyen {
				if y, ok := a[1].(int64); ok {
					return slices.Contains(x.phu.so, y)
				}
			}
			for i, n := 0, x.dai(); i < n; i++ {
				if equals(a[1], x.lay(i, nil)) {
					return true
				}
			}
			return false
		case *Dict:
			_, found, _ := x.get(a[1])
			return found
		}
		it.bfail("'chứa' cần danh sách, chuỗi hoặc từ điển, nhưng gặp %s", loai(a[0]))
		return nil
	})
	reg("tìm", 2, 2, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case string:
			y := it.needStr(a[1], "tìm")
			i := strings.Index(x, y)
			if i < 0 {
				return int64(-1)
			}
			return int64(runeLen(x[:i]))
		case *List:
			for i, v := range x.ds() {
				if equals(a[1], v) {
					return int64(i)
				}
			}
			return int64(-1)
		}
		it.bfail("'tìm' cần danh sách hoặc chuỗi, nhưng gặp %s", loai(a[0]))
		return nil
	})
	reg("cắt", 1, 3, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *List:
			lo, hi := sliceBounds(len(x.ds()), optInt(it, a, 1, "cắt"), optInt(it, a, 2, "cắt"))
			return &List{vals: append([]Value(nil), x.ds()[lo:hi]...)}
		case string:
			rs := []rune(x)
			lo, hi := sliceBounds(len(rs), optInt(it, a, 1, "cắt"), optInt(it, a, 2, "cắt"))
			return string(rs[lo:hi])
		}
		it.bfail("'cắt' cần danh sách hoặc chuỗi, nhưng gặp %s", loai(a[0]))
		return nil
	})

	// --- chuỗi ---
	reg("chữ_hoa", 1, 1, func(it *Interp, a []Value) Value {
		return strings.ToUpper(it.needStr(a[0], "chữ_hoa"))
	})
	reg("chữ_thường", 1, 1, func(it *Interp, a []Value) Value {
		return strings.ToLower(it.needStr(a[0], "chữ_thường"))
	})
	reg("tách", 1, 2, func(it *Interp, a []Value) Value {
		s := it.needStr(a[0], "tách")
		var parts []string
		if len(a) < 2 || a[1] == nil {
			parts = strings.Fields(s)
		} else {
			sep := it.needStr(a[1], "tách")
			if sep == "" {
				for _, r := range s {
					parts = append(parts, string(r))
				}
			} else {
				parts = strings.Split(s, sep)
			}
		}
		out := make([]Value, len(parts))
		for i, p := range parts {
			out[i] = p
		}
		return &List{vals: out}
	})
	reg("nối", 1, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "nối")
		sep := ""
		if len(a) > 1 {
			sep = it.needStr(a[1], "nối")
		}
		if l.loai() == lkChung {
			// toàn chuỗi: tính độ dài rồi chép một lần, không tạo mảng trung gian
			n, toanChuoi := len(sep)*max(len(l.vals)-1, 0), true
			for _, x := range l.vals {
				s, ok := x.(string)
				if !ok {
					toanChuoi = false
					break
				}
				n += len(s)
			}
			if toanChuoi {
				var b strings.Builder
				b.Grow(n)
				for i, x := range l.vals {
					if i > 0 {
						b.WriteString(sep)
					}
					b.WriteString(x.(string))
				}
				return b.String()
			}
		}
		parts := make([]string, l.dai())
		for i := range parts {
			parts[i] = it.toStr(l.lay(i, nil))
		}
		return strings.Join(parts, sep)
	})
	reg("thay", 3, 3, func(it *Interp, a []Value) Value {
		s := it.needStr(a[0], "thay")
		x := it.needStr(a[1], "thay")
		y := it.needStr(a[2], "thay")
		return strings.ReplaceAll(s, x, y)
	})
	reg("bỏ_khoảng_trắng", 1, 1, func(it *Interp, a []Value) Value {
		return strings.TrimSpace(it.needStr(a[0], "bỏ_khoảng_trắng"))
	})
	reg("bắt_đầu_bằng", 2, 2, func(it *Interp, a []Value) Value {
		return strings.HasPrefix(it.needStr(a[0], "bắt_đầu_bằng"), it.needStr(a[1], "bắt_đầu_bằng"))
	})
	reg("kết_thúc_bằng", 2, 2, func(it *Interp, a []Value) Value {
		return strings.HasSuffix(it.needStr(a[0], "kết_thúc_bằng"), it.needStr(a[1], "kết_thúc_bằng"))
	})

	// --- toán ---
	reg("tuyệt_đối", 1, 1, func(it *Interp, a []Value) Value {
		return absNum(it.needNum(a[0], "tuyệt_đối"))
	})
	reg("căn", 1, 1, func(it *Interp, a []Value) Value {
		x := it.needNum(a[0], "căn")
		if cmpNum(x, int64(0)) < 0 {
			it.bfail("Không thể lấy căn của số âm")
		}
		f, ok := toFloat(x)
		if !ok {
			it.badArg("căn")
		}
		return math.Sqrt(f)
	})
	reg("làm_tròn", 1, 2, func(it *Interp, a []Value) Value {
		x := it.needNum(a[0], "làm_tròn")
		n := 0
		if len(a) > 1 {
			n = it.needInt(a[1], "làm_tròn")
		}
		if n < 0 {
			it.bfail("Số chữ số thập phân của 'làm_tròn' không được âm")
		}
		if f, isF := x.(float64); isF && (math.IsInf(f, 0) || math.IsNaN(f)) {
			return x
		}
		if isInt(x) && n == 0 {
			return x
		}
		f, ok := toFloat(x)
		if !ok {
			it.badArg("làm_tròn")
		}
		sign := 1.0
		if f < 0 {
			sign = -1.0
		}
		scale := math.Pow(10, float64(n))
		r := math.Floor(math.Abs(f)*scale + 0.5)
		if math.IsInf(r, 0) {
			it.badArg("làm_tròn")
		}
		if n == 0 {
			v := floatToInt(r)
			if sign < 0 {
				return it.numOp(opSub, int64(0), v, it.callLine)
			}
			return v
		}
		val := r / scale
		s := strconv.FormatFloat(val, 'f', n, 64)
		val, _ = strconv.ParseFloat(s, 64)
		return sign * val
	})
	floorCeil := func(name string, fn func(float64) float64) func(it *Interp, a []Value) Value {
		return func(it *Interp, a []Value) Value {
			x := it.needNum(a[0], name)
			if isInt(x) {
				return x
			}
			f := x.(float64)
			if math.IsInf(f, 0) || math.IsNaN(f) {
				it.badArg(name)
			}
			return floatToInt(fn(f))
		}
	}
	reg("sàn", 1, 1, floorCeil("sàn", math.Floor))
	reg("trần", 1, 1, floorCeil("trần", math.Ceil))
	trig := func(name string, fn func(float64) float64) func(it *Interp, a []Value) Value {
		return func(it *Interp, a []Value) Value {
			f, ok := toFloat(it.needNum(a[0], name))
			if !ok || math.IsInf(f, 0) || math.IsNaN(f) {
				it.badArg(name)
			}
			return fn(f)
		}
	}
	reg("sin", 1, 1, trig("sin", math.Sin))
	reg("cos", 1, 1, trig("cos", math.Cos))
	reg("tan", 1, 1, trig("tan", math.Tan))
	reg("log", 1, 2, func(it *Interp, a []Value) Value {
		x := it.needNum(a[0], "log")
		if cmpNum(x, int64(0)) <= 0 {
			it.bfail("'log' chỉ dùng với số dương")
		}
		f, ok := toFloat(x)
		if !ok {
			it.badArg("log")
		}
		if len(a) < 2 || a[1] == nil {
			return math.Log(f)
		}
		base := it.needNum(a[1], "log")
		if cmpNum(base, int64(0)) <= 0 || cmpNum(base, int64(1)) == 0 {
			it.bfail("Cơ số của 'log' phải dương và khác 1")
		}
		bf, ok := toFloat(base)
		if !ok {
			it.badArg("log")
		}
		return math.Log(f) / math.Log(bf)
	})
	reg("ngẫu_nhiên", 0, 2, func(it *Interp, a []Value) Value {
		var x, y Value
		if len(a) > 0 {
			x = a[0]
		}
		if len(a) > 1 {
			y = a[1]
		}
		if x == nil && y == nil {
			return rand.Float64()
		}
		if x == nil || y == nil {
			it.bfail("'ngẫu_nhiên' dùng không tham số hoặc đủ hai số (từ, đến)")
		}
		lo, hi := it.needInt(x, "ngẫu_nhiên"), it.needInt(y, "ngẫu_nhiên")
		if lo > hi {
			it.bfail("'ngẫu_nhiên' cần số đầu nhỏ hơn hoặc bằng số sau")
		}
		return int64(lo + rand.Intn(hi-lo+1))
	})
	reg("chọn_ngẫu_nhiên", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *List:
			if len(x.ds()) > 0 {
				return x.ds()[rand.Intn(len(x.ds()))]
			}
		case string:
			if x != "" {
				rs := []rune(x)
				return string(rs[rand.Intn(len(rs))])
			}
		}
		it.bfail("'chọn_ngẫu_nhiên' cần danh sách hoặc chuỗi không rỗng")
		return nil
	})

	// --- hệ thống ---
	reg("thời_gian", 0, 0, func(it *Interp, a []Value) Value {
		return float64(time.Now().UnixNano()) / 1e9
	})
	reg("ngủ", 1, 1, func(it *Interp, a []Value) Value {
		f, ok := toFloat(it.needNum(a[0], "ngủ"))
		if !ok {
			it.badArg("ngủ")
		}
		end := time.Now().Add(time.Duration(math.Max(f, 0) * float64(time.Second)))
		flushOut()
		it.unblocked(func() {
			for time.Now().Before(end) && !it.stopped() {
				d := time.Until(end)
				if d > 50*time.Millisecond {
					d = 50 * time.Millisecond
				}
				time.Sleep(d)
			}
		})
		if it.stopped() {
			it.bfail("Chương trình bị dừng bởi người dùng")
		}
		return nil
	})
	reg("lỗi", 0, 1, func(it *Interp, a []Value) Value {
		msg := "Lỗi"
		if len(a) > 0 {
			msg = it.toStr(a[0])
		}
		it.bfail("%s", msg)
		return nil
	})
	reg("dừng_hẳn", 0, 1, func(it *Interp, a []Value) Value {
		code := 0
		if len(a) > 0 && isNum(a[0]) {
			code = it.needInt(a[0], "dừng_hẳn")
		}
		panic(exitSignal{code})
	})
	reg("đối_số", 0, 0, func(it *Interp, a []Value) Value {
		out := make([]Value, len(it.argv))
		for i, s := range it.argv {
			out[i] = s
		}
		return &List{vals: out}
	})

	// --- bậc cao ---
	reg("ánh_xạ", 2, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "ánh_xạ")
		it.needFunc(a[1], "ánh_xạ")
		line := it.callLine
		src := append([]Value(nil), l.ds()...)
		out := make([]Value, len(src))
		for i, x := range src {
			out[i] = it.call(a[1], []Value{x}, line)
		}
		return &List{vals: out}
	})
	reg("lọc", 2, 2, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "lọc")
		it.needFunc(a[1], "lọc")
		line := it.callLine
		src := append([]Value(nil), l.ds()...)
		var out []Value
		for _, x := range src {
			if truthy(it.call(a[1], []Value{x}, line)) {
				out = append(out, x)
			}
		}
		return &List{vals: out}
	})
	reg("rút_gọn", 3, 3, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "rút_gọn")
		it.needFunc(a[1], "rút_gọn")
		line := it.callLine
		src := append([]Value(nil), l.ds()...)
		acc := a[2]
		for _, x := range src {
			acc = it.call(a[1], []Value{acc, x}, line)
		}
		return acc
	})
	reg("sắp_xếp_theo", 2, 3, func(it *Interp, a []Value) Value {
		l := it.needList(a[0], "sắp_xếp_theo")
		it.needFunc(a[1], "sắp_xếp_theo")
		desc := len(a) > 2 && truthy(a[2])
		line := it.callLine
		src := append([]Value(nil), l.ds()...)
		type kv struct{ k, v Value }
		pairs := make([]kv, len(src))
		for i, x := range src {
			pairs[i] = kv{it.call(a[1], []Value{x}, line), x}
		}
		bad := false
		slices.SortStableFunc(pairs, func(x, y kv) int { return cmpForSort(x.k, y.k, desc, &bad) })
		if bad {
			it.fail(line, "Không thể so sánh các khóa sắp xếp với nhau")
		}
		out := make([]Value, len(pairs))
		for i, p := range pairs {
			out[i] = p.v
		}
		return &List{vals: out}
	})

	// --- file ---
	reg("đọc_file", 1, 1, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "đọc_file")
		data, err := os.ReadFile(p)
		if err != nil || !utf8.Valid(data) {
			if err == nil {
				it.badArg("đọc_file")
			}
			it.bfail("Không đọc được file '%s'", p)
		}
		return decodeSource(data)
	})
	reg("ghi_file", 2, 2, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "ghi_file")
		if err := os.WriteFile(p, []byte(it.toStr(a[1])), 0o644); err != nil {
			it.bfail("Không ghi được file '%s'", p)
		}
		return nil
	})
	reg("thêm_vào_file", 2, 2, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "thêm_vào_file")
		f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			it.bfail("Không ghi được file '%s'", p)
		}
		defer f.Close()
		if _, err := f.WriteString(it.toStr(a[1])); err != nil {
			it.bfail("Không ghi được file '%s'", p)
		}
		return nil
	})
	reg("file_tồn_tại", 1, 1, func(it *Interp, a []Value) Value {
		_, err := os.Stat(it.needStr(a[0], "file_tồn_tại"))
		return err == nil
	})
	reg("danh_sách_file", 0, 1, func(it *Interp, a []Value) Value {
		dir := "."
		if len(a) > 0 {
			dir = it.needStr(a[0], "danh_sách_file")
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			it.bfail("Không mở được thư mục '%s'", dir)
		}
		names := make([]string, len(ents))
		for i, e := range ents {
			names[i] = e.Name()
		}
		sort.Strings(names)
		out := make([]Value, len(names))
		for i, n := range names {
			out[i] = n
		}
		return &List{vals: out}
	})

	// --- JSON, định dạng, v.v. ---
	reg("json_đọc", 1, 1, func(it *Interp, a []Value) Value {
		s := it.needStr(a[0], "json_đọc")
		v, ok := parseJSON(s)
		if !ok {
			it.bfail("Chuỗi JSON không hợp lệ")
		}
		return v
	})
	reg("json_ghi", 1, 2, func(it *Interp, a []Value) Value {
		indent := len(a) > 1 && truthy(a[1])
		var sb strings.Builder
		if !dumpJSON(&sb, a[0], indent, 0) {
			it.bfail("Không thể chuyển giá trị này sang JSON")
		}
		return sb.String()
	})
	reg("định_dạng", 1, -1, func(it *Interp, a []Value) Value {
		mau := it.needStr(a[0], "định_dạng")
		rest := a[1:]
		rs := []rune(mau)
		var sb strings.Builder
		k := 0
		for i := 0; i < len(rs); {
			c := rs[i]
			var two string
			if i+1 < len(rs) {
				two = string(rs[i : i+2])
			}
			switch {
			case c == '{' && two == "{{":
				sb.WriteByte('{')
				i += 2
			case c == '}' && two == "}}":
				sb.WriteByte('}')
				i += 2
			case c == '{' && two == "{}":
				if k >= len(rest) {
					it.bfail("'định_dạng' thiếu giá trị cho {}")
				}
				sb.WriteString(it.toStr(rest[k]))
				k++
				i += 2
			case c == '{' || c == '}':
				it.bfail("Trong 'định_dạng', dùng {} để chèn giá trị, {{ và }} để viết dấu ngoặc nhọn")
			default:
				sb.WriteRune(c)
				i++
			}
		}
		return sb.String()
	})
	reg("đếm", 2, 2, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case string:
			y := it.needStr(a[1], "đếm")
			if y == "" {
				return int64(0)
			}
			return int64(strings.Count(x, y))
		case *List:
			n := 0
			for _, v := range x.ds() {
				if equals(a[1], v) {
					n++
				}
			}
			return int64(n)
		}
		it.bfail("'đếm' cần danh sách hoặc chuỗi, nhưng gặp %s", loai(a[0]))
		return nil
	})
	reg("ngày_giờ", 0, 0, func(it *Interp, a []Value) Value {
		return time.Now().Format("2006-01-02 15:04:05")
	})
	reg("thuộc_lớp", 2, 2, func(it *Interp, a []Value) Value {
		if g, ok := a[1].(*Iface); ok {
			return thuocGiaoDien(a[0], g)
		}
		cls, ok := a[1].(*Class)
		if !ok {
			it.bfail("'thuộc_lớp' cần một lớp hoặc giao_diện ở tham số thứ hai")
		}
		obj, ok := a[0].(*Object)
		if !ok {
			return false
		}
		for c := obj.cls; c != nil; c = c.parent {
			if c == cls {
				return true
			}
		}
		return false
	})
	for _, inst := range extInstallers {
		inst(it, reg)
	}
}

func (it *Interp) stopped() bool { return atomicLoad(&it.stop) != 0 }

// cmpForSort so sánh hai giá trị cho sắp xếp (đã tính chiều giảm dần); khác loại -> *bad = true.
func cmpForSort(a, b Value, desc bool, bad *bool) int {
	var c int
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok {
			switch {
			case x < y:
				c = -1
			case x > y:
				c = 1
			}
			if desc {
				return -c
			}
			return c
		}
	}
	if x, ok := a.(string); ok {
		if y, ok := b.(string); ok {
			c = strings.Compare(x, y)
			if desc {
				return -c
			}
			return c
		}
	}
	c, ok := compareValues(a, b)
	if !ok {
		*bad = true
		return 0
	}
	if desc {
		return -c
	}
	return c
}

// sortUniform: nếu toàn bộ phần tử là số nguyên 64 bit (hoặc toàn chuỗi) thì sắp xếp nhanh tại chỗ
// và trả true. Phần tử bằng nhau không phân biệt được nên không cần sắp xếp ổn định.
func sortUniform(items []Value, desc bool) bool {
	if len(items) < 2 {
		return false
	}
	switch items[0].(type) {
	case int64:
		keys := make([]int64, len(items))
		for i, v := range items {
			x, ok := v.(int64)
			if !ok {
				return false
			}
			keys[i] = x
		}
		slices.Sort(keys)
		if desc {
			slices.Reverse(keys)
		}
		for i, k := range keys {
			items[i] = k
		}
		return true
	case string:
		for _, v := range items {
			if _, ok := v.(string); !ok {
				return false
			}
		}
		slices.SortFunc(items, func(x, y Value) int {
			c := strings.Compare(x.(string), y.(string))
			if desc {
				return -c
			}
			return c
		})
		return true
	}
	return false
}
