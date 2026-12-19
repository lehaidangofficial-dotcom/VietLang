package main

import "testing"

// Giai đoạn 10: thêm vào danh sách lớn cấp thêm 1,5 lần; hàm không dịch được ra mã máy được
// đánh dấu ngay từ lần gọi đầu.

func TestGiaiDoan10ThemDanhSachLon(t *testing.T) {
	got := evalStr(t, `
đặt ds = []
lặp i từ 0 đến 99999 làm
    thêm(ds, i * 3)
hết
đặt con = ds[10:20]
thêm(con, -1)
đặt ok = đúng
lặp i từ 0 đến 99999 làm
    nếu ds[i] != i * 3 thì
        ok = sai
    hết
hết`, `[độ_dài(ds), ok, ds[10], ds[20], con[10], độ_dài(con)]`)
	if got != "[100000, đúng, 30, 60, -1, 11]" {
		t.Fatalf("nhận %s", got)
	}
}

func TestGiaiDoan10DanhDauKhongDich(t *testing.T) {
	if !jitBat {
		t.Skip("máy này không dịch ra mã máy")
	}
	prog, perr := parseSource(`
lớp A
    hàm khởi_tạo(x)
        này.x = x
    hết
    hàm tang(d)
        lặp i từ 1 đến d làm
            này.x = này.x + 1
        hết
        trả về này.x
    hết
hết
hàm tao(n)
    đặt t = 0
    lặp i từ 1 đến n làm
        t = t + i
    hết
    trả về [t, t]
hết
hàm cong(n)
    đặt t = 0
    lặp i từ 1 đến n làm
        t = t + i
    hết
    trả về t
hết
đặt a = A(0)
đặt kq = []
lặp k từ 1 đến 3 làm
    thêm(kq, a.tang(2))
    thêm(kq, tao(k)[0])
    thêm(kq, cong(k))
hết`)
	if perr != nil {
		t.Fatal(perr)
	}
	it := newInterp()
	if verr, _ := it.runProgram(prog, false); verr != nil {
		t.Fatal(verr)
	}
	kq, _ := it.globals.getLocalName("kq")
	if s := it.toStr(kq); s != "[2, 1, 1, 4, 3, 3, 6, 6, 6]" {
		t.Fatalf("nhận %s", s)
	}
	ham := func(ten string) *Func {
		v, _ := it.globals.getLocalName(ten)
		return v.(*Func)
	}
	lop, _ := it.globals.getLocalName("A")
	tang := lop.(*Class).methods["tang"]
	for _, c := range []struct {
		f     *Func
		khong bool
	}{{tang, true}, {ham("tao"), true}, {ham("cong"), false}} {
		tr := c.f.info.jit.Load()
		if tr == nil || tr.khong.Load() != c.khong {
			t.Fatalf("hàm %s: khong = %v, cần %v", c.f.name, tr != nil && tr.khong.Load(), c.khong)
		}
	}
}
