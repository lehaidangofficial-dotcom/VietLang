package main

import (
	"math/rand"
	"slices"
	"testing"
)

// Giai đoạn 13: danh sách lưu thẳng số, mã máy đọc / ghi / thêm phần tử, dịch riêng vòng
// lặp nóng, sắp xếp theo cơ số. Kết quả, lỗi, thông báo phải y hệt bộ thông dịch.

var giaiDoan13Ca = []struct {
	ten, src string
	may      byte // 'c': phải chạy bằng mã máy ít nhất một lần; 'k': không được; '?': tùy
}{
	{"thêm, đọc, sắp xếp trong hàm không dịch được cả hàm", `hàm ds_so(n)
    đặt ds = []
    lặp i từ 0 đến n - 1 làm
        thêm(ds, (i * 7919) % 10007)
    hết
    đặt t = 0
    lặp i từ 0 đến n - 1 làm
        t = t + ds[i]
    hết
    đặt s = sắp_xếp(ds)
    in(t, s[0], s[n // 2], s[n - 1], độ_dài(s), i)
    trả về t + s[n // 2]
hết
in(ds_so(5000), ds_so(100))`, 'c'},
	{"biến khai báo trong vòng lặp còn lại sau vòng lặp", `đặt t = 0
lặp i từ 1 đến 200 làm
    đặt b = i * 2
    t = t + b
    nếu i > 1000 thì
        đặt khong_bao_gio = 1
    hết
hết
in(t, i, b)
in(khong_bao_gio)`, 'c'},
	{"vòng lặp con", `đặt t = 0
lặp i từ 1 đến 100 làm
    lặp j từ 1 đến i làm
        đặt c = i * j
        t = t + c % 13
    hết
hết
in(t, i, j, c)`, 'c'},
	{"vòng lặp con không chạy lần nào", `đặt t = 0
lặp i từ 1 đến 100 làm
    lặp j từ 1 đến 0 làm
        t = t + 1
    hết
    t = t + i
hết
in(t, i)
in(j)`, 'c'},
	{"tràn số giữa chừng: trả danh sách về như cũ rồi chạy lại", `đặt ds = [1, 2, 3]
đặt t = 1
lặp i từ 1 đến 100 làm
    thêm(ds, i)
    ds[0] = ds[0] + 1
    t = t * 3
hết
in(độ_dài(ds), ds[0], ds[102], t)`, '?'},
	{"danh sách số thực", `đặt ds = [0.5, 1.5]
lặp i từ 1 đến 300 làm
    thêm(ds, i * 0.25)
    ds[0] = ds[0] + 0.5
hết
in(độ_dài(ds), ds[0], ds[301], tổng(ds), lớn_nhất(ds), nhỏ_nhất(ds))`, 'c'},
	{"thêm số thực vào danh sách số nguyên giữa chừng", `đặt ds = []
lặp i từ 1 đến 300 làm
    thêm(ds, i / 4)
hết
in(độ_dài(ds), ds[0], ds[3], ds[299], tổng(ds))`, '?'},
	{"danh sách có kiểu", `đặt ds: danh_sách[nguyên] = []
lặp i từ 1 đến 300 làm
    thêm(ds, i)
hết
in(độ_dài(ds), ds[299])
đặt dc: danh_sách[chuỗi] = []
lặp i từ 1 đến 300 làm
    thêm(dc, i)
hết`, '?'},
	{"gán vào hằng trong vòng lặp", `hằng k = 5
lặp i từ 1 đến 300 làm
    k = i
hết`, 'k'},
	{"thoát, tiếp", `đặt t = 0
lặp i từ 1 đến 1000 làm
    nếu i % 3 == 0 thì
        tiếp
    hết
    nếu i > 700 thì
        thoát
    hết
    t = t + i
hết
in(t, i)`, 'c'},
	{"gán biến toàn cục từ vòng lặp trong hàm", `đặt g = 0
hàm f(n)
    in("bắt đầu")
    lặp i từ 1 đến n làm
        g = g + i
    hết
    trả về i
hết
in(f(500), g)`, 'c'},
	{"trả về trong vòng lặp: để bộ thông dịch lo", `hàm f(n)
    in("x")
    lặp i từ 1 đến n làm
        nếu i * i > 5000 thì
            trả về i
        hết
    hết
    trả về -1
hết
in(f(1000))`, 'k'},
	{"hai biến cùng một danh sách", `đặt a = [1]
đặt b = a
lặp i từ 1 đến 300 làm
    thêm(a, i)
    b[0] = b[0] + độ_dài(b)
hết
in(độ_dài(a), độ_dài(b), a[0], b[300])`, 'c'},
	{"danh sách nhiều loại: đọc phần tử chuỗi thì chạy lại bằng bộ thông dịch", `đặt ds = [1, 2, 3]
lặp i từ 1 đến 100 làm
    thêm(ds, i)
hết
thêm(ds, "a")
đặt t = 0
lặp i từ 0 đến 103 làm
    t = t + ds[i]
hết
in(t)`, '?'},
	{"gọi hàm dịch được trong vòng lặp", `hàm vuong(x)
    trả về x * x
hết
đặt ds = []
lặp i từ 1 đến 500 làm
    thêm(ds, vuong(i) % 97)
hết
in(tổng(ds), độ_dài(ds))`, 'c'},
	{"'đặt' trùng tên biến toàn cục trong hàm", `đặt g = 7
hàm f()
    lặp i từ 1 đến 300 làm
        đặt g = i
    hết
    trả về g
hết
in(f(), g)`, '?'},
	{"chỉ số ngoài phạm vi", `đặt ds = dải(100)
đặt t = 0
lặp i từ 0 đến 100 làm
    t = t + ds[i]
hết`, '?'},
	{"chỉ số âm, ghi danh sách", `đặt ds = dải(200)
lặp i từ 1 đến 200 làm
    ds[-i] = ds[-i] * 2
hết
in(ds[0], ds[199], tổng(ds))`, 'c'},
	{"lặp mỗi trên danh sách đang thêm phần tử", `đặt ds = [1, 2, 3]
lặp mỗi x trong ds làm
    thêm(ds, x * 10)
hết
in(ds)`, 'k'},
	{"hàm có sẵn trên danh sách lưu thẳng số", `đặt a = dải(1, 6)
in(a, đảo(a), tổng(a), lớn_nhất(a), nhỏ_nhất(a), chứa(a, 3), chứa(a, 3.0), chứa(a, 9))
in(a == [1, 2, 3, 4, 5], [1.5, 2.5] == [1.5, 2.5], a == [1, 2, 3, 4, 5.0], độ_dài(a))
in(tổng([9223372036854775807, 1]), sắp_xếp([3, -1, 2], đúng), sắp_xếp([2.5, 1.5]))
đặt b = [1, 2]
thêm(b, "x")
in(b, tổng([]), tổng([0.5]))`, '?'},
}

func TestGiaiDoan13GiongBoThongDich(t *testing.T) {
	for _, c := range giaiDoan13Ca {
		jit, tdich, n := chayHaiCach(t, c.src)
		if jit != tdich {
			t.Errorf("%s: mã máy khác bộ thông dịch\nmã máy:\n%s\nthông dịch:\n%s", c.ten, jit, tdich)
		}
		if jitCoMay && c.may == 'c' && n == 0 {
			t.Errorf("%s: không có lần nào chạy bằng mã máy", c.ten)
		}
		if c.may == 'k' && n != 0 {
			t.Errorf("%s: không được dịch nhưng đã chạy bằng mã máy %d lần", c.ten, n)
		}
	}
}

func TestGiaiDoan13InRa(t *testing.T) {
	if testing.Verbose() {
		for _, c := range giaiDoan13Ca {
			jit, _, n := chayHaiCach(t, c.src)
			t.Logf("== %s (%d lần mã máy)\n%s", c.ten, n, jit)
		}
	}
}

// Sắp xếp theo cơ số phải ra đúng như slices.Sort, với đủ loại khoảng giá trị.
func TestGiaiDoan13SapXepCoSo(t *testing.T) {
	r := rand.New(rand.NewSource(13))
	sinh := []func() int64{
		func() int64 { return r.Int63n(10007) },
		func() int64 { return r.Int63n(1<<20) - 1<<19 },
		func() int64 { return r.Int63() - r.Int63() },
		func() int64 { return int64(r.Uint64()) },
		func() int64 { return 42 },
		func() int64 { return []int64{-1 << 63, 1<<63 - 1, 0, -1}[r.Intn(4)] },
		func() int64 { return r.Int63n(5) << 40 },
	}
	for k, f := range sinh {
		for _, n := range []int{0, 1, 5, 4095, 4096, 20000} {
			a := make([]int64, n)
			for i := range a {
				a[i] = f()
			}
			goc := slices.Clone(a)
			b := sapXepSo(a)
			if !slices.Equal(a, goc) {
				t.Fatalf("kiểu %d, n=%d: sapXepSo sửa dãy gốc", k, n)
			}
			slices.Sort(goc)
			if !slices.Equal(b, goc) {
				t.Fatalf("kiểu %d, n=%d: sắp xếp sai", k, n)
			}
		}
	}
}

// Danh sách đổi qua lại giữa dạng lưu thẳng số và dạng chung không làm sai giá trị.
func TestGiaiDoan13DoiDang(t *testing.T) {
	l := &List{}
	for i := 0; i < 1000; i++ {
		l.them(int64(i))
	}
	if l.loai() != lkNguyen || l.dai() != 1000 {
		t.Fatalf("danh sách số nguyên phải lưu thẳng số: loại %d, dài %d", l.loai(), l.dai())
	}
	l.dat(5, 2.5)
	if l.loai() != lkChung || l.dai() != 1000 || l.lay(5, nil) != Value(2.5) || l.lay(999, nil) != Value(int64(999)) {
		t.Fatalf("đổi sang dạng chung sai")
	}
	f := &List{}
	f.them(1.5)
	f.them(int64(2))
	if f.loai() != lkChung || f.lay(0, nil) != Value(1.5) || f.lay(1, nil) != Value(int64(2)) {
		t.Fatalf("thêm số nguyên vào danh sách số thực sai")
	}
}
