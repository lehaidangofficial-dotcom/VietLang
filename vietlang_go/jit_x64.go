//go:build amd64 && (linux || windows)

package main

// Giai đoạn 7: sinh mã máy x86-64 cho các hàm đã phân tích ở jit_phan_tich.go.
//
// Cách làm đơn giản, dễ kiểm chứng: mỗi hàm VietLang thành một hàm mã máy có khung
// ngăn xếp riêng (rbp), biến cục bộ nằm trong khung, biểu thức tính trong rax/rcx
// (số thực nằm trong rax dưới dạng bit, tính bằng xmm0/xmm1). Đối số đẩy lên ngăn xếp,
// hàm được gọi tự dọn đối số (ret n).
//
// Thanh ghi cố định trong suốt lần chạy:
//   r15 = vùng ctx (xem jit_chay.go)   r14 = số tầng gọi hàm còn được phép
//   r13 = địa chỉ cờ dừng (Ctrl+C)     r12 = đáy an toàn của ngăn xếp riêng
// Gặp trường hợp hiếm (tràn số, chia cho 0, chia không hết, đệ quy quá sâu, bị dừng...)
// mã nhảy tới nhãn 'bỏ': trả ngăn xếp về như lúc vào, báo trạng thái 1 để bộ thông
// dịch chạy lại cả lần gọi.
//
// Giai đoạn 9: biến mảng_số / danh sách giữ con trỏ tới đối tượng Go (NumArray, List).
// Đọc a[i] kiểm tra chỉ số (âm thì đếm từ cuối, ngoài phạm vi thì chạy lại); đọc phần tử
// danh sách kiểm tra từ kiểu của Value. Ghi a[i] (chỉ mảng_số) lưu địa chỉ và giá trị cũ
// vào nhật ký trước (bản mã 'nhatKy'), nhật ký đầy thì báo trạng thái 2.
//
// Giai đoạn 12: biến số thực được giữ trong xmm6..xmm15 (mỗi hàm tự lưu, trả lại các xmm
// mình dùng; cửa vào lưu cả mười thanh ghi vì Windows bắt phải giữ nguyên cho nơi gọi),
// kết quả tạm của biểu thức số thực giữ trong xmm3..xmm5 khi phần còn lại không gọi hàm.

import (
	"math"
	"math/big"
	"math/bits"
	"unsafe"
)

const jitCoMay = true

// ---------------------------------------------------------------- bộ hợp dịch nhỏ

const (
	rAX = 0
	rCX = 1
	rDX = 2
	rBX = 3
	rSP = 4
	rBP = 5
	rSI = 6
	rDI = 7
	r12 = 12
	r13 = 13
	r14 = 14
	r15 = 15
)

// mã điều kiện
const (
	ccO  = 0x0
	ccB  = 0x2
	ccAE = 0x3
	ccE  = 0x4
	ccNE = 0x5
	ccBE = 0x6
	ccA  = 0x7
	ccS  = 0x8
	ccNS = 0x9
	ccP  = 0xA
	ccNP = 0xB
	ccL  = 0xC
	ccGE = 0xD
	ccLE = 0xE
	ccG  = 0xF
)

type jitAsm struct {
	b    []byte
	nhan []int // vị trí của nhãn (-1: chưa đặt)
	sua  []jitSua
}

type jitSua struct {
	vt, nhan int // chỗ 4 byte cần điền khoảng nhảy tới nhãn
}

func (a *jitAsm) by(x ...byte) { a.b = append(a.b, x...) }

func (a *jitAsm) u32(x uint32) {
	a.b = append(a.b, byte(x), byte(x>>8), byte(x>>16), byte(x>>24))
}

func (a *jitAsm) u64(x uint64) {
	a.u32(uint32(x))
	a.u32(uint32(x >> 32))
}

func (a *jitAsm) nhanMoi() int {
	a.nhan = append(a.nhan, -1)
	return len(a.nhan) - 1
}

func (a *jitAsm) dat(l int) { a.nhan[l] = len(a.b) }

func (a *jitAsm) rel(l int) {
	a.sua = append(a.sua, jitSua{len(a.b), l})
	a.u32(0)
}

func (a *jitAsm) xong() bool {
	for _, s := range a.sua {
		d := a.nhan[s.nhan]
		if d < 0 {
			return false
		}
		k := int32(d - (s.vt + 4))
		a.b[s.vt] = byte(k)
		a.b[s.vt+1] = byte(k >> 8)
		a.b[s.vt+2] = byte(k >> 16)
		a.b[s.vt+3] = byte(k >> 24)
	}
	return true
}

func (a *jitAsm) jmp(l int)       { a.by(0xE9); a.rel(l) }
func (a *jitAsm) jcc(cc, l int)   { a.by(0x0F, byte(0x80+cc)); a.rel(l) }
func (a *jitAsm) call(l int)      { a.by(0xE8); a.rel(l) }
func (a *jitAsm) setcc(cc, r int) { a.by(0x0F, byte(0x90+cc), byte(0xC0|r)) } // r: 0 = al, 1 = cl

func rexW(reg, rm int) byte {
	b := byte(0x48)
	if reg >= 8 {
		b |= 4
	}
	if rm >= 8 {
		b |= 1
	}
	return b
}

// rr: lệnh 64 bit dạng "op r/m, reg" giữa hai thanh ghi (add 01, sub 29, cmp 39, and 21,
// or 09, xor 31, test 85, mov 89).
func (a *jitAsm) rr(op byte, dst, src int) {
	a.by(rexW(src, dst), op, byte(0xC0|(src&7)<<3|dst&7))
}

// mem: phần modrm (+sib) + disp32 cho [base + disp].
func (a *jitAsm) mem(reg, base int, disp int32) {
	a.by(byte(0x80 | (reg&7)<<3 | base&7))
	if base&7 == rSP {
		a.by(0x24)
	}
	a.u32(uint32(disp))
}

func (a *jitAsm) nap(dst, base int, disp int32) { // mov dst, [base+disp]
	a.by(rexW(dst, base), 0x8B)
	a.mem(dst, base, disp)
}

func (a *jitAsm) luu(base int, disp int32, src int) { // mov [base+disp], src
	a.by(rexW(src, base), 0x89)
	a.mem(src, base, disp)
}

func (a *jitAsm) lea(dst, base int, disp int32) {
	a.by(rexW(dst, base), 0x8D)
	a.mem(dst, base, disp)
}

func (a *jitAsm) pushMem(base int, disp int32) { // push qword [base+disp]
	if base >= 8 {
		a.by(0x41)
	}
	a.by(0xFF)
	a.mem(6, base, disp)
}

func (a *jitAsm) push(r int) {
	if r >= 8 {
		a.by(0x41)
	}
	a.by(byte(0x50 + r&7))
}

func (a *jitAsm) pop(r int) {
	if r >= 8 {
		a.by(0x41)
	}
	a.by(byte(0x58 + r&7))
}

func (a *jitAsm) movImm(r int, v int64) {
	switch {
	case v == 0:
		a.rr(0x31, r, r) // xor r, r
	case v >= math.MinInt32 && v <= math.MaxInt32:
		a.by(rexW(0, r), 0xC7, byte(0xC0|r&7)) // mov r/m64, imm32 (mở rộng dấu)
		a.u32(uint32(int32(v)))
	default:
		a.by(rexW(0, r), byte(0xB8+r&7)) // movabs
		a.u64(uint64(v))
	}
}

// grp1Imm: add/sub/cmp r, imm32 (ext: 0 add, 5 sub, 7 cmp)
func (a *jitAsm) grp1Imm(ext, r int, v int32) {
	a.by(rexW(0, r), 0x81, byte(0xC0|ext<<3|r&7))
	a.u32(uint32(v))
}

func (a *jitAsm) unary(ext, r int)  { a.by(rexW(0, r), 0xF7, byte(0xC0|ext<<3|r&7)) } // 3 neg, 7 idiv
func (a *jitAsm) incdec(ext, r int) { a.by(rexW(0, r), 0xFF, byte(0xC0|ext<<3|r&7)) } // 0 inc, 1 dec
func (a *jitAsm) imul(dst, src int) { a.by(rexW(dst, src), 0x0F, 0xAF, byte(0xC0|(dst&7)<<3|src&7)) }
func (a *jitAsm) cqo()              { a.by(0x48, 0x99) }

// cờ dừng: cmp dword [r13+0], 0
func (a *jitAsm) xemDung() { a.by(0x41, 0x83, 0xBD, 0, 0, 0, 0, 0) }

// SSE. xmm0, xmm1: tính toán; xmm2: nháp (so với 0); xmm3..xmm5: giữ kết quả tạm của
// biểu thức số thực; xmm6..xmm15: biến số thực (giai đoạn 12).

// xx: lệnh SSE thanh ghi - thanh ghi: [tiền tố] [REX] 0F op modrm (d: đích, s: nguồn).
func (a *jitAsm) xx(pfx, op byte, d, s int) {
	if pfx != 0 {
		a.by(pfx)
	}
	if rx := rexXX(false, d, s); rx != 0 {
		a.by(rx)
	}
	a.by(0x0F, op, byte(0xC0|(d&7)<<3|s&7))
}

// rexXX: byte REX cho lệnh có thanh ghi reg (trường reg) và rm; 0 nếu không cần.
func rexXX(w bool, reg, rm int) byte {
	b := byte(0)
	if w {
		b |= 8
	}
	if reg >= 8 {
		b |= 4
	}
	if rm >= 8 {
		b |= 1
	}
	if b != 0 {
		b |= 0x40
	}
	return b
}

func (a *jitAsm) movqXR(x, r int) { a.by(0x66, rexXX(true, x, r), 0x0F, 0x6E, byte(0xC0|(x&7)<<3|r&7)) } // xmm <- r64
func (a *jitAsm) movqRX(r, x int) { a.by(0x66, rexXX(true, x, r), 0x0F, 0x7E, byte(0xC0|(x&7)<<3|r&7)) } // r64 <- xmm
func (a *jitAsm) cvtsi2sd(x, r int) {
	a.xorpd(x, x) // cắt phụ thuộc giả vào giá trị cũ của xmm (cvtsi2sd chỉ ghi nửa dưới)
	a.by(0xF2, rexXX(true, x, r), 0x0F, 0x2A, byte(0xC0|(x&7)<<3|r&7))
}
func (a *jitAsm) sd(op byte, dst, src int) { a.xx(0xF2, op, dst, src) } // 58 add 59 mul 5C sub 5E div
func (a *jitAsm) ucomisd(x, y int)         { a.xx(0x66, 0x2E, x, y) }
func (a *jitAsm) xorpd(x, y int)           { a.xx(0x66, 0x57, x, y) }
func (a *jitAsm) movapd(x, y int)          { a.xx(0x66, 0x28, x, y) }

// xmem: lệnh SSE thanh ghi - ô nhớ [base+disp]: [tiền tố] [REX] 0F op modrm disp32.
func (a *jitAsm) xmem(pfx, op byte, x, base int, disp int32) {
	a.by(pfx)
	if rx := rexXX(false, x, base); rx != 0 {
		a.by(rx)
	}
	a.by(0x0F, op)
	a.mem(x, base, disp)
}
func (a *jitAsm) napSD(x, base int, disp int32)     { a.xmem(0xF2, 0x10, x, base, disp) }                        // movsd x, [m]
func (a *jitAsm) luuSD(base int, disp int32, x int) { a.xmem(0xF2, 0x11, x, base, disp) }                        // movsd [m], x
func (a *jitAsm) napDQ(x, base int, disp int32)     { a.xmem(0xF3, 0x6F, x, base, disp) }                        // movdqu x, [m]
func (a *jitAsm) luuDQ(base int, disp int32, x int) { a.xmem(0xF3, 0x7F, x, base, disp) }                        // movdqu [m], x
func (a *jitAsm) pushX0()                           { a.grp1Imm(5, rSP, 8); a.by(0xF2, 0x0F, 0x11, 0x04, 0x24) } // sub rsp,8; movsd [rsp],xmm0
func (a *jitAsm) popX0()                            { a.by(0xF2, 0x0F, 0x10, 0x04, 0x24); a.grp1Imm(0, rSP, 8) } // movsd xmm0,[rsp]; add rsp,8
func (a *jitAsm) movzxAL()                          { a.by(0x0F, 0xB6, 0xC0) }

// ---------------------------------------------------------------- sinh mã

type jitSinh struct {
	a        *jitAsm
	u        *jitDonVi
	h        *jitHam
	hamNhan  []int
	bo       int // nhãn 'bỏ' (chạy lại bằng bộ thông dịch)
	cuoi     int // nhãn kết thúc của hàm đang sinh
	lap      [][2]int
	sau, max int   // số lần push đang treo / lớn nhất
	reg      []int // ô nhớ i nằm trong thanh ghi reg[i] (-1: nằm trong khung)
	regX     []int // ô nhớ i (số thực) nằm trong xmm regX[i] (-1: không)
	tamX     int   // số kết quả tạm số thực đang giữ trong xmm3..xmm5
	hamSo    int
	dungCho  [][2]int // chỗ kiểm tra cờ dừng trong vòng lặp: nhãn, số dòng
	hong     bool
	nhatKy   bool // ghi nhật ký trước khi ghi phần tử mảng
	boDay    int  // nhãn: nhật ký đầy
	boTang   int  // nhãn: danh sách hết chỗ để thêm phần tử (giai đoạn 13)
}

// xemDungO: kiểm tra cờ dừng ở vòng lặp dòng 'dong'; bị dừng thì ghi lại hàm và dòng
// để báo lỗi đúng chỗ như bộ thông dịch.
func (g *jitSinh) xemDungO(dong int) {
	l := g.a.nhanMoi()
	g.a.xemDung()
	g.a.jcc(ccNE, l)
	g.dungCho = append(g.dungCho, [2]int{l, dong})
}

// Thanh ghi dành cho biến cục bộ (hàm dùng thanh ghi nào thì tự lưu và trả lại).
var jitRegBien = []int{rBX, rSI, rDI, 8, 9, 10, 11}

// chonThanhGhi: biến dùng nhiều nhất (tính theo độ sâu vòng lặp) được giữ trong thanh ghi.
func (g *jitSinh) chonThanhGhi(h *jitHam) []int {
	if h.soO > jitOToiDa {
		g.hong = true // hàm có quá nhiều biến: để bộ thông dịch lo
		return nil
	}
	nang := make([]float64, h.soO)
	var bt func(e Expr, w float64)
	bt = func(e Expr, w float64) {
		duyetCay([]Stmt{&ExprStmt{e: e}}, func(n interface{}) {
			if v, ok := n.(*Var); ok && h.cucBo[v.name] {
				nang[h.o[v.name]] += w
			}
		})
	}
	var khoi func(ss []Stmt, w float64)
	khoi = func(ss []Stmt, w float64) {
		for _, st := range ss {
			switch x := st.(type) {
			case *Let:
				bt(x.val, w)
				nang[h.o[x.name]] += w
			case *Assign:
				bt(x.val, w)
				if v, ok := x.target.(*Var); ok {
					nang[h.o[v.name]] += w
				} else {
					bt(x.target, w)
				}
			case *ExprStmt:
				bt(x.e, w)
			case *Return:
				if x.e != nil {
					bt(x.e, w)
				}
			case *If:
				bt(x.cond, w)
				khoi(x.body, w)
				khoi(x.els, w)
			case *While:
				bt(x.cond, w*10)
				khoi(x.body, w*10)
			case *For:
				for _, e := range []Expr{x.a, x.b, x.step} {
					if e != nil {
						bt(e, w)
					}
				}
				o3 := h.lapO[x]
				nang[o3[0]] += w * 30
				nang[o3[1]] += w * 10
				nang[o3[2]] += w * 20
				nang[h.o[x.v]] += w * 10
				khoi(x.body, w*10)
			}
		}
	}
	khoi(h.body, 1)
	// ô nhớ của biến số thực đặt vào xmm, các ô khác vào thanh ghi thường
	laThuc := make([]bool, h.soO)
	for ten, i := range h.o {
		laThuc[i] = h.bienK[ten] == jkThuc
	}
	chia := func(muonThuc bool, regs []int) []int {
		reg := make([]int, h.soO)
		for i := range reg {
			reg[i] = -1
		}
		dung := 0
		for dung < len(regs) {
			tot := -1
			for i, w := range nang {
				if laThuc[i] == muonThuc && reg[i] < 0 && w > 0 && (tot < 0 || w > nang[tot]) {
					tot = i
				}
			}
			if tot < 0 {
				break
			}
			reg[tot] = regs[dung]
			dung++
		}
		return reg
	}
	g.regX = chia(true, jitRegX)
	return chia(false, jitRegBien)
}

// jitRegX: xmm giữ biến số thực (Windows: phải giữ nguyên cho nơi gọi, đã lưu ở cửa vào).
var jitRegX = []int{6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

// napO / luuO: đọc / ghi ô nhớ i (trong thanh ghi hoặc trong khung).
func (g *jitSinh) napO(r, i int) {
	if q := g.regX[i]; q >= 0 {
		g.a.movqRX(r, q)
		return
	}
	if q := g.reg[i]; q >= 0 {
		g.a.rr(0x89, r, q)
		return
	}
	g.a.nap(r, rBP, g.o(i))
}

func (g *jitSinh) luuO(i, r int) {
	if q := g.regX[i]; q >= 0 {
		g.a.movqXR(q, r)
		return
	}
	if q := g.reg[i]; q >= 0 {
		g.a.rr(0x89, q, r)
		return
	}
	g.a.luu(rBP, g.o(i), r)
}

func (g *jitSinh) oSo(ten string) int {
	i, ok := g.h.o[ten]
	if !ok {
		g.hong = true
	}
	return i
}

// jitDich: sinh mã máy cho cả đơn vị. Trả nil nếu không làm được. nhatKy: ghi nhật ký
// trước mỗi lần ghi phần tử mảng (false: bản dùng khi đã chụp cả mảng trước khi chạy).
func jitDich(u *jitDonVi, nhatKy bool) *jitMa {
	g := &jitSinh{a: &jitAsm{}, u: u, nhatKy: nhatKy}
	a := g.a
	g.bo = a.nhanMoi()
	g.boDay = a.nhanMoi()
	g.boTang = a.nhanMoi()
	for range u.hams {
		g.hamNhan = append(g.hamNhan, a.nhanMoi())
	}
	xongNhan := a.nhanMoi()

	// cửa vào: lưu thanh ghi phải giữ, chuyển sang ngăn xếp riêng, gọi hàm gốc
	for _, r := range []int{rBX, rBP, rSI, rDI, r12, r13, r14, r15} {
		a.push(r)
	}
	a.rr(0x89, r15, jitThanhCtx) // mov r15, ctx
	for k, x := range jitRegX {
		a.luuDQ(r15, int32(ctxXmm+16*k), x)
	}
	a.luu(r15, ctxRsp, rSP)
	a.nap(r13, r15, ctxDung)
	a.nap(r14, r15, ctxTang)
	a.nap(r12, r15, ctxDay)
	a.nap(rSP, r15, ctxDinh)
	for i := range u.hams[0].params {
		a.pushMem(r15, int32(ctxThamSo+8*i))
	}
	a.call(g.hamNhan[0])
	a.luu(r15, ctxKQ, rAX)
	a.movImm(rAX, 0)
	a.luu(r15, ctxTT, rAX)
	a.dat(xongNhan)
	for k, x := range jitRegX {
		a.napDQ(x, r15, int32(ctxXmm+16*k))
	}
	a.nap(rSP, r15, ctxRsp)
	for _, r := range []int{r15, r14, r13, r12, rDI, rSI, rBP, rBX} {
		a.pop(r)
	}
	a.by(0xC3)
	a.dat(g.bo)
	a.movImm(rAX, 1)
	a.luu(r15, ctxTT, rAX)
	a.jmp(xongNhan)
	a.dat(g.boDay)
	a.movImm(rAX, jitTTNhatKyDay)
	a.luu(r15, ctxTT, rAX)
	a.jmp(xongNhan)
	a.dat(g.boTang)
	a.movImm(rAX, jitTTHetCho)
	a.luu(r15, ctxTT, rAX)
	a.jmp(xongNhan)

	for i, h := range u.hams {
		g.ham(i, h)
		if g.hong {
			return nil
		}
	}
	if !a.xong() {
		return nil
	}
	return jitTaoMa(a.b)
}

func (g *jitSinh) ham(i int, h *jitHam) {
	a := g.a
	g.h, g.sau, g.max, g.lap, g.hamSo, g.dungCho, g.tamX = h, 0, 0, nil, i, nil, 0
	g.cuoi = a.nhanMoi()
	n := len(h.params)
	g.reg = g.chonThanhGhi(h)
	if g.hong {
		return
	}
	var dungReg, dungX []int // thanh ghi, xmm hàm này dùng (phải lưu lại)
	for i, q := range g.reg {
		if q >= 0 {
			dungReg = append(dungReg, q)
		}
		if x := g.regX[i]; x >= 0 {
			dungX = append(dungX, x)
		}
	}
	luuReg := func(j int) int32 { return int32(-8 * (h.soO - n + j + 1)) }
	a.dat(g.hamNhan[i])
	a.push(rBP)
	a.rr(0x89, rBP, rSP)
	if k := h.soO - n + len(dungReg) + len(dungX); k > 0 {
		a.grp1Imm(5, rSP, int32(8*k))
	}
	for j, q := range dungReg {
		a.luu(rBP, luuReg(j), q)
	}
	for j, x := range dungX {
		a.luuSD(rBP, luuReg(len(dungReg)+j), x)
	}
	for j := 0; j < n; j++ {
		if q := g.reg[j]; q >= 0 {
			a.nap(q, rBP, g.o(j))
		}
		if x := g.regX[j]; x >= 0 {
			a.napSD(x, rBP, g.o(j))
		}
	}
	a.incdec(1, r14) // dec r14
	a.jcc(ccS, g.bo)
	// kiểm tra còn đủ chỗ trên ngăn xếp riêng: lea rax, [rsp - (8*max + 256)]
	a.by(rexW(rAX, rSP), 0x8D)
	a.mem(rAX, rSP, 0)
	choSua := len(a.b) - 4
	a.rr(0x39, rAX, r12) // cmp rax, r12
	a.jcc(ccB, g.bo)
	a.xemDung()
	a.jcc(ccNE, g.bo)
	if h.vong {
		// cờ "đã gán" bắt đầu bằng 0
		for _, t := range h.coTen {
			a.movImm(rAX, 0)
			g.luuO(g.oSo(t), rAX)
		}
	}
	g.khoi(h.body)
	if h.vong {
		// vòng lặp dịch riêng chạy xong: để giá trị các biến vào ctx cho bộ thông dịch
		for j, o := range h.ra {
			g.napO(rAX, o)
			a.luu(r15, int32(ctxRa+8*j), rAX)
		}
	}
	if h.ret == jkRong {
		a.movImm(rAX, 0)
	} else {
		a.jmp(g.bo) // chạy hết thân hàm mà không trả về giá trị: để bộ thông dịch lo
	}
	a.dat(g.cuoi)
	for j, q := range dungReg {
		a.nap(q, rBP, luuReg(j))
	}
	for j, x := range dungX {
		a.napSD(x, rBP, luuReg(len(dungReg)+j))
	}
	a.incdec(0, r14)
	a.rr(0x89, rSP, rBP)
	a.pop(rBP)
	if n > 0 {
		a.by(0xC2, byte(8*n), byte(8*n>>8))
	} else {
		a.by(0xC3)
	}
	for _, d := range g.dungCho {
		a.dat(d[0])
		a.movImm(rAX, int64(g.hamSo)<<32|int64(uint32(d[1])))
		a.luu(r15, ctxDongDung, rAX)
		a.jmp(g.bo)
	}
	d := -int32(8*g.max + 256)
	a.b[choSua] = byte(d)
	a.b[choSua+1] = byte(d >> 8)
	a.b[choSua+2] = byte(d >> 16)
	a.b[choSua+3] = byte(d >> 24)
}

// o: độ lệch (so với rbp) của ô nhớ thứ i.
func (g *jitSinh) o(i int) int32 {
	n := len(g.h.params)
	if i < n {
		return int32(16 + 8*(n-1-i))
	}
	return int32(-8 * (i - n + 1))
}

func (g *jitSinh) oTen(ten string) int32 {
	i, ok := g.h.o[ten]
	if !ok {
		g.hong = true
	}
	return g.o(i)
}

func (g *jitSinh) day() {
	g.a.push(rAX)
	g.sau++
	if g.sau > g.max {
		g.max = g.sau
	}
}

func (g *jitSinh) rut(r int) {
	g.a.pop(r)
	g.sau--
}

func (g *jitSinh) khoi(ss []Stmt) {
	for _, s := range ss {
		if g.hong {
			return
		}
		g.cau(s)
	}
}

func (g *jitSinh) cau(s Stmt) {
	a := g.a
	switch x := s.(type) {
	case *Let:
		g.ganBien(g.oSo(x.name), x.val)
		g.danhDau(x.name)
	case *Assign:
		if ix, ok := x.target.(*Index); ok {
			g.ganPhanTu(x, ix)
			return
		}
		g.ganBien(g.oSo(x.target.(*Var).name), x.val)
	case *ExprStmt:
		if c, ok := x.e.(*Call); ok {
			g.goi(c)
		} else {
			g.bt(x.e)
		}
	case *If:
		khac, het := a.nhanMoi(), a.nhanMoi()
		g.saiThi(x.cond, khac)
		g.khoi(x.body)
		a.jmp(het)
		a.dat(khac)
		g.khoi(x.els)
		a.dat(het)
	case *While:
		dau, het := a.nhanMoi(), a.nhanMoi()
		a.dat(dau)
		g.saiThi(x.cond, het)
		g.xemDungO(x.line)
		g.lap = append(g.lap, [2]int{het, dau})
		g.khoi(x.body)
		g.lap = g.lap[:len(g.lap)-1]
		a.jmp(dau)
		a.dat(het)
	case *For:
		g.lapTuDen(x)
	case *Return:
		if x.e == nil {
			a.movImm(rAX, 0)
		} else {
			g.bt(x.e)
		}
		a.jmp(g.cuoi)
	case *Break:
		a.jmp(g.lap[len(g.lap)-1][0])
	case *Continue:
		a.jmp(g.lap[len(g.lap)-1][1])
	default:
		g.hong = true
	}
}

// danhDau: vòng lặp dịch riêng: biến 'ten' vừa được gán thì đặt cờ "đã gán" của nó.
func (g *jitSinh) danhDau(ten string) {
	if t, ok := g.h.coTen[ten]; ok {
		g.a.movImm(rCX, 1)
		g.luuO(g.oSo(t), rCX)
	}
}

// ganBien: gán biểu thức e cho ô nhớ i. Biến số thực nằm trong xmm thì tính thẳng
// vào xmm, không qua rax.
func (g *jitSinh) ganBien(i int, e Expr) {
	if g.hong {
		return
	}
	if x := g.regX[i]; x >= 0 && g.k(e) == jkThuc {
		g.btX(e)
		g.a.movapd(x, 0)
		return
	}
	g.bt(e)
	g.luuO(i, rAX)
}

// lapTuDen: lặp v từ a đến b (bước s), đúng như execFor (đường nhanh số nguyên 64 bit).
func (g *jitSinh) lapTuDen(x *For) {
	a := g.a
	o3, ok := g.h.lapO[x]
	if !ok {
		g.hong = true
		return
	}
	dem, can, buoc := o3[0], o3[1], o3[2]
	g.bt(x.a)
	g.luuO(dem, rAX)
	g.bt(x.b)
	g.luuO(can, rAX)
	if x.step != nil {
		g.bt(x.step)
	} else {
		a.movImm(rAX, 1)
	}
	g.luuO(buoc, rAX)
	a.rr(0x85, rAX, rAX)
	a.jcc(ccE, g.bo) // bước = 0: báo lỗi như bộ thông dịch
	// |a|, |b|, |bước| < 2^60, nếu không thì để bộ thông dịch lo (đường chậm)
	for _, d := range []int{dem, can, buoc} {
		g.napO(rAX, d)
		a.rr(0x89, rCX, rAX)
		a.by(0x48, 0xC1, 0xF9, 63) // sar rcx, 63
		a.rr(0x31, rAX, rCX)
		a.rr(0x29, rAX, rCX)
		a.movImm(rCX, 1<<60)
		a.rr(0x39, rAX, rCX)
		a.jcc(ccAE, g.bo)
	}
	// chiều lặp: biết trước khi bước là hằng số, nếu không thì xét lúc chạy
	thoat := ccG
	if x.step != nil {
		thoat = -1
		if l, ok := x.step.(*Lit); ok {
			if v, ok := l.val.(int64); ok && v < 0 {
				thoat = ccL
			} else if ok {
				thoat = ccG
			}
		}
	}
	dau, than, tiep, het := a.nhanMoi(), a.nhanMoi(), a.nhanMoi(), a.nhanMoi()
	a.dat(dau)
	g.napO(rAX, dem)
	g.napO(rCX, can)
	if thoat >= 0 {
		a.rr(0x39, rAX, rCX)
		a.jcc(thoat, het)
	} else {
		am := a.nhanMoi()
		g.napO(rDX, buoc)
		a.rr(0x85, rDX, rDX)
		a.jcc(ccS, am)
		a.rr(0x39, rAX, rCX)
		a.jcc(ccG, het)
		a.jmp(than)
		a.dat(am)
		a.rr(0x39, rAX, rCX)
		a.jcc(ccL, het)
	}
	a.dat(than)
	g.xemDungO(x.line)
	g.luuO(g.oSo(x.v), rAX)
	g.danhDau(x.v)
	g.lap = append(g.lap, [2]int{het, tiep})
	g.khoi(x.body)
	g.lap = g.lap[:len(g.lap)-1]
	a.dat(tiep)
	g.napO(rAX, dem)
	g.napO(rCX, buoc)
	a.rr(0x01, rAX, rCX)
	g.luuO(dem, rAX)
	a.jmp(dau)
	a.dat(het)
}

func (g *jitSinh) k(e Expr) jk {
	k, ok := g.h.exK[e]
	if !ok {
		g.hong = true
	}
	return k
}

// donGian: biểu thức nạp thẳng vào một thanh ghi được, không đụng rax.
func (g *jitSinh) donGian(e Expr) bool {
	switch x := e.(type) {
	case *Lit:
		return true
	case *Var:
		return x != nil
	}
	return false
}

// nap: tính biểu thức đơn giản vào thanh ghi r.
func (g *jitSinh) nap(e Expr, r int) {
	a := g.a
	switch x := e.(type) {
	case *Lit:
		switch v := x.val.(type) {
		case int64:
			a.movImm(r, v)
		case float64:
			a.movImm(r, int64(math.Float64bits(v)))
		case bool:
			if v {
				a.movImm(r, 1)
			} else {
				a.movImm(r, 0)
			}
		default:
			g.hong = true
		}
	case *Var:
		if g.h.cucBo[x.name] {
			g.napO(r, g.oSo(x.name))
			return
		}
		i, ok := g.h.vaoI[x.name]
		if !ok {
			g.hong = true
			return
		}
		a.nap(r, r15, int32(ctxVao+8*i))
	default:
		g.hong = true
	}
}

// hai: tính l vào rax, r vào rcx.
func (g *jitSinh) hai(l, r Expr) {
	if g.donGian(r) {
		g.bt(l)
		g.nap(r, rCX)
		return
	}
	if g.donGian(l) {
		// biểu thức không có tác dụng phụ nên tính r trước cũng được (lỗi thì chạy lại)
		g.bt(r)
		g.a.rr(0x89, rCX, rAX)
		g.nap(l, rAX)
		return
	}
	g.bt(l)
	g.day()
	g.bt(r)
	g.a.rr(0x89, rCX, rAX)
	g.rut(rAX)
}

func laSoSanh(op int) bool {
	switch op {
	case opEq, opNe, opLt, opGt, opLe, opGe:
		return true
	}
	return false
}

// saiThi: nhảy tới nhãn l khi biểu thức e không "đúng" (truthy).
func (g *jitSinh) saiThi(e Expr, l int) {
	a := g.a
	switch x := e.(type) {
	case *Bin:
		if laSoSanh(x.op) {
			kl, kr := g.k(x.l), g.k(x.r)
			if kl != jkThuc && kr != jkThuc {
				g.hai(x.l, x.r)
				a.rr(0x39, rAX, rCX)
				cc := map[int]int{opEq: ccNE, opNe: ccE, opLt: ccGE, opGt: ccLE, opLe: ccG, opGe: ccL}[x.op]
				a.jcc(cc, l)
				return
			}
			g.haiX(x.l, x.r)
			switch x.op {
			case opLt:
				a.ucomisd(1, 0)
				a.jcc(ccBE, l)
			case opGt:
				a.ucomisd(0, 1)
				a.jcc(ccBE, l)
			case opLe:
				a.ucomisd(1, 0)
				a.jcc(ccB, l)
			case opGe:
				a.ucomisd(0, 1)
				a.jcc(ccB, l)
			case opEq:
				a.ucomisd(0, 1)
				a.jcc(ccP, l)
				a.jcc(ccNE, l)
			case opNe:
				dung := a.nhanMoi()
				a.ucomisd(0, 1)
				a.jcc(ccP, dung)
				a.jcc(ccE, l)
				a.dat(dung)
			}
			return
		}
	case *And:
		g.saiThi(x.l, l)
		g.saiThi(x.r, l)
		return
	case *Not:
		dung := a.nhanMoi()
		g.saiThi(x.e, dung) // e sai -> Not đúng
		a.jmp(l)
		a.dat(dung)
		return
	}
	g.bt(e)
	g.saiRax(g.k(e), l)
}

// saiRax: rax (kiểu k) không truthy thì nhảy tới l. Không làm đổi rax.
func (g *jitSinh) saiRax(k jk, l int) {
	a := g.a
	if k == jkThuc {
		dung := a.nhanMoi()
		a.movqXR(0, rAX)
		a.xorpd(1, 1)
		a.ucomisd(0, 1)
		a.jcc(ccP, dung) // NaN khác 0 -> đúng
		a.jcc(ccE, l)
		a.dat(dung)
		return
	}
	a.rr(0x85, rAX, rAX)
	a.jcc(ccE, l)
}

func (g *jitSinh) goi(c *Call) {
	if loai, ok := g.h.dungI[c]; ok {
		g.coSan(c, loai)
		return
	}
	gi, ok := g.h.goiI[c]
	if !ok {
		g.hong = true
		return
	}
	for _, x := range c.args {
		g.bt(x)
		g.day()
	}
	g.a.call(g.hamNhan[gi])
	g.sau -= len(c.args)
}

// bt: tính biểu thức, kết quả trong rax.
func (g *jitSinh) bt(e Expr) {
	if g.hong {
		return
	}
	a := g.a
	switch x := e.(type) {
	case *Lit, *Var:
		g.nap(e, rAX)
	case *Neg:
		g.bt(x.e)
		if g.k(x.e) == jkThuc {
			a.movImm(rCX, math.MinInt64)
			a.rr(0x31, rAX, rCX)
		} else {
			a.unary(3, rAX)
			a.jcc(ccO, g.bo)
		}
	case *Not:
		g.bt(x.e)
		if g.k(x.e) == jkThuc {
			a.movqXR(0, rAX)
			a.xorpd(1, 1)
			a.ucomisd(0, 1)
			a.setcc(ccE, 0)
			a.setcc(ccNP, 1)
			a.by(0x20, 0xC8) // and al, cl
		} else {
			a.rr(0x85, rAX, rAX)
			a.setcc(ccE, 0)
		}
		a.movzxAL()
	case *And:
		het := a.nhanMoi()
		g.bt(x.l)
		g.saiRax(g.k(x.l), het)
		g.bt(x.r)
		a.dat(het)
	case *Or:
		het, sai := a.nhanMoi(), a.nhanMoi()
		g.bt(x.l)
		g.saiRax(g.k(x.l), sai)
		a.jmp(het)
		a.dat(sai)
		g.bt(x.r)
		a.dat(het)
	case *Ternary:
		khac, het := a.nhanMoi(), a.nhanMoi()
		g.saiThi(x.cond, khac)
		g.bt(x.yes)
		a.jmp(het)
		a.dat(khac)
		g.bt(x.no)
		a.dat(het)
	case *Call:
		g.goi(x)
	case *Bin:
		g.bin(x)
	case *Index:
		g.docPhanTu(x)
	default:
		g.hong = true
	}
}

func (g *jitSinh) bin(x *Bin) {
	a := g.a
	kl, kr := g.k(x.l), g.k(x.r)
	if kl == jkNguyen && kr == jkNguyen && g.chiaHang(x) {
		return
	}
	if kl == jkThuc || kr == jkThuc {
		if !laSoSanh(x.op) {
			g.btX(x)
			a.movqRX(rAX, 0)
			return
		}
		g.haiX(x.l, x.r)
	} else {
		g.hai(x.l, x.r)
	}
	if laSoSanh(x.op) {
		if kl != jkThuc && kr != jkThuc {
			a.rr(0x39, rAX, rCX)
			cc := map[int]int{opEq: ccE, opNe: ccNE, opLt: ccL, opGt: ccG, opLe: ccLE, opGe: ccGE}[x.op]
			a.setcc(cc, 0)
			a.movzxAL()
			return
		}
		switch x.op {
		case opLt:
			a.ucomisd(1, 0)
			a.setcc(ccA, 0)
		case opGt:
			a.ucomisd(0, 1)
			a.setcc(ccA, 0)
		case opLe:
			a.ucomisd(1, 0)
			a.setcc(ccAE, 0)
		case opGe:
			a.ucomisd(0, 1)
			a.setcc(ccAE, 0)
		case opEq:
			a.ucomisd(0, 1)
			a.setcc(ccE, 0)
			a.setcc(ccNP, 1)
			a.by(0x20, 0xC8)
		case opNe:
			a.ucomisd(0, 1)
			a.setcc(ccNE, 0)
			a.setcc(ccP, 1)
			a.by(0x08, 0xC8) // or al, cl
		}
		a.movzxAL()
		return
	}
	switch x.op {
	case opAdd:
		a.rr(0x01, rAX, rCX)
		a.jcc(ccO, g.bo)
	case opSub:
		a.rr(0x29, rAX, rCX)
		a.jcc(ccO, g.bo)
	case opMul:
		a.imul(rAX, rCX)
		a.jcc(ccO, g.bo)
	case opDiv, opFloorDiv, opMod:
		het, thuong := a.nhanMoi(), a.nhanMoi()
		a.rr(0x85, rCX, rCX)
		a.jcc(ccE, g.bo)
		a.grp1Imm(7, rCX, -1)
		a.jcc(ccNE, thuong)
		if x.op == opMod {
			a.movImm(rAX, 0)
		} else {
			a.unary(3, rAX)
			a.jcc(ccO, g.bo)
		}
		a.jmp(het)
		a.dat(thuong)
		a.cqo()
		a.unary(7, rCX)
		switch x.op {
		case opDiv:
			a.rr(0x85, rDX, rDX)
			a.jcc(ccNE, g.bo) // chia không hết: kết quả là số thực
		case opFloorDiv:
			a.rr(0x85, rDX, rDX)
			a.jcc(ccE, het)
			a.rr(0x31, rDX, rCX)
			a.jcc(ccNS, het)
			a.incdec(1, rAX)
		case opMod:
			a.rr(0x89, rAX, rDX)
			a.rr(0x85, rDX, rDX)
			a.jcc(ccE, het)
			a.rr(0x31, rDX, rCX)
			a.jcc(ccNS, het)
			a.rr(0x01, rAX, rCX)
		}
		a.dat(het)
	case opPow:
		vong, het := a.nhanMoi(), a.nhanMoi()
		a.rr(0x85, rCX, rCX)
		a.jcc(ccS, g.bo)
		a.grp1Imm(7, rCX, 64)
		a.jcc(ccG, g.bo)
		a.rr(0x89, rDX, rAX)
		a.movImm(rAX, 1)
		a.dat(vong)
		a.rr(0x85, rCX, rCX)
		a.jcc(ccE, het)
		a.imul(rAX, rDX)
		a.jcc(ccO, g.bo)
		a.incdec(1, rCX)
		a.jmp(vong)
		a.dat(het)
	default:
		g.hong = true
	}
}

// ---------------------------------------------------------------- biểu thức số thực trong xmm

// napX: biểu thức đơn giản (hằng, biến) vào xmm x, đổi số nguyên sang số thực.
// Chỉ dùng rcx làm nháp (không đụng rax, xmm khác).
func (g *jitSinh) napX(e Expr, x int) {
	a := g.a
	if l, ok := e.(*Lit); ok {
		if v, ok := l.val.(int64); ok {
			a.movImm(rCX, int64(math.Float64bits(float64(v))))
			a.movqXR(x, rCX)
			return
		}
	}
	if v, ok := e.(*Var); ok && g.h.cucBo[v.name] {
		if q := g.regX[g.oSo(v.name)]; q >= 0 {
			if q != x {
				a.movapd(x, q)
			}
			return
		}
	}
	g.nap(e, rCX)
	if g.k(e) == jkNguyen {
		a.cvtsi2sd(x, rCX)
	} else {
		a.movqXR(x, rCX)
	}
}

// btX: tính biểu thức số (nguyên được đổi sang thực) vào xmm0.
func (g *jitSinh) btX(e Expr) {
	if g.hong {
		return
	}
	a := g.a
	if g.donGian(e) {
		g.napX(e, 0)
		return
	}
	k := g.k(e)
	if b, ok := e.(*Bin); ok && k == jkThuc {
		switch b.op {
		case opAdd, opSub, opMul, opDiv:
			g.haiX(b.l, b.r)
			g.phepX(b.op)
			return
		}
	}
	if n, ok := e.(*Neg); ok && k == jkThuc {
		g.btX(n.e)
		a.movImm(rCX, math.MinInt64)
		a.movqXR(1, rCX)
		a.xorpd(0, 1)
		return
	}
	g.bt(e)
	if k == jkNguyen {
		a.cvtsi2sd(0, rAX)
	} else {
		a.movqXR(0, rAX)
	}
}

// haiX: l vào xmm0, r vào xmm1.
func (g *jitSinh) haiX(l, r Expr) {
	a := g.a
	switch {
	case g.donGian(r):
		g.btX(l)
		g.napX(r, 1)
	case g.donGian(l):
		g.btX(r)
		a.movapd(1, 0)
		g.napX(l, 0)
	case g.tamX < 3 && !coGoiHam(r):
		// giữ l trong xmm3..xmm5 trong lúc tính r (r không gọi hàm nên không ai đụng tới)
		g.btX(l)
		t := 3 + g.tamX
		a.movapd(t, 0)
		g.tamX++
		g.btX(r)
		g.tamX--
		a.movapd(1, 0)
		a.movapd(0, t)
	default:
		g.btX(l)
		a.pushX0()
		g.sau++
		if g.sau > g.max {
			g.max = g.sau
		}
		g.btX(r)
		a.movapd(1, 0)
		a.popX0()
		g.sau--
	}
}

// coGoiHam: biểu thức có lời gọi hàm (hàm được gọi có thể dùng xmm3..xmm5).
func coGoiHam(e Expr) bool {
	co := false
	duyetCay([]Stmt{&ExprStmt{e: e}}, func(n interface{}) {
		if _, ok := n.(*Call); ok {
			co = true
		}
	})
	return co
}

func (g *jitSinh) phepX(op int) {
	a := g.a
	switch op {
	case opAdd:
		a.sd(0x58, 0, 1)
	case opSub:
		a.sd(0x5C, 0, 1)
	case opMul:
		a.sd(0x59, 0, 1)
	case opDiv:
		dung := a.nhanMoi()
		a.xorpd(2, 2)
		a.ucomisd(1, 2)
		a.jcc(ccP, dung)
		a.jcc(ccE, g.bo) // chia cho 0
		a.dat(dung)
		a.sd(0x5E, 0, 1)
	default:
		g.hong = true
	}
}

// ---------------------------------------------------------------- mảng_số, danh sách (giai đoạn 9)

// Lệnh dùng ô nhớ [rdx] (mod 00, rm = rdx).
func (a *jitAsm) quaRDX(reg int, op ...byte) {
	a.by(op...)
	a.by(byte((reg&7)<<3 | rDX))
}

// jitMangDL: độ lệch (trong NumArray) của lát cắt chứa dữ liệu, và cỡ một phần tử.
func jitMangDL(k jk) (int32, int) {
	var m NumArray
	switch k {
	case jkMangByte:
		return int32(unsafe.Offsetof(m.b)), 1
	case jkMang16:
		return int32(unsafe.Offsetof(m.i16)), 2
	case jkMang32:
		return int32(unsafe.Offsetof(m.i32)), 4
	case jkMang64:
		return int32(unsafe.Offsetof(m.i64)), 8
	case jkMangT32:
		return int32(unsafe.Offsetof(m.f32)), 4
	}
	return int32(unsafe.Offsetof(m.f64)), 8
}

var jitDSDL = int32(unsafe.Offsetof(List{}.vals))

// Giai đoạn 13: danh sách lưu thẳng số. jitDSPhu: độ lệch của con trỏ phu trong List;
// jitGonDL: độ lệch của dãy số (so / thuc) trong listPhu.
var jitDSPhu = int32(unsafe.Offsetof(List{}.phu))

func jitGonDL(k jk) int32 {
	if k == jkGonThuc {
		return int32(unsafe.Offsetof(listPhu{}.thuc))
	}
	return int32(unsafe.Offsetof(listPhu{}.so))
}

// coPhanTu: cỡ (byte) một phần tử mảng_số / danh sách lưu thẳng số.
func coPhanTu(k jk) int {
	if laGon(k) {
		return 8
	}
	_, co := jitMangDL(k)
	return co
}

// diaChi: rax = chỉ số, rdx = con trỏ tới mảng / danh sách kiểu k. Kiểm tra chỉ số như
// bộ thông dịch (âm thì cộng độ dài, ngoài phạm vi thì chạy lại để báo lỗi), rồi để
// địa chỉ phần tử trong rdx. Dùng rcx.
func (g *jitSinh) diaChi(k jk) {
	a := g.a
	off, co := jitDSDL, 16
	if laMang(k) {
		off, co = jitMangDL(k)
	}
	if laGon(k) {
		a.nap(rDX, rDX, jitDSPhu)
		off, co = jitGonDL(k), 8
	}
	duong := a.nhanMoi()
	a.nap(rCX, rDX, off+8) // độ dài
	a.rr(0x85, rAX, rAX)
	a.jcc(ccNS, duong)
	a.rr(0x01, rAX, rCX)
	a.dat(duong)
	a.rr(0x39, rAX, rCX)
	a.jcc(ccAE, g.bo) // so sánh không dấu: âm hoặc >= độ dài
	a.nap(rDX, rDX, off)
	if co == 16 {
		a.by(0x48, 0xC1, 0xE0, 4) // shl rax, 4
		a.rr(0x01, rDX, rAX)
		return
	}
	sc := map[int]byte{1: 0, 2: 1, 4: 2, 8: 3}[co]
	a.by(0x48, 0x8D, 0x14, sc<<6|rAX<<3|rDX) // lea rdx, [rdx + rax*co]
}

// docPhanTu: a[i] vào rax (số thực dưới dạng bit).
func (g *jitSinh) docPhanTu(x *Index) {
	a := g.a
	k := g.k(x.obj)
	g.bt(x.idx)
	g.nap(x.obj, rDX)
	g.diaChi(k)
	switch k {
	case jkMangByte:
		a.quaRDX(rAX, 0x0F, 0xB6) // movzx eax, byte [rdx]
	case jkMang16:
		a.quaRDX(rAX, 0x48, 0x0F, 0xBF) // movsx rax, word [rdx]
	case jkMang32:
		a.quaRDX(rAX, 0x48, 0x63) // movsxd rax, dword [rdx]
	case jkMang64, jkMangT64, jkGonNguyen, jkGonThuc:
		a.quaRDX(rAX, 0x48, 0x8B) // mov rax, [rdx]
	case jkMangT32:
		a.quaRDX(0, 0xF3, 0x0F, 0x10) // movss xmm0, [rdx]
		a.by(0xF3, 0x0F, 0x5A, 0xC0)  // cvtss2sd xmm0, xmm0
		a.movqRX(rAX, 0)
	case jkDSNguyen, jkDSThuc:
		tu := int32(ctxTuNguyen)
		if k == jkDSThuc {
			tu = ctxTuThuc
		}
		a.quaRDX(rCX, 0x48, 0x8B) // mov rcx, [rdx]: từ kiểu
		a.by(rexW(rCX, r15), 0x3B)
		a.mem(rCX, r15, tu) // cmp rcx, [r15+tu]
		a.jcc(ccNE, g.bo)   // phần tử khác kiểu: để bộ thông dịch lo
		a.nap(rAX, rDX, 8)
		a.nap(rAX, rAX, 0)
	default:
		g.hong = true
	}
}

// ganPhanTu: a[i] = giá trị (a là mảng_số).
func (g *jitSinh) ganPhanTu(x *Assign, ix *Index) {
	a := g.a
	k, kv := g.k(ix.obj), g.k(x.val)
	if !laMang(k) && !(laGon(k) && kv == kieuPhanTu(k)) {
		g.hong = true
		return
	}
	if g.donGian(x.val) {
		g.bt(ix.idx)
		g.nap(ix.obj, rDX)
		g.diaChi(k)
		g.nap(x.val, rAX)
	} else {
		g.bt(x.val)
		g.day()
		g.bt(ix.idx)
		g.nap(ix.obj, rDX)
		g.diaChi(k)
		g.rut(rAX)
	}
	// đổi giá trị sang kiểu phần tử, như NumArray.setI / setF
	switch k {
	case jkMangT64:
		if kv != jkThuc {
			a.cvtsi2sd(0, rAX)
			a.movqRX(rAX, 0)
		}
	case jkMangT32:
		if kv != jkThuc {
			a.xorpd(0, 0)
			a.by(0xF3, 0x48, 0x0F, 0x2A, 0xC0) // cvtsi2ss xmm0, rax
		} else {
			a.movqXR(0, rAX)
			a.by(0xF2, 0x0F, 0x5A, 0xC0) // cvtsd2ss xmm0, xmm0
		}
		a.by(0x66, 0x0F, 0x7E, 0xC0) // movd eax, xmm0
	case jkGonNguyen, jkGonThuc:
		// đã cùng loại với phần tử (xem jitPT.ganPhanTu)
	default:
		if kv == jkThuc {
			// cắt phần lẻ; NaN, vô cực, quá lớn: để bộ thông dịch lo
			a.movqXR(0, rAX)
			a.by(0xF2, 0x48, 0x0F, 0x2C, 0xC0) // cvttsd2si rax, xmm0
			a.movImm(rCX, math.MinInt64)
			a.rr(0x39, rAX, rCX)
			a.jcc(ccE, g.bo)
		}
	}
	co := coPhanTu(k)
	if g.nhatKy {
		// nhật ký: [địa chỉ, giá trị cũ]
		a.nap(rCX, r15, ctxNK)
		a.by(rexW(rCX, r15), 0x3B)
		a.mem(rCX, r15, ctxNKHet)
		a.jcc(ccAE, g.boDay)
		a.luu(rCX, 0, rDX)
		g.day()
		switch co {
		case 1:
			a.quaRDX(rAX, 0x0F, 0xB6) // movzx eax, byte [rdx]
		case 2:
			a.quaRDX(rAX, 0x0F, 0xB7) // movzx eax, word [rdx]
		case 4:
			a.quaRDX(rAX, 0x8B) // mov eax, dword [rdx]
		default:
			a.quaRDX(rAX, 0x48, 0x8B)
		}
		a.luu(rCX, 8, rAX)
		g.rut(rAX)
		a.grp1Imm(0, rCX, 16)
		a.luu(r15, ctxNK, rCX)
	}
	switch co {
	case 1:
		a.quaRDX(rAX, 0x88) // mov [rdx], al
	case 2:
		a.quaRDX(rAX, 0x66, 0x89) // mov [rdx], ax
	case 4:
		a.quaRDX(rAX, 0x89) // mov [rdx], eax
	default:
		a.quaRDX(rAX, 0x48, 0x89) // mov [rdx], rax
	}
}

// coSan: hàm có sẵn độ_dài, căn, tuyệt_đối; kết quả trong rax.
func (g *jitSinh) coSan(c *Call, loai int) {
	a := g.a
	arg := c.args[0]
	k := g.k(arg)
	switch loai {
	case jdDoDai:
		g.bt(arg)
		off := jitDSDL
		if laMang(k) {
			off, _ = jitMangDL(k)
		}
		if laGon(k) {
			a.nap(rAX, rAX, jitDSPhu)
			off = jitGonDL(k)
		}
		a.nap(rAX, rAX, off+8)
	case jdThem:
		// thêm(ds, x): còn chỗ thì ghi x vào cuối dãy số và tăng độ dài; hết chỗ thì
		// thoát ra để bộ thông dịch cấp thêm chỗ rồi chạy lại từ đầu
		if !laGon(k) {
			g.hong = true
			return
		}
		off := jitGonDL(k)
		g.bt(c.args[1])
		g.day()
		g.bt(arg)
		a.rr(0x89, rDX, rAX)
		g.rut(rAX)
		a.nap(rDX, rDX, jitDSPhu)
		a.nap(rCX, rDX, off+8) // độ dài
		a.by(rexW(rCX, rDX), 0x3B)
		a.mem(rCX, rDX, off+16) // cmp rcx, [rdx+off+16] (sức chứa)
		a.jcc(ccAE, g.boTang)
		a.by(0x48, 0x83, 0x82) // add qword [rdx+off+8], 1
		a.u32(uint32(off + 8))
		a.by(1)
		a.nap(rDX, rDX, off)
		a.by(0x48, 0x89, 0x04, 0xCA) // mov [rdx+rcx*8], rax
	case jdCan:
		g.btX(arg)
		a.xorpd(1, 1)
		a.ucomisd(0, 1)
		a.jcc(ccB, g.bo)             // số âm (hoặc NaN): để bộ thông dịch báo lỗi / lo
		a.by(0xF2, 0x0F, 0x51, 0xC0) // sqrtsd xmm0, xmm0
		a.movqRX(rAX, 0)
	case jdTuyetDoi:
		g.bt(arg)
		if k == jkThuc {
			a.by(0x48, 0x0F, 0xBA, 0xF0, 63) // btr rax, 63 (như math.Abs)
			return
		}
		a.rr(0x89, rCX, rAX)
		a.by(0x48, 0xC1, 0xF9, 63) // sar rcx, 63
		a.rr(0x31, rAX, rCX)
		a.rr(0x29, rAX, rCX)
		a.jcc(ccO, g.bo) // -2^63: kết quả là số nguyên lớn
	default:
		g.hong = true
	}
}

// ---------------------------------------------------------------- chia cho hằng số

// jitMagic: số nhân "ma thuật" để chia số nguyên có dấu 64 bit cho hằng c (c > 2, không
// phải lũy thừa của 2): trunc(x / c) = (hi(x * M) >> s) - (x >> 63), với M = ⌈2^(64+s) / c⌉,
// s = độ dài bit của c - 1 (M nằm trong [2^63, 2^64), xem Hacker's Delight, mục 10-3).
func jitMagic(c int64) (s uint, m uint64) {
	s = uint(bits.Len64(uint64(c)) - 1)
	C := big.NewInt(c)
	M := new(big.Int).Lsh(big.NewInt(1), 64+s)
	M.Add(M, C)
	M.Sub(M, big.NewInt(1))
	M.Div(M, C)
	return s, M.Uint64()
}

// chiaHang: x // c, x % c, x / c với c là hằng số nguyên dương nhỏ: thay lệnh chia (rất
// chậm) bằng dịch bit hoặc nhân. Kết quả giống hệt phép chia thường (làm tròn xuống, số
// dư cùng dấu với số chia; '/' không chia hết thì chạy lại để ra số thực).
func (g *jitSinh) chiaHang(x *Bin) bool {
	if x.op != opDiv && x.op != opFloorDiv && x.op != opMod {
		return false
	}
	l, ok := x.r.(*Lit)
	if !ok {
		return false
	}
	c, ok := l.val.(int64)
	if !ok || c < 2 || c > math.MaxInt32 {
		return false
	}
	a := g.a
	g.bt(x.l)
	if c&(c-1) == 0 {
		k := byte(bits.TrailingZeros64(uint64(c)))
		switch x.op {
		case opMod:
			a.by(0x48, 0x25) // and rax, c-1
			a.u32(uint32(c - 1))
		case opDiv:
			a.by(0x48, 0xA9) // test rax, c-1
			a.u32(uint32(c - 1))
			a.jcc(ccNE, g.bo)
			a.by(0x48, 0xC1, 0xF8, k) // sar rax, k
		default:
			a.by(0x48, 0xC1, 0xF8, k) // sar rax, k
		}
		return true
	}
	s, m := jitMagic(c)
	a.rr(0x89, rCX, rAX) // rcx = x
	if m&1 == 0 {
		a.movImm(rAX, int64(m>>1))
		a.by(0x48, 0xF7, 0xE9) // imul rcx: rdx:rax = rax * rcx
		if s > 1 {
			a.by(0x48, 0xC1, 0xFA, byte(s-1)) // sar rdx, s-1
		}
	} else {
		a.movImm(rAX, int64(m))
		a.by(0x48, 0xF7, 0xE9) // imul rcx
		a.rr(0x01, rDX, rCX)   // add rdx, rcx
		a.by(0x48, 0xC1, 0xFA, byte(s))
	}
	a.rr(0x89, rAX, rCX)
	a.by(0x48, 0xC1, 0xF8, 63) // sar rax, 63
	a.rr(0x29, rDX, rAX)       // rdx = trunc(x / c)
	// số dư: rcx = x - q*c
	a.by(0x48, 0x69, 0xC2) // imul rax, rdx, c
	a.u32(uint32(c))
	a.rr(0x29, rCX, rAX)
	// làm tròn xuống: số dư âm thì q -= 1, dư += c
	duong := a.nhanMoi()
	a.rr(0x85, rCX, rCX)
	a.jcc(ccNS, duong)
	a.incdec(1, rDX)
	a.grp1Imm(0, rCX, int32(c))
	a.dat(duong)
	switch x.op {
	case opMod:
		a.rr(0x89, rAX, rCX)
	case opDiv:
		a.rr(0x85, rCX, rCX)
		a.jcc(ccNE, g.bo)
		a.rr(0x89, rAX, rDX)
	default:
		a.rr(0x89, rAX, rDX)
	}
	return true
}
