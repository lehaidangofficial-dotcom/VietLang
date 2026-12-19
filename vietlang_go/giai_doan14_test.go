package main

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// Giai đoạn 14: chuỗi. Chỉ số, cắt chuỗi, nối chuỗi nhanh hơn nhưng kết quả phải y như cũ.

var giaiDoan14Ca = []struct{ ten, src, ra string }{
	{"chỉ số và cắt chuỗi có dấu", `đặt s = "Xin chào Việt Nam: ắ ằ ẳ"
in(s[0], s[5], s[-1], s[-3], độ_dài(s))
in(s[4:8], s[-3:], s[:3], s[10:2], s[100:], s[:-100], s[2:-2])`,
		"X h ẳ ằ 24\nchào ằ ẳ Xin    n chào Việt Nam: ắ ằ\n"},
	{"đi qua chuỗi dài bằng chỉ số", `đặt dai = "ă" * 3000 + "abc" * 2000
đặt dem = 0
lặp i từ 0 đến độ_dài(dai) - 1 làm
    nếu dai[i] == "ă" thì
        dem = dem + 1
    hết
hết
in(dem, dai[2999:3003], độ_dài(dai[100:-100]), dai[-1])`, "3000 ăabc 8800 c\n"},
	{"nối dài dần và giữ chuỗi cũ", `đặt s = ""
lặp i từ 1 đến 3000 làm
    s = s + chuỗi(i % 10)
hết
đặt u = s
s = s + "X"
đặt v = u + "Y"
s = s + "Z"
đặt w = u + "W"
in(độ_dài(s), độ_dài(u), độ_dài(v), s[-2:], u[-1], v[-1], w[-1], v[:5], s == u + "XZ")`,
		"3002 3000 3001 XZ 0 Y W 12345 đúng\n"},
	{"số sang chuỗi, cộng chuỗi với số", `in(chuỗi(0), chuỗi(-123), chuỗi(9223372036854775807), chuỗi(1.5), chuỗi(đúng), chuỗi("a"))
in("x" + 5, 5 + "x", "a" + "b", "" + "", độ_dài("k" + chuỗi(12345)))`,
		"0 -123 9223372036854775807 1.5 đúng a\nx5 5x ab  6\n"},
	{"nối danh sách chuỗi", `đặt p = []
lặp i từ 0 đến 2000 làm
    thêm(p, chuỗi(i))
hết
đặt s = nối(p, ",")
in(độ_dài(s), s[:9], nối(["a", 1, 2.5], "-"), nối([], ","), nối(["x"]))`,
		"8894 0,1,2,3,4 a-1-2.5  x\n"},
}

func TestGiaiDoan14(t *testing.T) {
	for _, c := range giaiDoan14Ca {
		out, e := chayRa(t, c.src)
		if e != nil {
			t.Errorf("%s: lỗi %v", c.ten, e.Msg)
			continue
		}
		if out != c.ra {
			t.Errorf("%s:\nra   %q\ncần  %q", c.ten, out, c.ra)
		}
	}
}

// chiMuc phải khớp cách đếm cũ (runeAt, []rune) với mọi chuỗi đúng UTF-8, và nhận ra
// chuỗi sai UTF-8 để đi theo cách cũ.
func TestGiaiDoan14ChiMuc(t *testing.T) {
	r := rand.New(rand.NewSource(14))
	chu := []string{"a", "b", "ă", "ệ", "中", "😀", " ", "\x00"}
	it := newInterp()
	for lan := 0; lan < 300; lan++ {
		var b strings.Builder
		n := r.Intn(400)
		for i := 0; i < n; i++ {
			b.WriteString(chu[r.Intn(len(chu))])
		}
		s := b.String()
		if lan%10 == 0 && len(s) > 0 {
			s = s[:len(s)-1] // có thể cắt giữa một ký tự: sai UTF-8
		}
		c := it.chiMuc(s)
		if c.dung != utf8.ValidString(s) {
			t.Fatalf("dung sai cho %q", s)
		}
		if c.dem != utf8.RuneCountInString(s) {
			t.Fatalf("đếm sai cho %q", s)
		}
		if !c.dung {
			continue
		}
		rs := []rune(s)
		for i := 0; i < c.dem; i++ {
			if c.kyTu(s, i) != runeAt(s, i) {
				t.Fatalf("ký tự %d sai cho %q", i, s)
			}
		}
		for k := 0; k < 20 && c.dem > 0; k++ {
			a, e := r.Intn(c.dem+1), r.Intn(c.dem+1)
			if a > e {
				a, e = e, a
			}
			if s[c.viTri(s, a):c.viTri(s, e)] != string(rs[a:e]) {
				t.Fatalf("cắt [%d:%d] sai cho %q", a, e, s)
			}
		}
	}
}

func TestGiaiDoan14NoiChuoi(t *testing.T) {
	var h hopSo
	r := rand.New(rand.NewSource(41))
	var giu []Value
	var dung []string
	s := ""
	for i := 0; i < 3000; i++ {
		y := strings.Repeat(string(rune('a'+r.Intn(26))), r.Intn(90))
		if r.Intn(7) == 0 {
			s = "" // bắt đầu chuỗi mới
		}
		v := h.noiChuoi(s, y)
		s += y
		if v != Value(s) {
			t.Fatalf("nối sai ở lần %d", i)
		}
		s = v.(string)
		giu = append(giu, v)
		dung = append(dung, strings.Clone(s))
	}
	for i, v := range giu {
		if v != Value(dung[i]) {
			t.Fatalf("chuỗi đã trao ra ở lần %d bị đổi", i)
		}
	}
	for _, x := range []int64{0, 7, -7, 1 << 62, -1 << 63, 1<<63 - 1} {
		if h.chuoiSo(x) != Value(strconv.FormatInt(x, 10)) {
			t.Fatalf("chuoiSo(%d) sai", x)
		}
	}
}
