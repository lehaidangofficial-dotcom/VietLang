package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// Giai đoạn 9: mã máy đọc / ghi mảng_số, đọc danh sách số, gọi độ_dài, căn, tuyệt_đối.
// Mọi chương trình phải in ra đúng như bộ thông dịch, kể cả khi mã máy phải bỏ giữa
// chừng (các phần tử đã ghi phải được trả về như cũ trước khi chạy lại).

var giaiDoan9Ca = []struct {
	ten, src string
	may      bool
}{
	{"sàng số nguyên tố trên mảng byte", `hàm sang(a, n)
    lặp i từ 2 đến n làm
        a[i] = 1
    hết
    đặt i = 2
    khi i * i <= n làm
        nếu a[i] == 1 thì
            đặt j = i * i
            khi j <= n làm
                a[j] = 0
                j = j + i
            hết
        hết
        i = i + 1
    hết
    đặt dem = 0
    lặp k từ 0 đến độ_dài(a) - 1 làm
        dem = dem + a[k]
    hết
    trả về dem
hết
in(sang(mảng_số("byte", 1001), 1000), sang(mảng_số("byte", 200001), 200000))`, true},
	{"mọi kiểu mảng: đọc, ghi, quấn vòng, đổi kiểu", `hàm ghi(a, x)
    lặp i từ 0 đến độ_dài(a) - 1 làm
        a[i] = x * (i + 1)
    hết
    a[-1] = a[0] + a[-2]
    trả về a[-1]
hết
hàm dung_sai(b)
    lặp i từ 0 đến 1 làm
        b[i] = i == 0
    hết
    trả về b[0] + b[1]
hết
lặp mỗi k trong ["byte", "nguyên16", "nguyên32", "nguyên64", "thực32", "thực64"] làm
    lặp mỗi x trong [3, 100, 40000, 3000000000, 2.75, -1.5, 1e10, -7] làm
        đặt a = mảng_số(k, 4)
        in(k, x, ghi(a, x), a)
    hết
    đặt b = mảng_số(k, 2)
    in(dung_sai(b), b)
hết`, true},
	{"chỉ số ngoài phạm vi sau khi đã ghi", `hàm f(a, n)
    lặp i từ 0 đến n làm
        a[i] = a[i] + 1
    hết
    trả về n
hết
đặt a = mảng_số("nguyên64", 5)
in(f(a, 4), a)
thử
    f(a, 5)
bắt e
    in("lỗi:", e)
hết
in(a)
thử
    f(a, -1 - 9)
bắt e
    in("lỗi:", e)
hết
in(a)`, true},
	{"tràn số sau khi đã ghi: chạy lại đúng một lần", `hàm f(a)
    a[0] = a[0] + 1
    a[1] = a[1] * 2
    đặt x = 9223372036854775807
    lặp i từ 1 đến 3 làm
        x = x + a[2]
    hết
    trả về x
hết
đặt a = mảng_số("nguyên64", 3)
a[1] = 3
in(f(a), a)
a[2] = 1
in(f(a), a)
in(f(a), a)`, true},
	{"số thực không đổi được sang nguyên", `hàm f(a, x)
    lặp i từ 0 đến 2 làm
        a[i] = x / (i + 0.0) nếu i > 0 khác x
    hết
    trả về a[0]
hết
đặt a = mảng_số("nguyên32", 3)
in(f(a, 7.9), a)
in(f(a, 0.0), a)
in(f(a, -1e300), a)`, true},
	{"danh sách số nguyên, thực, lẫn kiểu", `hàm tong(ds)
    đặt t = 0
    lặp i từ 0 đến độ_dài(ds) - 1 làm
        t = t + ds[i] * ds[-1 - i]
    hết
    trả về t
hết
hàm tongf(ds)
    đặt t = 0.0
    lặp i từ 0 đến độ_dài(ds) - 1 làm
        t = t + ds[i]
    hết
    trả về t
hết
in(tong([1, 2, 3, 4]), tong([]), tong([5]), tong([1, 2.5, 3]), tong([1, "a"]))
in(tongf([1.5, 2.5]), tongf([0.5, 1]))
thử
    in(tongf([1.0, rỗng]))
bắt e
    in("lỗi:", e)
hết
in(tong([9223372036854775807, 2]))
thử
    in(tong([1, [2]]))
bắt e
    in("lỗi:", e)
hết`, true},
	{"căn, tuyệt_đối, độ_dài", `hàm f(x, a)
    đặt s = 0.0
    lặp i từ 0 đến độ_dài(a) - 1 làm
        s = s + căn(a[i]) + tuyệt_đối(x - a[i])
    hết
    trả về s + tuyệt_đối(x) + căn(x * x)
hết
in(f(3, [1, 4, 9]), f(-2.5, [0.25, 2]), f(-9223372036854775807 - 1, [1]))
thử
    in(f(1, [4, -1]))
bắt e
    in("lỗi:", e)
hết
in(f(2, mảng_số("thực32", [0.5, 8])))`, true},
	{"mảng ở ngoài, bí danh, truyền cho hàm khác", `đặt chung = mảng_số("thực64", 6)
hàm ghi_vao(b, i, x)
    b[i] = x
    trả về b[i]
hết
hàm f(n)
    đặt b = chung
    lặp i từ 0 đến n làm
        ghi_vao(b, i, i * 1.5)
        chung[i] = chung[i] + 1
    hết
    trả về b[n]
hết
in(f(4), chung)
thử
    f(6)
bắt e
    in("lỗi:", e)
hết
in(chung)`, true},
	{"ghi nhiều hơn sức chứa nhật ký rồi lỗi", `hàm f(a, n)
    lặp lan từ 1 đến 3 làm
        lặp i từ 0 đến độ_dài(a) - 1 làm
            a[i] = a[i] + lan
        hết
    hết
    trả về a[n]
hết
đặt a = mảng_số("nguyên16", 70000)
in(f(a, 5), a[69999])
thử
    in(f(a, 70000))
bắt e
    in("lỗi:", e)
hết
in(a[0], a[69999])
in(f(a, -1), a[1])`, true},
	{"tên hàm có sẵn bị gán lại", `hàm độ_dài_ds(ds)
    đặt t = 0
    lặp i từ 0 đến độ_dài(ds) - 1 làm
        t = t + ds[i]
    hết
    trả về t
hết
in(độ_dài_ds([1, 2, 3]))
đặt độ_dài = hàm(x)
    trả về 1
hết
in(độ_dài_ds([1, 2, 3]))`, true},
	{"không dịch: ghi vào danh sách, trả về mảng", `hàm f(ds)
    lặp i từ 0 đến độ_dài(ds) - 1 làm
        ds[i] = ds[i] * 2
    hết
    trả về ds
hết
hàm g(a)
    lặp i từ 0 đến 1 làm
        a[i] = 1
    hết
    trả về a
hết
in(f([1, 2]), g(mảng_số("byte", 2)))`, false},
	{"luồng thật với mảng", `hàm tong(a)
    đặt t = 0
    lặp i từ 0 đến độ_dài(a) - 1 làm
        a[i] = i
        t = t + a[i]
    hết
    trả về t
hết
hàm chay(n)
    trả về tong(mảng_số("nguyên64", n))
hết
in(song_song([10, 100, 1000, 70000], chay, 4))
đặt l = luồng_riêng(chay, 500)
in(chờ(l))`, true},
}

func TestGiaiDoan9GiongBoThongDich(t *testing.T) {
	for _, c := range giaiDoan9Ca {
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
		if testing.Verbose() {
			t.Logf("== %s (%d lần mã máy)\n%s", c.ten, n, jit)
		}
	}
}

// Sinh ngẫu nhiên nhiều đoạn đọc / ghi mảng (chỉ số có thể âm, ngoài phạm vi, giá trị
// có thể tràn, là số thực...) và so sánh với bộ thông dịch, cả nội dung mảng sau đó.
func TestGiaiDoan9NgauNhien(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	soCT := 200
	if testing.Short() {
		soCT = 50
	}
	kieu := []string{"byte", "nguyên16", "nguyên32", "nguyên64", "thực32", "thực64"}
	la := []string{"i", "x", "1", "2", "-1", "7", "0.5", "a[i]", "a[0]", "a[-1]", "b[i % 3]", "độ_dài(a)", "4611686018427387904"}
	var sinh func(d int) string
	sinh = func(d int) string {
		if d <= 0 || r.Intn(4) == 0 {
			return la[r.Intn(len(la))]
		}
		switch r.Intn(8) {
		case 0:
			return "tuyệt_đối(" + sinh(d-1) + ")"
		case 1:
			return "a[" + sinh(d-1) + " % 5]"
		case 2:
			return "b[" + sinh(d-1) + " % 4]"
		}
		return "(" + sinh(d-1) + " " + []string{"+", "-", "*", "//", "%"}[r.Intn(5)] + " " + sinh(d-1) + ")"
	}
	sai := 0
	var tongMay int64
	defer func() { t.Logf("%d chương trình, %d lần chạy bằng mã máy", soCT, tongMay) }()
	for k := 0; k < soCT && sai < 5; k++ {
		var than strings.Builder
		for j := 0; j < 1+r.Intn(3); j++ {
			fmt.Fprintf(&than, "        a[%s] = %s\n", []string{"i", "i - 3", "i * 2", "x % 7", "-1"}[r.Intn(5)], sinh(3))
		}
		src := fmt.Sprintf(`hàm f(a, b, x)
    lặp i từ 0 đến 3 làm
%s    hết
    trả về a[0] + a[-1]
hết
lặp mỗi x trong [0, 3, -2, 9223372036854775807, 2.5] làm
    đặt a = mảng_số("%s", 5)
    lặp i từ 0 đến 4 làm
        a[i] = i * 3 - 4
    hết
    lặp lan từ 1 đến 2 làm
        thử
            in(f(a, [1, 5, 9, -2], x))
        bắt e
            in("lỗi:", e)
        hết
        in(a)
    hết
hết`, than.String(), kieu[r.Intn(len(kieu))])
		jit, tdich, n := chayHaiCach(t, src)
		tongMay += n
		if jit != tdich {
			sai++
			t.Errorf("chương trình %d khác nhau:\n%s\nmã máy:\n%s\nthông dịch:\n%s", k, src, jit, tdich)
		}
	}
	if jitCoMay && tongMay == 0 {
		t.Errorf("không có lần nào chạy bằng mã máy")
	}
}

// Chia cho hằng số (dịch bit / nhân "ma thuật") phải giống hệt phép chia thường, cả với
// số âm, số rất lớn, -2^63.
func TestGiaiDoan9ChiaHang(t *testing.T) {
	r := rand.New(rand.NewSource(99))
	cs := []int64{2, 3, 5, 7, 10, 16, 1000, 1024, 1 << 30, 2147483647, 641, 274177}
	for i := 0; i < 20; i++ {
		cs = append(cs, 2+r.Int63n(2147483645))
	}
	xs := []string{"0", "1", "-1", "9223372036854775807", "-9223372036854775807 - 1", "4611686018427387904",
		"-4611686018427387905", "2147483647", "-2147483648"}
	for i := 0; i < 20; i++ {
		xs = append(xs, fmt.Sprint(r.Int63()-r.Int63()))
	}
	var b strings.Builder
	for i, c := range cs {
		for j, op := range []string{"//", "%", "/"} {
			fmt.Fprintf(&b, `hàm f%d_%d(x)
    đặt s = 0
    lặp i từ 0 đến 0 làm
        s = x %s %d
    hết
    trả về s
hết
`, i, j, op, c)
		}
	}
	fmt.Fprintf(&b, "lặp mỗi x trong [%s] làm\n", strings.Join(xs, ", "))
	for i := range cs {
		fmt.Fprintf(&b, "    in(f%d_0(x), f%d_1(x), f%d_2(x), f%d_2(x * %d))\n", i, i, i, i, cs[i])
	}
	b.WriteString("hết\n")
	jit, tdich, n := chayHaiCach(t, b.String())
	if jit != tdich {
		t.Errorf("chia cho hằng số: mã máy khác bộ thông dịch\nmã máy:\n%s\nthông dịch:\n%s", jit, tdich)
	}
	if jitCoMay && n == 0 {
		t.Errorf("không có lần nào chạy bằng mã máy")
	}
	t.Logf("%d lần chạy bằng mã máy", n)
}
