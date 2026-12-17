package main

import (
	"strings"
	"testing"
)

// Giai đoạn 6: luồng riêng chạy song song thật (mỗi luồng một bản sao dữ liệu).

func TestGiaiDoan6KetQua(t *testing.T) {
	cases := []struct{ ten, src, want string }{
		{"song_song giữ thứ tự", `hàm bình(x)
    trả về x * x
hết
in(song_song([1, 2, 3, 4, 5, 6, 7], bình))
in(song_song(bình, [3, 2, 1], 2))
in(song_song([], bình))`, "[1, 4, 9, 16, 25, 36, 49]\n[9, 4, 1]\n[]\n"},
		{"bản sao không đổi dữ liệu ngoài", `đặt ds = [1, 2]
đặt tđ = {"a": 1}
lớp Hộp
    hàm khởi_tạo()
        này.n = 1
    hết
hết
đặt h = Hộp()
đặt t = luồng_riêng(hàm(l, d, o)
    l.thêm(3)
    d["b"] = 2
    o.n = 5
    trả về [l, d, o.n]
hết, ds, tđ, h)
in(chờ(t))
in(ds, tđ, h.n)`, "[[1, 2, 3], {\"a\": 1, \"b\": 2}, 5]\n[1, 2] {\"a\": 1} 1\n"},
		{"số_chung đếm đúng", `đặt đếm = số_chung()
song_song(dải(0, 200), hàm(x)
    lặp i từ 1 đến 50 làm
        đếm.cộng(1)
    hết
hết, 4)
in(đếm.giá_trị())`, "10000\n"},
		{"dữ_liệu_chung sửa đúng", `đặt dl = dữ_liệu_chung({"tổng": 0})
song_song(dải(1, 101), hàm(x)
    dl.sửa(hàm(d)
        d["tổng"] = d["tổng"] + x
        trả về d
    hết)
hết, 4)
in(dl.đọc()["tổng"])`, "5050\n"},
		{"kênh giữa các luồng", `đặt k = kênh(10)
đặt ts = []
lặp i từ 1 đến 4 làm
    ts.thêm(luồng_riêng(hàm(n)
        gửi(k, n * 10)
    hết, i))
hết
đặt tổng = 0
lặp i từ 1 đến 4 làm
    tổng = tổng + nhận(k)
hết
lặp mỗi t trong ts làm
    chờ(t)
hết
in(tổng)`, "100\n"},
		{"hàm, lớp, kiểu liệt kê ở cấp ngoài dùng được", `kiểu_liệt_kê Hình
    Tròn(r)
    Vuông(a)
hết
hàm diện_tích(h)
    khớp h
        trường_hợp Tròn(r) thì trả về 3 * r * r
        trường_hợp Vuông(a) thì trả về a * a
    hết
hết
đặt k = 100
hàm tạo(n)
    trả về hàm(x) trả về x + n + k hết
hết
in(song_song([Hình.Tròn(1), Hình.Vuông(2)], diện_tích))
in(song_song([1, 2], tạo(10)))
đặt h = chờ(luồng_riêng(hàm() trả về Hình.Vuông(7) hết))
khớp h
    trường_hợp Vuông(a) thì in("vuông", a)
    trường_hợp _ thì in("khác")
hết`, "[3, 4]\n[111, 112]\nvuông 7\n"},
		{"luồng riêng lồng nhau", `in(chờ(luồng_riêng(hàm()
    trả về chờ(luồng_riêng(hàm(x) trả về x + 1 hết, 41))
hết)))`, "42\n"},
		{"luồng cũ vẫn đổi được biến ngoài", `đặt n = 0
đặt t = luồng(hàm()
    n = 5
hết)
chờ(t)
in(n)`, "5\n"},
		{"biến của chính hàm thì gán thoải mái", `hàm f(x)
    đặt y = 0
    lặp i từ 1 đến x làm
        y = y + i
    hết
    thử
        đặt z = 1
        z = z + 1
    bắt e
        e = "lỗi"
    hết
    x = y
    trả về x
hết
in(song_song([1, 2, 3], f))`, "[1, 3, 6]\n"},
	}
	for _, c := range cases {
		got, err := chayRa(t, c.src)
		if err != nil {
			t.Errorf("%s: lỗi %v", c.ten, err.Error())
			continue
		}
		if got != c.want {
			t.Errorf("%s:\nmuốn %q\nđược %q", c.ten, c.want, got)
		}
	}
}

func TestGiaiDoan6BaoLoi(t *testing.T) {
	cases := []struct{ ten, src, chua string }{
		{"lỗi trong phần tử", `song_song([1, 2, 3], hàm(x) trả về 10 / (x - 2) hết)`, "song_song (phần tử thứ 1)"},
		{"hàm tạo trong luồng không gửi ra", `chờ(luồng_riêng(hàm() trả về hàm() trả về 1 hết hết))`, "không gửi ra ngoài được"},
		{"luồng cũ không mang sang được", `đặt lt = luồng(hàm() trả về 1 hết)
chờ(lt)
chờ(luồng_riêng(hàm() trả về chờ(lt) hết))`, "không mang sang luồng riêng được"},
		{"sửa lồng nhau", `đặt d = dữ_liệu_chung(0)
d.sửa(hàm(v) trả về d.sửa(hàm(w) trả về w hết) hết)`, "gọi lồng sẽ chờ mãi"},
		{"số luồng sai", `song_song([1], hàm(x) trả về x hết, 0)`, "số luồng phải từ 1"},
	}
	for _, c := range cases {
		_, err := chayRa(t, c.src)
		if err == nil || !strings.Contains(err.Error(), c.chua) {
			t.Errorf("%s: muốn lỗi có %q, được %v", c.ten, c.chua, err)
		}
	}
}

// Gán biến ngoài trong luồng riêng bị báo trước khi chạy.
func TestGiaiDoan6KiemTraTinh(t *testing.T) {
	bao := []struct{ ten, src string }{
		{"hàm có tên", `đặt tổng = 0
hàm cộng(x)
    tổng = tổng + x
hết
chờ(luồng_riêng(cộng, 1))`},
		{"hàm viết tại chỗ", `đặt đếm = 0
song_song([1, 2], hàm(x)
    đếm += 1
hết)`},
		{"không dấu", `đặt dem = 0
song_song(hàm(x)
    nếu x > 1 thì
        dem = x
    hết
hết, [1, 2])`},
	}
	for _, c := range bao {
		_, err := parseSource(c.src)
		if err == nil || !strings.Contains(err.Msg, "luồng riêng chạy trên bản sao") {
			t.Errorf("%s: muốn báo lỗi gán biến ngoài, được %v", c.ten, err)
		}
	}
	khong := []struct{ ten, src string }{
		{"luồng cũ", `đặt n = 0
luồng(hàm()
    n = 1
hết)`},
		{"hàm thường", `đặt n = 0
hàm f(x)
    n = x
hết
f(1)`},
		{"tên trùng do người dùng đặt", `đặt n = 0
hàm song_song(a, f)
    n = 1
hết
song_song([1], hàm(x)
    n = x
hết)`},
		{"hàm khai báo hai lần", `đặt n = 0
hàm g(x)
    trả về x
hết
hàm g(x)
    n = x
hết
song_song([1], g)`},
		{"biến chưa khai báo ở đâu", `song_song([1], hàm(x)
    lạ = x
hết)`},
	}
	for _, c := range khong {
		if _, err := parseSource(c.src); err != nil && strings.Contains(err.Msg, "bản sao") {
			t.Errorf("%s: không được báo, nhưng báo %v", c.ten, err.Msg)
		}
	}
}
