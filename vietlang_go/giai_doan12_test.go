package main

// Giai đoạn 12: biến số thực trong mã máy nằm ở xmm6..xmm15, kết quả tạm ở xmm3..xmm5.
// Mọi chương trình phải in ra đúng như bộ thông dịch.

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

var giaiDoan12Ca = []struct{ ten, src string }{
	{"nhiều biến số thực hơn số xmm, gọi lồng, đệ quy", `hàm f(a, b, c)
    đặt x1 = a * 1.5
    đặt x2 = b - 0.25
    đặt x3 = c + x1
    đặt x4 = x1 * x2
    đặt x5 = x3 / 3.0
    đặt x6 = x4 - x5
    đặt x7 = x6 + x1 * x2 - x3
    đặt x8 = x7 * 0.5
    đặt x9 = x8 + x2
    đặt x10 = x9 - x4
    đặt x11 = x10 + x5 * x6
    đặt x12 = x11 + g(x1, x12_dau(x2)) + x7
    trả về x1 + x2 + x3 + x4 + x5 + x6 + x7 + x8 + x9 + x10 + x11 + x12
hết
hàm x12_dau(v)
    trả về v * 2.0 + 1.0
hết
hàm g(p, q)
    đặt s = 0.0
    đặt t = 1.0
    lặp i từ 1 đến 50 làm
        s = s + t * p - q / (i + 0.5)
        t = t * 0.9
    hết
    trả về s
hết
hàm r(n, x)
    nếu n == 0 thì
        trả về x
    hết
    đặt y = x * 1.01 + 0.5
    trả về r(n - 1, y) + y * 0.001
hết
in(f(1.25, -3.5, 2.0), f(0.0, 0.0, 0.0), r(40, 0.25), g(2.5, 1.5))`},
	{"biểu thức sâu (tạm trong xmm và tràn ra ngăn xếp)", `hàm h(a, b, c, d)
    đặt s = 0.0
    lặp i từ 1 đến 20 làm
        s = s + ((a * b + c * d) * (a - b) - (c + d) * (a * c - b * d)) / ((a + 1.0) * (b + 2.0) * (c + 3.0) * (d + 4.0) + i)
        a = a + 0.125
        d = d - 0.5
    hết
    trả về s
hết
in(h(1.0, 2.0, 3.0, 4.0), h(-1.5, 0.5, 2.25, -3.0))`},
	{"số thực lẫn số nguyên, so sánh, NaN, chia cho 0 phải chạy lại", `hàm k(x, n)
    đặt t = 0.0
    lặp i từ 0 đến n làm
        nếu x * i > 3.5 thì
            t = t + x / i
        khác
            t = t - i * 0.5
        hết
    hết
    trả về t
hết
hàm chia(x, y)
    đặt z = x * 2.0
    lặp i từ 1 đến 3 làm
        z = z + 1.0
    hết
    trả về z / y
hết
in(k(1.5, 10), k(-2.0, 7))
thử
    in(chia(1.0, 0.0))
bắt e
    in(e)
hết`},
}

func TestGiaiDoan12GiongBoThongDich(t *testing.T) {
	for _, c := range giaiDoan12Ca {
		jit, tdich, n := chayHaiCach(t, c.src)
		if jit != tdich {
			t.Errorf("%s: mã máy khác bộ thông dịch\nmã máy:\n%s\nthông dịch:\n%s", c.ten, jit, tdich)
		}
		if jitCoMay && n == 0 {
			t.Errorf("%s: không có lần nào chạy bằng mã máy", c.ten)
		}
	}
}

// Sinh ngẫu nhiên hàm có nhiều biến số thực (vượt số xmm), gọi hàm khác giữa biểu thức,
// rồi so sánh với bộ thông dịch.
func TestGiaiDoan12NgauNhien(t *testing.T) {
	r := rand.New(rand.NewSource(12))
	soCT := 150
	if testing.Short() {
		soCT = 40
	}
	sai := 0
	for ct := 0; ct < soCT && sai < 3; ct++ {
		soBien := 3 + r.Intn(14)
		bien := []string{"p", "q"}
		var sinh func(d int) string
		sinh = func(d int) string {
			if d <= 0 || r.Intn(3) == 0 {
				switch r.Intn(4) {
				case 0:
					return fmt.Sprintf("%d.%d", r.Intn(5), r.Intn(10))
				case 1:
					return "i"
				}
				return bien[r.Intn(len(bien))]
			}
			if r.Intn(6) == 0 {
				return "phu(" + sinh(d-1) + ", " + sinh(d-1) + ")"
			}
			return "(" + sinh(d-1) + " " + []string{"+", "-", "*", "*"}[r.Intn(4)] + " " + sinh(d-1) + ")"
		}
		var b strings.Builder
		b.WriteString("hàm phu(u, v)\n    đặt w = u * 0.5 - v\n    đặt z = w + 1.25\n    trả về (w * z + u) * (v - w * 0.5) - (u * v + 1.0) * (z - w)\nhết\n")
		b.WriteString("hàm f(p, q)\n")
		for k := 0; k < soBien; k++ {
			fmt.Fprintf(&b, "    đặt v%d = %s\n", k, sinh(2))
			bien = append(bien, fmt.Sprintf("v%d", k))
		}
		b.WriteString("    lặp i từ 1 đến 4 làm\n")
		for k := 0; k < 3; k++ {
			fmt.Fprintf(&b, "        %s = %s\n", bien[2+r.Intn(soBien)], sinh(3))
		}
		b.WriteString("    hết\n    trả về " + strings.Join(bien, " + ") + "\nhết\n")
		b.WriteString("in(f(0.75, -1.25), f(2.0, 0.5))\n")
		src := b.String()
		jit, tdich, _ := chayHaiCach(t, src)
		if jit != tdich {
			sai++
			t.Errorf("chương trình %d khác bộ thông dịch\n%s\nmã máy: %s\nthông dịch: %s", ct, src, jit, tdich)
		}
	}
}

// Hàm có quá nhiều biến (hơn jitOToiDa ô nhớ) không dịch ra mã máy, vẫn chạy đúng.
func TestGiaiDoan12QuaNhieuBien(t *testing.T) {
	var b strings.Builder
	b.WriteString("hàm lon(n)\n    đặt t = 0.0\n")
	for k := 0; k < jitOToiDa+10; k++ {
		fmt.Fprintf(&b, "    đặt b%d = %d.5\n", k, k%7)
	}
	b.WriteString("    lặp i từ 1 đến n làm\n        t = t + b3 * i\n    hết\n    trả về t + b4100\nhết\nin(lon(10))\n")
	jit, tdich, n := chayHaiCach(t, b.String())
	if jit != tdich || n != 0 {
		t.Fatalf("mã máy %q, thông dịch %q, %d lần chạy bằng mã máy", jit, tdich, n)
	}
}
