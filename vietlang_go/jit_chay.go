package main

// Giai đoạn 7: chạy mã máy đã dịch (dùng chung cho mọi máy; trên máy chưa có bộ sinh
// mã thì jitCoMay = false và mọi hàm chạy bằng bộ thông dịch như cũ).

import (
	"encoding/binary"
	"math"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"
)

// Bố cục vùng ctx mà mã máy đọc / ghi (byte).
const (
	ctxRsp      = 0
	ctxDung     = 8
	ctxTang     = 16
	ctxDinh     = 24
	ctxKQ       = 32
	ctxTT       = 40
	ctxDay      = 48
	ctxDongDung = 56 // bị dừng (Ctrl+C) trong vòng lặp: hàm thứ mấy << 32 | số dòng
	ctxThamSo   = 64
	ctxVao      = 320  // tối đa 200 giá trị
	ctxTuNguyen = 1920 // từ kiểu của số nguyên trong một Value (để đọc phần tử danh sách)
	ctxTuThuc   = 1928 // từ kiểu của số thực trong một Value
	ctxNK       = 1936 // nhật ký ghi mảng: chỗ ghi mục tiếp theo
	ctxNKHet    = 1944 // nhật ký ghi mảng: hết chỗ
	ctxXmm      = 1952 // giữ xmm6..xmm15 của nơi gọi (10 x 16 byte, tới 2112)
	ctxRa       = 2112 // vòng lặp dịch riêng: giá trị các biến khi chạy xong (tối đa jitRaToiDa)
)

const jitRaToiDa = 200

// Trạng thái kết thúc (ctxTT): 0 xong, 1 phải chạy lại bằng bộ thông dịch, 2 nhật ký ghi
// mảng đầy (chạy lại bằng mã máy theo cách chụp cả mảng).
const jitTTNhatKyDay = 2

// jitTTHetCho: danh sách hết chỗ để thêm phần tử (cấp thêm chỗ rồi chạy lại từ đầu).
const jitTTHetCho = 3

// jitCachGhi: cách giữ giá trị cũ của các phần tử mảng_số bị ghi, để chạy lại được.
//
// Mặc định mã máy ghi nhật ký: trước mỗi lần ghi a[i], lưu địa chỉ và giá trị cũ. Hàm ghi
// quá nhiều phần tử trong một lần gọi (nhật ký đầy) thì chuyển hẳn sang cách chụp: chép
// cả các mảng trước khi chạy, dùng bản mã máy không ghi nhật ký.
type jitCachGhi struct {
	chup   atomic.Bool
	motLan sync.Once
	maChup *jitMa
}

func (u *jitDonVi) layMaChup() *jitMa {
	u.ghi.motLan.Do(func() { u.ghi.maChup = jitDich(u, false) })
	return u.ghi.maChup
}

// Từ kiểu (nửa đầu của một Value chứa số nguyên / số thực): mã máy so với nó để biết
// phần tử danh sách có đúng kiểu không.
func tuKieu(v Value) uint64 { return uint64((*[2]uintptr)(unsafe.Pointer(&v))[0]) }

var jitTuNguyen, jitTuThuc = tuKieu(int64(0)), tuKieu(float64(0))

// Nhật ký ghi mảng: mỗi mục 16 byte (địa chỉ phần tử, giá trị cũ).
const jitNKCo = 1 << 20

var jitKhoNK struct {
	mu   sync.Mutex
	ranh [][]byte
}

func jitLayNK() []byte {
	jitKhoNK.mu.Lock()
	defer jitKhoNK.mu.Unlock()
	if n := len(jitKhoNK.ranh); n > 0 {
		v := jitKhoNK.ranh[n-1]
		jitKhoNK.ranh = jitKhoNK.ranh[:n-1]
		return v
	}
	return make([]byte, jitNKCo)
}

func jitTraNK(v []byte) {
	jitKhoNK.mu.Lock()
	if len(jitKhoNK.ranh) < 4 {
		jitKhoNK.ranh = append(jitKhoNK.ranh, v)
	}
	jitKhoNK.mu.Unlock()
}

// Bản chụp mảng (khi nhật ký không đủ chỗ): vùng nhớ cấp ngoài bộ nhớ của Go (bộ dọn bộ
// nhớ không phải để ý tới) và dùng lại giữa các lần chạy, vì cấp vùng mới hàng chục MB mỗi
// lần gọi hàm rất tốn.
type jitVungChup struct {
	b   []byte
	hdh bool // cấp bằng jitCapVung (phải trả bằng jitBoVung)
}

var jitKhoChup struct {
	mu   sync.Mutex
	ranh []jitVungChup
	tong int
}

const jitChupGiuToiDa = 512 << 20 // giữ lại tối đa 512 MB vùng chụp không dùng tới

func jitLayChup(n int) jitVungChup {
	jitKhoChup.mu.Lock()
	chon := -1
	for i, v := range jitKhoChup.ranh {
		if cap(v.b) >= n && (chon < 0 || cap(v.b) < cap(jitKhoChup.ranh[chon].b)) {
			chon = i
		}
	}
	if chon >= 0 {
		v := jitKhoChup.ranh[chon]
		jitKhoChup.ranh = append(jitKhoChup.ranh[:chon], jitKhoChup.ranh[chon+1:]...)
		jitKhoChup.tong -= cap(v.b)
		jitKhoChup.mu.Unlock()
		v.b = v.b[:n]
		return v
	}
	jitKhoChup.mu.Unlock()
	co := (n + 1<<20 - 1) &^ (1<<20 - 1) // làm tròn lên 1 MB để dễ dùng lại
	if b := jitCapVung(co); b != nil {
		return jitVungChup{b: b[:n], hdh: true}
	}
	return jitVungChup{b: make([]byte, n)}
}

func jitTraChup(v jitVungChup) {
	jitKhoChup.mu.Lock()
	if len(jitKhoChup.ranh) < 8 && jitKhoChup.tong+cap(v.b) <= jitChupGiuToiDa {
		jitKhoChup.ranh = append(jitKhoChup.ranh, v)
		jitKhoChup.tong += cap(v.b)
		v.hdh = false
	}
	jitKhoChup.mu.Unlock()
	if v.hdh {
		jitBoVung(v.b[:cap(v.b)])
	}
}

// duLieuByte: dữ liệu của mảng nhìn như dãy byte (cùng vùng nhớ, không chép).
func (a *NumArray) duLieuByte() []byte {
	n := a.extLen()
	if n == 0 {
		return nil
	}
	switch a.kind {
	case kByte:
		return a.b[:n]
	case kInt16:
		return unsafe.Slice((*byte)(unsafe.Pointer(&a.i16[0])), 2*n)
	case kInt32:
		return unsafe.Slice((*byte)(unsafe.Pointer(&a.i32[0])), 4*n)
	case kInt64:
		return unsafe.Slice((*byte)(unsafe.Pointer(&a.i64[0])), 8*n)
	case kFloat32:
		return unsafe.Slice((*byte)(unsafe.Pointer(&a.f32[0])), 4*n)
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&a.f64[0])), 8*n)
}

// vungDuLieu: địa chỉ đầu, cuối (byte) và cỡ phần tử của dữ liệu trong mảng.
func (a *NumArray) vungDuLieu() (dau, cuoi uintptr, co int) {
	n := a.extLen()
	if n == 0 {
		return 0, 0, 1
	}
	switch a.kind {
	case kByte:
		dau, co = uintptr(unsafe.Pointer(&a.b[0])), 1
	case kInt16:
		dau, co = uintptr(unsafe.Pointer(&a.i16[0])), 2
	case kInt32:
		dau, co = uintptr(unsafe.Pointer(&a.i32[0])), 4
	case kInt64:
		dau, co = uintptr(unsafe.Pointer(&a.i64[0])), 8
	case kFloat32:
		dau, co = uintptr(unsafe.Pointer(&a.f32[0])), 4
	default:
		dau, co = uintptr(unsafe.Pointer(&a.f64[0])), 8
	}
	return dau, dau + uintptr(n*co), co
}

// datBit: ghi lại phần tử i đúng như các bit cũ mà mã máy lưu trong nhật ký.
func (a *NumArray) datBit(i int, v uint64) {
	switch a.kind {
	case kByte:
		a.b[i] = byte(v)
	case kInt16:
		a.i16[i] = int16(v)
	case kInt32:
		a.i32[i] = int32(v)
	case kInt64:
		a.i64[i] = int64(v)
	case kFloat32:
		a.f32[i] = math.Float32frombits(uint32(v))
	default:
		a.f64[i] = math.Float64frombits(v)
	}
}

// traNhatKy: trả các phần tử đã ghi về như cũ (đi ngược nhật ký).
func traNhatKy(nk []byte, het uint64, mangs []jitVungSo) {
	le := binary.LittleEndian
	dau := uint64(uintptr(unsafe.Pointer(&nk[0])))
	for p := het; p > dau; p -= 16 {
		o := int(p - dau - 16)
		dc, cu := uintptr(le.Uint64(nk[o:])), le.Uint64(nk[o+8:])
		for _, m := range mangs {
			if d, c, co := m.vungDuLieu(); dc >= d && dc < c {
				m.datBit(int(dc-d)/co, cu)
				break
			}
		}
	}
}

// jitMa: mã máy của một đơn vị.
type jitMa struct {
	b   []byte
	dau uintptr
}

// jitTrang: trạng thái dịch của một hàm (gắn vào FnInfo).
type jitTrang struct {
	khong       atomic.Bool // không bao giờ dịch hàm này
	cauTrucDuoc atomic.Bool // thân hàm chỉ có câu lệnh mã máy làm được (đã xét)
	mu          sync.Mutex
	ban         map[string]*jitDonVi // theo kiểu các đối số
	hong        int
}

// jitDem: số lần chạy xong bằng mã máy (cho kiểm thử).
var jitDem int64

// jitBat: có dùng mã máy không. Tắt bằng biến môi trường VIETLANG_JIT=0 hoặc --khong-jit.
var jitBat = jitCoMay && os.Getenv("VIETLANG_JIT") != "0"

// Vùng ctx + ngăn xếp riêng cho mỗi lần chạy (dùng lại, mỗi luồng một vùng).
const (
	jitCtxCo  = 4096
	jitNganCo = 8 << 20
)

var jitKho struct {
	mu   sync.Mutex
	ranh [][]byte
}

func jitLayVung() []byte {
	jitKho.mu.Lock()
	if n := len(jitKho.ranh); n > 0 {
		v := jitKho.ranh[n-1]
		jitKho.ranh = jitKho.ranh[:n-1]
		jitKho.mu.Unlock()
		return v
	}
	jitKho.mu.Unlock()
	return jitCapVung(jitCtxCo + jitNganCo)
}

func jitTraVung(v []byte) {
	jitKho.mu.Lock()
	if len(jitKho.ranh) < 16 {
		jitKho.ranh = append(jitKho.ranh, v)
	}
	jitKho.mu.Unlock()
}

func (fi *FnInfo) jitCua() *jitTrang {
	if t := fi.jit.Load(); t != nil {
		return t
	}
	t := &jitTrang{ban: map[string]*jitDonVi{}}
	if !fi.jit.CompareAndSwap(nil, t) {
		return fi.jit.Load()
	}
	return t
}

func jitBits(v Value) uint64 {
	switch x := v.(type) {
	case int64:
		return uint64(x)
	case float64:
		return math.Float64bits(x)
	case bool:
		if x {
			return 1
		}
	case *NumArray:
		return diaChiCon(unsafe.Pointer(x))
	case *List:
		return diaChiCon(unsafe.Pointer(x))
	}
	return 0
}

// diaChiCon: địa chỉ của con trỏ p dưới dạng số, để mã máy dùng. Đọc thẳng các bit của
// con trỏ (cùng cỡ với uintptr) chứ không đổi kiểu số, nên không lẫn với số nguyên của
// chương trình.
func diaChiCon(p unsafe.Pointer) uint64 {
	return uint64(*(*uintptr)(unsafe.Pointer(&p)))
}

// thuJit: chạy hàm f (Env đã có đối số) bằng mã máy nếu được. ok = false: hãy chạy bằng
// bộ thông dịch (Env chưa bị đụng tới).
func (it *Interp) thuJit(f *Func, env *Env) (Value, bool) {
	if debugOn || len(f.params) > 30 {
		return nil, false
	}
	tr := f.info.jitCua()
	if tr.khong.Load() {
		return nil, false
	}
	if _, ok := env.getLocal(symThis); ok {
		// phương thức: để bộ thông dịch lo, khỏi xét lại ở các lần gọi sau
		tr.khong.Store(true)
		return nil, false
	}
	if !tr.cauTrucDuoc.Load() {
		// thân hàm có câu lệnh mã máy không làm được thì không bao giờ dịch, bất kể kiểu
		// đối số: đánh dấu ngay từ lần gọi đầu để các lần sau khỏi dò kiểu đối số
		if !jitCauTruc(f.info, f.body) {
			tr.khong.Store(true)
			return nil, false
		}
		tr.cauTrucDuoc.Store(true)
	}
	var sigB [30]byte
	var args [30]Value
	for i, ps := range f.info.psyms {
		v, _ := env.getLocal(ps)
		k := jkCua(v)
		if k == jkChua {
			return nil, false
		}
		sigB[i] = byte('0' + k)
		args[i] = v
	}
	n := len(f.params)
	tr.mu.Lock()
	u, co := tr.ban[string(sigB[:n])]
	tr.mu.Unlock()
	if !co {
		u = it.jitPhanTich(f, it.envHam(f), args[:n])
		if u != nil {
			u.ma = jitDich(u, true)
		}
		if u == nil || u.ma == nil {
			u = &jitDonVi{}
		}
		tr.mu.Lock()
		tr.ban[string(sigB[:n])] = u
		if u.ma == nil {
			if tr.hong++; tr.hong >= 4 {
				tr.khong.Store(true)
			}
		}
		tr.mu.Unlock()
	}
	if u.ma == nil || atomic.LoadInt32(&u.chet) != 0 {
		return nil, false
	}

	// Lúc chạy: tìm lại các hàm được gọi và các giá trị đọc từ ngoài, kiểm tra vẫn như
	// lúc dịch (tên có thể đã được gán lại).
	var envsA [64]*Env
	var fnsA [64]*Func
	envs, fns := envsA[:len(u.hams)], fnsA[:len(u.hams)]
	envs[0], fns[0] = it.envHam(f), f
	for _, g := range u.goi {
		fv, ok := envs[g.tu].lookup(g.sym)
		if !ok {
			return nil, false
		}
		fn, ok := fv.(*Func)
		if !ok || fn.info != u.hams[g.k].fi {
			return nil, false
		}
		e := it.envHam(fn)
		if envs[g.k] == nil {
			envs[g.k], fns[g.k] = e, fn
		} else if envs[g.k] != e {
			return nil, false
		}
	}
	for _, d := range u.dung {
		if bv, ok := envs[d.tu].lookup(d.sym); !ok || bv != Value(d.b) {
			return nil, false
		}
	}
	var vaoA [16]Value
	vaos := vaoA[:0]
	if len(u.vao) > len(vaoA) {
		vaos = make([]Value, 0, len(u.vao))
	}
	for _, vi := range u.vao {
		v, ok := envs[vi.ham].lookup(vi.sym)
		if !ok || jkCua(v) != vi.k {
			return nil, false
		}
		vaos = append(vaos, v)
	}
	kq, ok := it.jitChay(u, fns, args[:n], vaos, 0, nil)
	if !ok {
		return nil, false
	}
	switch u.ketQua {
	case jkNguyen:
		return it.boxInt(int64(kq)), true
	case jkThuc:
		return it.boxFloat(math.Float64frombits(kq)), true
	case jkLogic:
		return kq != 0, true
	}
	return nil, true
}

// jitVungSo: dãy số mà mã máy ghi thẳng vào được: mảng_số, danh sách lưu thẳng số.
type jitVungSo interface {
	vungDuLieu() (dau, cuoi uintptr, co int)
	datBit(i int, v uint64)
	duLieuByte() []byte
}

// jitChay: chạy mã máy của đơn vị u. args: đối số của hàm gốc (hay các biến của vòng
// lặp dịch riêng); vaos: giá trị đọc từ ngoài, cùng thứ tự với u.vao (đã kiểm tra kiểu);
// goiY: số phần tử dự kiến thêm vào danh sách (để cấp chỗ một lần); ra: nhận giá trị các
// biến của vòng lặp dịch riêng. ok = false: hãy chạy lại bằng bộ thông dịch (mọi mảng,
// danh sách đã được trả về như cũ).
func (it *Interp) jitChay(u *jitDonVi, fns []*Func, args, vaos []Value, goiY int, ra []uint64) (uint64, bool) {
	vung := jitLayVung()
	if vung == nil {
		return 0, false
	}
	ctx := vung[:jitCtxCo]
	le := binary.LittleEndian
	// dãy số có thể bị ghi (để trả lại như cũ khi phải chạy lại), danh sách có thể được
	// thêm phần tử (để trả lại độ dài cũ)
	var ghiA [8]jitVungSo
	var themA [8]*List
	var daiA [8]int
	ghi, dsThem, daiCu := ghiA[:0], themA[:0], daiA[:0]
	xet := func(v Value) {
		var vs jitVungSo
		switch x := v.(type) {
		case *NumArray:
			vs = x
		case *List:
			if x.loai() == lkChung {
				if len(x.vals) != 0 || jkCua(x) != jkGonNguyen {
					return
				}
				x.batDauGon(lkNguyen) // danh sách rỗng: lưu thẳng số nguyên từ giờ
			}
			vs = x
			if u.coThem && !slices.Contains(dsThem, x) {
				dsThem = append(dsThem, x)
				daiCu = append(daiCu, x.dai())
			}
		default:
			return
		}
		if u.coGhi && !slices.Contains(ghi, vs) {
			ghi = append(ghi, vs)
		}
	}
	for i, v := range vaos {
		xet(v)
		le.PutUint64(ctx[ctxVao+8*i:], jitBits(v))
	}
	for i, v := range args {
		xet(v)
		le.PutUint64(ctx[ctxThamSo+8*i:], jitBits(v))
	}
	goc := uintptr(unsafe.Pointer(&vung[0]))
	le.PutUint64(ctx[ctxDung:], uint64(uintptr(unsafe.Pointer(&it.stop))))
	le.PutUint64(ctx[ctxTang:], uint64(maxCallDepth-it.depth))
	le.PutUint64(ctx[ctxDinh:], uint64((goc+uintptr(len(vung)))&^15))
	le.PutUint64(ctx[ctxDay:], uint64(goc+jitCtxCo+64*1024))
	le.PutUint64(ctx[ctxTuNguyen:], jitTuNguyen)
	le.PutUint64(ctx[ctxTuThuc:], jitTuThuc)

	ma := u.ma
	var nk []byte          // nhật ký (cách mặc định)
	var chup []jitVungChup // bản chụp (cách chụp), cùng thứ tự với ghi
	// traLai: trả các phần tử đã ghi về như cũ (không đụng tới độ dài danh sách)
	traLai := func() {
		if nk != nil {
			traNhatKy(nk, le.Uint64(ctx[ctxNK:]), ghi)
			jitTraNK(nk)
			nk = nil
		}
		for i, c := range chup {
			copy(ghi[i].duLieuByte(), c.b)
			jitTraChup(c)
		}
		chup = nil
	}
	traDai := func() {
		for i, l := range dsThem {
			l.datDaiGon(daiCu[i])
		}
	}
	var tt, kq, dd uint64
	for soTang := 0; ; {
		if u.coGhi && u.ghi.chup.Load() {
			if ma = u.layMaChup(); ma == nil {
				jitTraVung(vung)
				return 0, false
			}
			tong := 0
			for _, m := range ghi {
				tong += len(m.duLieuByte())
			}
			if tong > 1<<30 {
				jitTraVung(vung)
				return 0, false
			}
			chup = make([]jitVungChup, len(ghi))
			for i, m := range ghi {
				src := m.duLieuByte()
				chup[i] = jitLayChup(len(src))
				copy(chup[i].b, src)
			}
		} else if u.coGhi {
			nk = jitLayNK()
			d := uint64(uintptr(unsafe.Pointer(&nk[0])))
			le.PutUint64(ctx[ctxNK:], d)
			le.PutUint64(ctx[ctxNKHet:], d+uint64(len(nk)))
		}
		le.PutUint64(ctx[ctxTT:], 1)
		le.PutUint64(ctx[ctxDongDung:], 0)
		chay := func() { ffiGoiThuong(ma.dau, []uintptr{goc}) }
		if it.nhieuLuong() && !u.coChua {
			it.unblocked(chay)
		} else {
			// mảng / danh sách dùng chung với luồng khác: giữ khóa trong lúc chạy
			chay()
		}
		tt, kq, dd = le.Uint64(ctx[ctxTT:]), le.Uint64(ctx[ctxKQ:]), le.Uint64(ctx[ctxDongDung:])
		if tt == jitTTNhatKyDay {
			// nhật ký đầy: trả lại như cũ rồi chạy lại bằng cách chụp cả mảng
			traLai()
			traDai()
			u.ghi.chup.Store(true)
			continue
		}
		if tt == jitTTHetCho && soTang < 64 {
			// danh sách hết chỗ: trả lại như cũ, cấp thêm chỗ cho danh sách đầy rồi chạy lại
			traLai()
			for i, l := range dsThem {
				l.choThemGon(daiCu[i] + goiY)
			}
			traDai()
			soTang++
			continue
		}
		break
	}
	runtime.KeepAlive(args)
	runtime.KeepAlive(vaos)
	if tt != 0 && dd != 0 && atomic.LoadInt32(&it.stop) != 0 {
		// bị dừng giữa vòng lặp: báo lỗi ở đúng dòng như bộ thông dịch (các phần tử đã
		// ghi, đã thêm giữ nguyên, như khi bộ thông dịch bị dừng)
		if nk != nil {
			jitTraNK(nk)
		}
		for _, c := range chup {
			jitTraChup(c)
		}
		jitTraVung(vung)
		if f := fns[dd>>32]; f != nil {
			it.curMod = f.mod
		}
		it.fail(int(uint32(dd)), "Chương trình bị dừng bởi người dùng")
	}
	if tt != 0 {
		traLai() // chạy lại bằng bộ thông dịch: trả các phần tử đã ghi, độ dài về như cũ
		traDai()
	} else {
		for j := range ra {
			ra[j] = le.Uint64(ctx[ctxRa+8*j:])
		}
	}
	for _, c := range chup {
		jitTraChup(c)
	}
	if nk != nil {
		jitTraNK(nk)
	}
	jitTraVung(vung)
	lan := atomic.AddInt32(&u.soLan, 1)
	if tt != 0 {
		if bo := atomic.AddInt32(&u.soBo, 1); bo >= 4 && bo*4 > lan {
			atomic.StoreInt32(&u.chet, 1) // hay phải chạy lại: thôi dùng mã máy cho bộ kiểu này
		}
		return 0, false
	}
	atomic.AddInt64(&jitDem, 1)
	return kq, true
}

// Danh sách lưu thẳng số nhìn như một dãy số cho mã máy (xem jitVungSo).
func (l *List) duLieuByte() []byte {
	p := l.phu
	switch {
	case p == nil:
		return nil
	case p.loai == lkNguyen && len(p.so) > 0:
		return unsafe.Slice((*byte)(unsafe.Pointer(&p.so[0])), 8*len(p.so))
	case p.loai == lkThuc && len(p.thuc) > 0:
		return unsafe.Slice((*byte)(unsafe.Pointer(&p.thuc[0])), 8*len(p.thuc))
	}
	return nil
}

func (l *List) vungDuLieu() (dau, cuoi uintptr, co int) {
	b := l.duLieuByte()
	if len(b) == 0 {
		return 0, 0, 8
	}
	dau = uintptr(unsafe.Pointer(&b[0]))
	return dau, dau + uintptr(len(b)), 8
}

func (l *List) datBit(i int, v uint64) {
	if l.phu.loai == lkThuc {
		l.phu.thuc[i] = math.Float64frombits(v)
		return
	}
	l.phu.so[i] = int64(v)
}

// datDaiGon: đặt lại độ dài (chỉ thu ngắn) của danh sách lưu thẳng số.
func (l *List) datDaiGon(n int) {
	if p := l.phu; p != nil {
		switch p.loai {
		case lkNguyen:
			p.so = p.so[:n]
		case lkThuc:
			p.thuc = p.thuc[:n]
		}
	}
}

// choThemGon: danh sách lưu thẳng số đang đầy thì cấp thêm chỗ: ít nhất gấp đôi, và đủ
// cho 'can' phần tử.
func (l *List) choThemGon(can int) {
	p := l.phu
	if p == nil {
		return
	}
	switch p.loai {
	case lkNguyen:
		if len(p.so) == cap(p.so) {
			p.so = choRong(p.so, max(2*cap(p.so), can, 16))
		}
	case lkThuc:
		if len(p.thuc) == cap(p.thuc) {
			p.thuc = choRong(p.thuc, max(2*cap(p.thuc), can, 16))
		}
	}
}
