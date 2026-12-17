package main

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"testing"
)

// Giai đoạn 7: mã máy (JIT) phải cho kết quả, lỗi, thông báo y hệt bộ thông dịch.

func chayHaiCach(t *testing.T, src string) (jit, tdich string, soMay int64) {
	t.Helper()
	cu := jitBat
	defer func() { jitBat = cu }()
	moTa := func(out string, e *VietError) string {
		if e != nil {
			return fmt.Sprintf("%s|LỖI dòng %d: %s", out, e.Line, e.Msg)
		}
		return out
	}
	jitBat = false
	o2, e2 := chayRa(t, src)
	jitBat = jitCoMay
	truoc := atomic.LoadInt64(&jitDem)
	o1, e1 := chayRa(t, src)
	return moTa(o1, e1), moTa(o2, e2), atomic.LoadInt64(&jitDem) - truoc
}

var giaiDoan7Ca = []struct {
	ten, src string
	may      bool // trên máy có JIT: phải có ít nhất một lần chạy bằng mã máy
}{
	{"fib", `hàm fib(n)
    nếu n < 2 thì
        trả về n
    hết
    trả về fib(n - 1) + fib(n - 2)
hết
in(fib(20), fib(1), fib(0))`, true},
	{"vòng lặp nguyên và thực", `hàm tong(n)
    đặt s = 0
    lặp i từ 1 đến n làm
        s = s + i * i % 7
    hết
    trả về s
hết
hàm pi(n)
    đặt s = 0.0
    đặt dau = 1.0
    lặp k từ 0 đến n - 1 làm
        s = s + dau / (2 * k + 1)
        dau = -dau
    hết
    trả về 4 * s
hết
in(tong(1000), pi(1000), tong(0), tong(-5))`, true},
	{"tràn số chuyển sang số lớn", `hàm giai_thua(n)
    đặt r = 1
    lặp i từ 1 đến n làm
        r = r * i
    hết
    trả về r
hết
in(giai_thua(20), giai_thua(21), giai_thua(30))
hàm cong(a, b)
    lặp i từ 1 đến 1 làm
        trả về a + b
    hết
hết
in(cong(9223372036854775807, 1), cong(-9223372036854775807 - 1, -1), cong(2, 3))`, true},
	{"chia, chia lấy nguyên, chia lấy dư", `hàm c(a, b, p)
    lặp i từ 1 đến 1 làm
        nếu p == 0 thì
            trả về a // b
        hết
        trả về a % b
    hết
    trả về 0
hết
hàm d(a, b)
    lặp i từ 1 đến 1 làm
        trả về a / b
    hết
    trả về 0
hết
đặt m = -9223372036854775807 - 1
lặp mỗi cặp trong [[7, 2], [-7, 2], [7, -2], [-7, -2], [6, 3], [-6, 3], [0, 5], [5, -1], [m, -1], [m, 1], [m, 7]] làm
    in(c(cặp[0], cặp[1], 0), c(cặp[0], cặp[1], 1), d(cặp[0], cặp[1]))
hết
in(d(1, 0))`, true},
	{"chia cho 0 báo lỗi đúng dòng", `hàm c(a, b)
    đặt s = 0
    lặp i từ 1 đến 3 làm
        s = s + a // b
    hết
    trả về s
hết
in(c(5, 2))
in(c(5, 0))`, true},
	{"lũy thừa", `hàm lt(a, b)
    lặp i từ 1 đến 1 làm
        trả về a ** b
    hết
    trả về 0
hết
in(lt(2, 10), lt(2, 62), lt(2, 63), lt(-2, 63), lt(0, 0), lt(1, 100), lt(-1, 101), lt(3, 0), lt(7, 64))
in(lt(2, -1))
in(lt(0, -1))`, true},
	{"so sánh số thực, NaN, vô cực", `hàm ss(a, b)
    đặt r = 0
    lặp i từ 1 đến 1 làm
        nếu a < b thì
            r = r + 1
        hết
        nếu a <= b thì
            r = r + 10
        hết
        nếu a > b thì
            r = r + 100
        hết
        nếu a >= b thì
            r = r + 1000
        hết
        nếu a == b thì
            r = r + 10000
        hết
        nếu a != b thì
            r = r + 100000
        hết
        nếu a thì
            r = r + 1000000
        hết
        nếu không a thì
            r = r + 10000000
        hết
    hết
    trả về r
hết
hàm ss2(a, b)
    lặp i từ 1 đến 1 làm
        trả về [a < b, a <= b, a > b, a >= b, a == b, a != b, không a]
    hết
hết
đặt vc = 1e308 * 10
đặt nan = vc - vc
lặp mỗi cặp trong [[1.0, 2.0], [2.0, 1.0], [1.5, 1.5], [nan, 1.0], [1.0, nan], [nan, nan], [vc, 1.0], [0.0, -0.0], [2, 2.0], [3, 2.5], [2.5, 3], [0.0, 0]] làm
    in(ss(cặp[0], cặp[1]))
hết`, true},
	{"phép trộn nguyên và thực, logic", `hàm f(a, b)
    lặp i từ 1 đến 1 làm
        trả về a * b + a / b - b
    hết
    trả về 0.0
hết
hàm g(a, b)
    lặp i từ 1 đến 1 làm
        trả về (a và b) + (a hoặc b) * 10
    hết
    trả về 0
hết
hàm h(a, b)
    lặp i từ 1 đến 1 làm
        trả về (a < b) == (b > a) và không (a == b)
    hết
    trả về sai
hết
in(f(3, 2.5), f(2.5, 4), f(1.0, 3.0))
in(g(0, 5), g(3, 0), g(3, 4), g(0, 0))
in(h(1, 2), h(2, 2), h(1.5, 2))
in(f(1.0, 0.0))`, true},
	{"đổi dấu", `hàm am(a)
    lặp i từ 1 đến 1 làm
        trả về -a
    hết
hết
in(am(5), am(-0.0), am(0.0), am(2.5), am(-9223372036854775807 - 1))`, true},
	{"biến ở ngoài và gán lại tên hàm", `đặt he_so = 3
hàm nhan(x)
    trả về x * he_so
hết
hàm tong(n)
    đặt s = 0
    lặp i từ 1 đến n làm
        s = s + nhan(i)
    hết
    trả về s
hết
in(tong(10))
he_so = 2.5
in(tong(10))
he_so = 4
in(tong(10))
nhan = hàm(x)
    trả về x + 1
hết
in(tong(10))
he_so = "a"
nhan = hàm(x)
    trả về x
hết
in(tong(4))`, true},
	{"bao đóng", `hàm tao(k)
    hàm cong(n)
        đặt s = 0
        lặp i từ 1 đến n làm
            s = s + k
        hết
        trả về s
    hết
    trả về cong
hết
đặt a = tao(2)
đặt b = tao(1.5)
in(a(10), b(10), a(3))`, true},
	{"đệ quy quá sâu", `hàm sau(n)
    nếu n == 0 thì
        trả về 0
    hết
    trả về 1 + sau(n - 1)
hết
in(sau(5000))
in(sau(20000))`, true},
	{"hàm có kiểu", `hàm f(a: nguyên, b: số): số
    đặt s: số = 0
    lặp i từ 1 đến a làm
        s = s + b
    hết
    trả về s
hết
in(f(3, 2), f(3, 0.5))
hàm g(n: nguyên): nguyên
    lặp i từ 1 đến n làm
        nếu i == 3 thì
            trả về i
        hết
    hết
hết
in(g(5))
in(g(2))`, true},
	{"khi, thoát, tiếp", `hàm f(n)
    đặt i = 0
    đặt s = 0
    khi i < n làm
        i = i + 1
        nếu i % 3 == 0 thì
            tiếp
        hết
        nếu i > 50 thì
            thoát
        hết
        s = s + i
    hết
    lặp j từ 10 đến 1 bước -2 làm
        s = s * 2 + j
        nếu j == 4 thì
            thoát
        hết
    hết
    trả về s * 1000 + i
hết
hàm g(n)
    đặt s = 0
    lặp j từ 1 đến n làm
        nếu j % 2 == 0 thì
            tiếp
        hết
        s = s + j
    hết
    trả về s + j
hết
in(f(100), f(10), g(9))
in(g(0))`, true},
	{"bước 0 và cận lớn", `hàm f(a, b, s)
    đặt d = 0
    lặp i từ a đến b bước s làm
        d = d + 1
    hết
    trả về d
hết
in(f(1, 10, 3), f(10, 1, -3), f(5, 1, 1), f(2305843009213693952, 2305843009213693954, 1))
in(f(1, 3, 0))`, true},
	{"gán biến ngoài: không dịch, vẫn đúng", `đặt dem = 0
hàm f(n)
    lặp i từ 1 đến n làm
        dem = dem + i
    hết
    trả về dem
hết
in(f(10), dem)`, false},
	{"hàm không trả về gì", `hàm f(n)
    đặt s = 0
    lặp i từ 1 đến n làm
        s = s + i
    hết
hết
hàm g(n)
    lặp i từ 1 đến n làm
        f(i)
    hết
    trả về n
hết
in(f(3), g(4))`, true},
	{"đệ quy lẫn nhau, trả về logic", `hàm chan(n)
    nếu n == 0 thì
        trả về đúng
    hết
    trả về le(n - 1)
hết
hàm le(n)
    nếu n == 0 thì
        trả về sai
    hết
    trả về chan(n - 1)
hết
in(chan(100), le(77), chan(7))`, true},
	{"biểu thức điều kiện", `hàm f(n)
    đặt s = 0
    lặp i từ 1 đến n làm
        s = s + (i nếu i % 2 == 0 khác -i)
    hết
    trả về s
hết
in(f(10), f(7))`, true},
	{"đổi kiểu đối số", `hàm f(a)
    đặt s = a
    lặp i từ 1 đến 3 làm
        s = s + a
    hết
    trả về s
hết
in(f(1), f(1.5), f("x"), f(2))
in(f(đúng))`, true},
	{"nhiều biến (vượt số thanh ghi), vòng lồng nhau", `hàm f(n, m)
    đặt a = 1
    đặt b = 2
    đặt c = 3.5
    đặt d = 4
    đặt e = 5
    đặt g = 6
    đặt h = 7.25
    đặt k = 8
    đặt q = 9
    lặp i từ 1 đến n làm
        lặp j từ i đến 1 bước -1 làm
            a = a + i * j % 5
            b = b + a % 3
            c = c * 0.5 + i
            d = d + b - a
            e = e + d % 7
            g = (g + e) % 1000
            h = h + c / (j + 0.5)
            k = k + g // 3
            q = q + (1 nếu h > c khác 2)
        hết
        lặp j từ 1 đến m bước i làm
            a = a - 1
        hết
    hết
    trả về a + b + d + e + g + k + q + c + h
hết
hàm g2(x, y)
    trả về f(x, y) + f(y, x)
hết
in(f(5, 7), f(20, 3), g2(4, 9), f(0, 0))`, true},
	{"luồng riêng chạy mã máy", `hàm fib(n)
    nếu n < 2 thì
        trả về n
    hết
    trả về fib(n - 1) + fib(n - 2)
hết
in(song_song(dải(10, 18), fib, 4))
đặt t = luồng_riêng(fib, 15)
in(chờ(t))`, true},
}

func TestGiaiDoan7GiongBoThongDich(t *testing.T) {
	for _, c := range giaiDoan7Ca {
		jit, tdich, n := chayHaiCach(t, c.src)
		if jit != tdich {
			t.Errorf("%s: mã máy khác bộ thông dịch\nmã máy:\n%s\nthông dịch:\n%s", c.ten, jit, tdich)
		}
		if jitCoMay && c.may && n == 0 {
			t.Errorf("%s: không có lần nào chạy bằng mã máy", c.ten)
		}
		if !c.may && n != 0 {
			t.Errorf("%s: không được dịch nhưng đã chạy bằng mã máy %d lần", c.ten, n)
		}
	}
}

func TestGiaiDoan7InRa(t *testing.T) {
	if testing.Verbose() {
		for _, c := range giaiDoan7Ca {
			jit, _, n := chayHaiCach(t, c.src)
			t.Logf("== %s (%d lần mã máy)\n%s", c.ten, n, jit)
		}
	}
}

// Sinh ngẫu nhiên nhiều biểu thức số học / logic và so sánh mã máy với bộ thông dịch.
func TestGiaiDoan7NgauNhien(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	soCT := 250
	if testing.Short() {
		soCT = 60
	}
	ops := []string{"+", "-", "*", "/", "//", "%", "**", "<", "<=", ">", ">=", "==", "!="}
	la := []string{"a", "b", "c", "i", "1", "2", "3", "0", "7", "-1", "100"}
	tiLeThuc := 12
	var sinh func(d int) string
	sinh = func(d int) string {
		if d <= 0 || r.Intn(5) == 0 {
			if r.Intn(tiLeThuc) == 0 {
				return []string{"0.5", "2.0", "-1.5"}[r.Intn(3)]
			}
			return la[r.Intn(len(la))]
		}
		switch r.Intn(14) {
		case 0:
			return "(-" + sinh(d-1) + ")"
		case 1:
			return "(không " + sinh(d-1) + ")"
		case 2:
			return "(" + sinh(d-1) + " và " + sinh(d-1) + ")"
		case 3:
			return "(" + sinh(d-1) + " hoặc " + sinh(d-1) + ")"
		case 4:
			return "(" + sinh(d-1) + " nếu " + sinh(d-1) + " khác " + sinh(d-1) + ")"
		}
		return "(" + sinh(d-1) + " " + ops[r.Intn(len(ops))] + " " + sinh(d-1) + ")"
	}
	vao := `[[0, 1, 2], [3, -7, 5], [-9223372036854775807 - 1, -1, 3], [9223372036854775807, 2, -3],
[4611686018427387904, 4, 62], [100, 0, 0], [-5, 3, 64], [2147483648, 2147483648, 1], [12, -12, 31],
[0.5, -2.0, 3], [1e308, 2.5, -1], [-0.0, 0.25, 7], [3, 1.5, 0.0]]`
	sai := 0
	var tongMay int64
	defer func() { t.Logf("%d chương trình, %d lần chạy bằng mã máy", soCT, tongMay) }()
	for k := 0; k < soCT && sai < 5; k++ {
		if k%2 == 1 {
			tiLeThuc = 3
		} else {
			tiLeThuc = 12
		}
		src := fmt.Sprintf(`hàm f(a, b, c)
    đặt s = 0
    lặp i từ 1 đến 2 làm
        nếu i == 2 thì
            trả về %s
        hết
        s = s + i
    hết
hết
lặp mỗi v trong %s làm
    thử
        in(f(v[0], v[1], v[2]))
    bắt e
        in("lỗi:", e)
    hết
hết`, sinh(4), vao)
		jit, tdich, n := chayHaiCach(t, src)
		tongMay += n
		if jit != tdich {
			sai++
			t.Errorf("chương trình %d khác nhau:\n%s\nmã máy:\n%s\nthông dịch:\n%s", k, src, jit, tdich)
		}
	}
}
