package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// Giai đoạn 8: thuộc tính theo hình dạng, gọi phương thức nhanh, từ điển khóa chuỗi /
// số nguyên. Kết quả phải y hệt bản 1.5 (đầu ra mong đợi dưới đây lấy từ bản 1.5).

var giaiDoan8Ca = []struct{ ten, src, mong string }{
	{"lớp, kế thừa, thuộc tính, phương thức, lỗi", `lớp A
    đặt dem = 0
    hàm khởi_tạo(x)
        này.x = x
    hết
    hàm lay()
        trả về này.x
    hết
    hàm ten()
        trả về "A"
    hết
hết
lớp B kế_thừa A
    hàm khởi_tạo(x, y)
        cha.khởi_tạo(x)
        này.y = y
    hết
    hàm ten()
        trả về "B<" + cha.ten() + ">"
    hết
hết
lớp C kế_thừa B
hết
đặt ds = [A(1), B(2, 3), C(4, 5), A(6)]
lặp mỗi d trong ds làm
    in(d.lay(), d.ten(), d.dem)
hết
# thuộc tính thêm sau, thứ tự khác nhau
đặt p = A(1)
đặt q = A(2)
p.a = 10
p.b = 20
q.b = 30
q.a = 40
in(p.a, p.b, q.a, q.b, p.x, q.x)
# thuộc tính che phương thức
p.lay = hàm()
    trả về 99
hết
in(p.lay(), q.lay())
# nhiều hình dạng tại cùng một chỗ đọc
đặt nhieu = []
lặp i từ 0 đến 99 làm
    đặt o = A(i)
    lặp j từ 0 đến i % 7 làm
        o.dem = o.dem + j
    hết
    nếu i % 3 == 0 thì
        o.z = i
    hết
    thêm(nhieu, o)
hết
đặt t = 0
lặp mỗi o trong nhieu làm
    t = t + o.x + o.dem
hết
in(t)
# gọi sai số tham số
thử
    p.ten(1)
bắt e
    in("lỗi:", e)
hết
thử
    B(1)
bắt e
    in("lỗi:", e)
hết
thử
    in(p.khong_co)
bắt e
    in("lỗi:", e)
hết
thử
    C(1, 2).khong_co(3)
bắt e
    in("lỗi:", e)
hết
# phương thức như giá trị
đặt f = q.lay
in(f())
# lớp không có khởi_tạo
lớp D
    đặt a = 5
hết
đặt dd = D()
in(dd.a)
thử
    D(1)
bắt e
    in("lỗi:", e)
hết
# biến tên cha trong phương thức không dùng lớp cha
lớp E
    hàm khởi_tạo()
        này.v = 1
    hết
    hàm f(cha)
        trả về cha + này.v
    hết
hết
in(E().f(41))`,
		`1 A 0
2 B<A> 0
4 B<A> 0
6 A 0
10 20 40 30 1 2
99 2
5735
lỗi: Phương thức 'ten' cần 0 tham số nhưng được truyền 1
lỗi: Phương thức 'khởi_tạo' cần 2 tham số nhưng được truyền 1
lỗi: Đối tượng của lớp 'A' không có thuộc tính hay phương thức 'khong_co'
lỗi: Đối tượng của lớp 'C' không có thuộc tính hay phương thức 'khong_co'
2
5
lỗi: Lớp 'D' không có 'khởi_tạo' nên không nhận tham số
42
`},
	{"từ điển nhiều loại khóa", `đặt d = {}
d["a"] = 1
d["b"] = 2
in(d, d["a"], chứa(d, "c"), chứa(d, 1))
d[1] = "một"
in(d, d[1], d[1.0], d["b"])
xóa_khóa(d, "a")
in(d, độ_dài(d), d[1])
đặt e = {}
e[3] = "ba"
e[2.0] = "hai"
in(e, e[2], e[3.0], chứa(e, "3"))
e["x"] = 1
xóa_khóa(e, 3)
in(e, e[2], e["x"])
đặt f = {rỗng: 1, đúng: 2, "s": 3, 4: 4}
in(f, f[rỗng], f[đúng], f[4.0])
thử
    in(d[[1]])
bắt e2
    in("lỗi:", e2)
hết
thử
    in(d["không"])
bắt e2
    in("lỗi:", e2)
hết
đặt g = {}
lặp i từ 0 đến 20 làm
    g["k" + chuỗi(i % 5)] = i
hết
xóa_khóa(g, "k2")
g["k2"] = -1
in(g)
lặp mỗi k trong g làm
    in(k, g[k])
hết`,
		`{"a": 1, "b": 2} 1 sai sai
{"a": 1, "b": 2, 1: "một"} một một 2
{"b": 2, 1: "một"} 2 một
{3: "ba", 2: "hai"} hai ba sai
{2: "hai", "x": 1} hai 1
{rỗng: 1, đúng: 2, "s": 3, 4: 4} 1 2 4
lỗi: Khóa của từ điển phải là số, chuỗi hoặc logic
lỗi: Không có khóa "không" trong từ điển
{"k0": 20, "k1": 16, "k3": 18, "k4": 19, "k2": -1}
k0 20
k1 16
k3 18
k4 19
k2 -1
`},
	{"đối tượng qua luồng riêng và song_song", `lớp P
    hàm khởi_tạo(x)
        này.x = x
    hết
    hàm gap(k)
        trả về P(này.x * k)
    hết
hết
hàm tinh(n)
    đặt p = P(1)
    đặt t = 0
    lặp i từ 1 đến n làm
        đặt q = p.gap(i % 3 + 1)
        nếu i % 2 == 0 thì
            q.y = i
            t = t + q.y
        hết
        t = t + q.x
    hết
    trả về t
hết
in(song_song(dải(1, 9), hàm(x)
    trả về tinh(20000 + x)
hết))
đặt o = P(5)
o.z = 7
đặt l = luồng_riêng(hàm(v)
    v.x = v.x + 1
    trả về v
hết, o)
đặt r = chờ(l)
in(r.x, r.z, o.x)`,
		`[100050002, 100070006, 100070009, 100090014, 100090016, 100110025, 100110026, 100130036]
6 7 5
`},
}

func TestGiaiDoan8GiongBanCu(t *testing.T) {
	for _, c := range giaiDoan8Ca {
		out, e := chayRa(t, c.src)
		if e != nil {
			t.Fatalf("%s: lỗi không mong đợi dòng %d: %s", c.ten, e.Line, e.Msg)
		}
		if out != c.mong {
			t.Errorf("%s:\n nhận:\n%s\n mong:\n%s", c.ten, out, c.mong)
		}
	}
}

// Nhiều đối tượng gán thuộc tính theo thứ tự ngẫu nhiên, đọc lại ở cùng một chỗ trong mã
// (nhiều hình dạng đi qua một nút, vượt ngưỡng thôi ghi nhớ). So với mô hình bằng Go.
func TestGiaiDoan8HinhDangNgauNhien(t *testing.T) {
	r := rand.New(rand.NewSource(8))
	ten := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	var src, mong strings.Builder
	src.WriteString("lớp O\nhết\nđặt ds = []\n")
	// gán qua cùng một hàm: mỗi nút o.x = ... được dùng lại rất nhiều lần
	src.WriteString("hàm gan(o, ten, v)\n")
	for _, x := range ten {
		fmt.Fprintf(&src, "    nếu ten == \"%s\" thì\n        o.%s = v\n    hết\n", x, x)
	}
	src.WriteString("hết\n")
	type mo map[string]int
	var mau []mo
	for k := 0; k < 300; k++ {
		m := mo{}
		src.WriteString("đặt o = O()\n")
		n := 1 + r.Intn(len(ten))
		for j := 0; j < n; j++ {
			x := ten[r.Intn(len(ten))]
			v := r.Intn(1000)
			m[x] = v
			fmt.Fprintf(&src, "gan(o, \"%s\", %d)\n", x, v)
		}
		src.WriteString("thêm(ds, o)\n")
		mau = append(mau, m)
	}
	// đọc mọi thuộc tính qua cùng một hàm (một nút o.x cho mỗi tên)
	src.WriteString("hàm doc(o, ten)\n")
	for _, x := range ten {
		fmt.Fprintf(&src, "    nếu ten == \"%s\" thì\n        trả về o.%s\n    hết\n", x, x)
	}
	src.WriteString("hết\n")
	for k, m := range mau {
		for _, x := range ten {
			if v, ok := m[x]; ok {
				fmt.Fprintf(&src, "in(doc(ds[%d], \"%s\"))\n", k, x)
				fmt.Fprintf(&mong, "%d\n", v)
			}
		}
	}
	out, e := chayRa(t, src.String())
	if e != nil {
		t.Fatalf("lỗi dòng %d: %s", e.Line, e.Msg)
	}
	if out != mong.String() {
		t.Fatalf("đọc thuộc tính sai")
	}
}

// Từ điển: thêm / sửa / xóa ngẫu nhiên với khóa chuỗi, số nguyên, số thực, logic.
// So thứ tự khóa và giá trị với mô hình bằng Go.
func TestGiaiDoan8TuDienNgauNhien(t *testing.T) {
	for _, loai := range []string{"chuỗi", "số", "trộn"} {
		r := rand.New(rand.NewSource(int64(len(loai))))
		khoa := func() (string, string) { // (mã VietLang, khóa chuẩn của mô hình)
			n := r.Intn(12)
			switch {
			case loai == "chuỗi" || (loai == "trộn" && r.Intn(3) == 0):
				return fmt.Sprintf("\"k%d\"", n), fmt.Sprintf("s%d", n)
			case loai == "trộn" && r.Intn(4) == 0:
				return fmt.Sprintf("%d.0", n), fmt.Sprintf("n%d", n)
			case loai == "trộn" && r.Intn(8) == 0:
				return "đúng", "đúng"
			}
			return fmt.Sprintf("%d", n), fmt.Sprintf("n%d", n)
		}
		var src, mong strings.Builder
		src.WriteString("đặt d = {}\n")
		var thuTu []string
		gt := map[string]int{}
		for k := 0; k < 400; k++ {
			ma, chuan := khoa()
			if r.Intn(4) == 0 {
				fmt.Fprintf(&src, "xóa_khóa(d, %s)\n", ma)
				if _, ok := gt[chuan]; ok {
					delete(gt, chuan)
					for i, x := range thuTu {
						if x == chuan {
							thuTu = append(thuTu[:i], thuTu[i+1:]...)
							break
						}
					}
				}
				continue
			}
			v := r.Intn(100)
			fmt.Fprintf(&src, "d[%s] = %d\n", ma, v)
			if _, ok := gt[chuan]; !ok {
				thuTu = append(thuTu, chuan)
			}
			gt[chuan] = v
			if k%37 == 0 {
				fmt.Fprintf(&src, "in(chứa(d, %s), độ_dài(d))\n", ma)
				fmt.Fprintf(&mong, "đúng %d\n", len(gt))
			}
		}
		src.WriteString("lặp mỗi k trong d làm\n    in(d[k])\nhết\n")
		for _, x := range thuTu {
			fmt.Fprintf(&mong, "%d\n", gt[x])
		}
		out, e := chayRa(t, src.String())
		if e != nil {
			t.Fatalf("%s: lỗi dòng %d: %s", loai, e.Line, e.Msg)
		}
		if out != mong.String() {
			t.Fatalf("%s: từ điển sai\n nhận:\n%s\n mong:\n%s", loai, out, mong.String())
		}
	}
}
