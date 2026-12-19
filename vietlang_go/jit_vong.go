package main

// Giai đoạn 13: dịch riêng một vòng lặp 'lặp ... từ ... đến' chạy nhiều lần.
//
// Trước đây mã máy chỉ dùng được khi cả hàm dịch được. Hàm thường có vài câu lệnh mã máy
// không làm được (tạo danh sách, gọi sắp_xếp, in...) nên cả hàm chạy bằng bộ thông dịch,
// kể cả vòng lặp hàng triệu lần bên trong. Giờ bộ thông dịch gặp vòng lặp nhiều lần lặp
// thì thử dịch riêng vòng lặp đó: các biến vòng lặp dùng tới làm "tham số" (đọc từ môi
// trường lúc vào), chạy xong thì ghi các biến vòng lặp đã gán trở lại môi trường.
//
// Như hàm được dịch, vòng lặp không có tác dụng phụ nào ngoài ghi mảng_số / danh sách
// (trả lại được) và gán biến (chỉ ghi lại khi chạy xong). Gặp trường hợp hiếm thì bỏ kết
// quả, trả mảng, danh sách về như cũ và bộ thông dịch chạy lại cả vòng lặp từ đầu.

import (
	"math"
	"slices"
	"sync"
	"sync/atomic"
)

// jitVongToiThieu: vòng lặp có ít nhất ngần này lần lặp mới thử dịch.
const jitVongToiThieu = 64

type jitTrangVong struct {
	khong atomic.Bool
	ctMot sync.Once
	ct    *jitCTVong
	mu    sync.Mutex
	ban   map[string]*jitDonVi // theo tên nào có sẵn lúc vào và kiểu của chúng
	hong  int
}

// jitCTVong: phần không phụ thuộc giá trị của vòng lặp.
type jitCTVong struct {
	ok   bool
	ten  []string        // mọi tên dùng như giá trị hoặc được gán, theo thứ tự cố định
	sym  map[string]Sym  // số hiệu của từng tên
	ghi  map[string]bool // tên được gán / khai báo trong vòng lặp (kể cả biến lặp)
	khai map[string]bool // tên khai báo bằng 'đặt' hoặc là biến lặp
}

var jitFIVong = &FnInfo{}

func (s *For) jitCua() *jitTrangVong {
	if t := s.jit.Load(); t != nil {
		return t
	}
	t := &jitTrangVong{ban: map[string]*jitDonVi{}}
	if !s.jit.CompareAndSwap(nil, t) {
		return s.jit.Load()
	}
	return t
}

// jitCauTrucVong: xét vòng lặp một lần: có câu lệnh mã máy không làm được không, dùng những tên nào.
func jitCauTrucVong(s *For) *jitCTVong {
	ct := &jitCTVong{sym: map[string]Sym{}, ghi: map[string]bool{}, khai: map[string]bool{}}
	body := []Stmt{s}
	if !jitCauTrucCache(jitFIVong, body) {
		return ct
	}
	ok := true
	dem, goi := map[string]int{}, map[string]int{}
	thay := func(t string, sym Sym) {
		if _, co := ct.sym[t]; !co {
			ct.sym[t] = sym
			ct.ten = append(ct.ten, t)
		}
	}
	if !duyetCay(body, func(n interface{}) {
		switch x := n.(type) {
		case *Var:
			dem[x.name]++
			thay(x.name, x.sym)
		case *Call:
			if v, la := x.f.(*Var); la {
				goi[v.name]++
			}
		case *Let:
			ct.ghi[x.name], ct.khai[x.name] = true, true
			thay(x.name, x.sym)
		case *For:
			ct.ghi[x.v], ct.khai[x.v] = true, true
			thay(x.v, x.vs)
		case *Assign:
			if v, la := x.target.(*Var); la {
				ct.ghi[v.name] = true
			}
		case *Return:
			ok = false
		}
	}) || !ok {
		return ct
	}
	// tên chỉ dùng để gọi hàm thì không phải biến của vòng lặp
	ten := ct.ten[:0]
	for _, t := range ct.ten {
		if ct.ghi[t] || dem[t] > goi[t] {
			ten = append(ten, t)
		}
	}
	ct.ten = ten
	ct.ok = len(ct.ten) <= 30
	return ct
}

// thuJitVong: chạy vòng lặp s (môi trường env, soLan lần lặp, bộ thông dịch đã kiểm tra
// các cận) bằng mã máy nếu được. false: hãy chạy bằng bộ thông dịch (env chưa bị đụng tới).
func (it *Interp) thuJitVong(s *For, env *Env, soLan int64) bool {
	if !jitBat || debugOn || soLan < jitVongToiThieu {
		return false
	}
	tr := s.jitCua()
	if tr.khong.Load() {
		return false
	}
	tr.ctMot.Do(func() { tr.ct = jitCauTrucVong(s) })
	ct := tr.ct
	if !ct.ok {
		tr.khong.Store(true)
		return false
	}
	var khoaA [30]byte
	var argA [30]Value
	var thamA [30]string
	var chuEnv [30]*Env
	khoa := khoaA[:len(ct.ten)]
	args, tham := argA[:0], thamA[:0]
	for i, t := range ct.ten {
		sym := ct.sym[t]
		v, coTai := env.getLocal(sym)
		chu := env
		if !coTai {
			if chu = env.parent.owner(sym); chu != nil {
				v, _ = chu.getLocal(sym)
			}
		}
		chuEnv[i] = chu
		if chu == nil {
			// chưa có: phải là biến khai báo trong vòng lặp
			if !ct.khai[t] {
				return false
			}
			khoa[i] = '-'
			continue
		}
		if ct.khai[t] && !coTai {
			return false // 'đặt' trùng tên biến ở ngoài hàm: để bộ thông dịch lo
		}
		if ct.ghi[t] && chu.consts != nil && chu.consts[sym] != nil {
			return false // gán vào hằng: bộ thông dịch báo lỗi
		}
		k := jkCua(v)
		if k == jkChua || (ct.ghi[t] && !laTho(k)) {
			return false
		}
		khoa[i] = byte('0' + k)
		args = append(args, v)
		tham = append(tham, t)
	}
	tr.mu.Lock()
	u, co := tr.ban[string(khoa)]
	tr.mu.Unlock()
	if !co {
		u = it.jitPhanTichVong(s, env, ct, tham, args)
		if u != nil {
			u.ma = jitDich(u, true)
		}
		if u == nil || u.ma == nil {
			u = &jitDonVi{}
		}
		tr.mu.Lock()
		tr.ban[string(khoa)] = u
		if u.ma == nil {
			if tr.hong++; tr.hong >= 4 {
				tr.khong.Store(true)
			}
		}
		tr.mu.Unlock()
	}
	if u.ma == nil || atomic.LoadInt32(&u.chet) != 0 {
		return false
	}
	// tìm lại các hàm được gọi, kiểm tra vẫn như lúc dịch
	var envsA [64]*Env
	var fnsA [64]*Func
	envs, fns := envsA[:len(u.hams)], fnsA[:len(u.hams)]
	envs[0] = env
	for _, g := range u.goi {
		fv, ok := envs[g.tu].lookup(g.sym)
		if !ok {
			return false
		}
		fn, ok := fv.(*Func)
		if !ok || fn.info != u.hams[g.k].fi {
			return false
		}
		e := it.envHam(fn)
		if envs[g.k] == nil {
			envs[g.k], fns[g.k] = e, fn
		} else if envs[g.k] != e {
			return false
		}
	}
	for _, d := range u.dung {
		if bv, ok := envs[d.tu].lookup(d.sym); !ok || bv != Value(d.b) {
			return false
		}
	}
	var vaoA [16]Value
	vaos := vaoA[:0]
	for _, vi := range u.vao {
		v, ok := envs[vi.ham].lookup(vi.sym)
		if !ok || jkCua(v) != vi.k {
			return false
		}
		vaos = append(vaos, v)
	}
	var raA [jitRaToiDa]uint64
	h := u.hams[0]
	ra := raA[:len(h.ra)]
	if _, ok := it.jitChay(u, fns, args, vaos, int(min(soLan, 1<<24)), ra); !ok {
		return false
	}
	// ghi các biến đã gán trở lại môi trường
	nBien := len(h.raTen) - len(h.coTen)
	for j, t := range h.raTen[:nBien] {
		i := slices.Index(ct.ten, t)
		if t2, la := h.coTen[t]; la {
			if ra[nBien+slices.Index(h.raTen[nBien:], t2)] == 0 {
				continue // chưa từng được gán: không tạo biến
			}
		}
		var v Value
		bits := ra[j]
		switch h.bienK[t] {
		case jkNguyen:
			v = it.boxInt(int64(bits))
		case jkThuc:
			v = it.boxFloat(math.Float64frombits(bits))
		case jkLogic:
			v = bits != 0
		default:
			continue
		}
		chu := chuEnv[i]
		if chu == nil {
			chu = env
		}
		chu.setLocal(ct.sym[t], v)
	}
	return true
}

// jitPhanTichVong: phân tích vòng lặp s như thân một hàm có tham số là các tên có sẵn lúc vào.
func (it *Interp) jitPhanTichVong(s *For, env *Env, ct *jitCTVong, tham []string, args []Value) *jitDonVi {
	sig := make([]jk, len(args))
	for i, a := range args {
		sig[i] = jkCua(a)
	}
	p := &jitPT{u: &jitDonVi{coChua: true}, it: it, ghiNho: map[jitKhoa]int{}}
	h := &jitHam{fi: jitFIVong, ten: "vòng lặp", params: slices.Clone(tham), body: []Stmt{s}, sig: sig, env: env,
		cucBo: map[string]bool{}, bienK: map[string]jk{}, vaoI: map[string]int{},
		goiI: map[*Call]int{}, dungI: map[*Call]int{}, exK: map[Expr]jk{}, lapO: map[*For][3]int{},
		vong: true, coTen: map[string]string{}}
	coSan := map[string]bool{}
	for i, t := range tham {
		h.cucBo[t] = true
		h.bienK[t] = sig[i]
		coSan[t] = true
	}
	for _, t := range ct.ten {
		if ct.khai[t] {
			h.cucBo[t] = true
		}
		if ct.ghi[t] {
			h.raTen = append(h.raTen, t)
		}
	}
	var co []string
	for _, t := range h.raTen {
		if !coSan[t] {
			h.coTen[t] = "\x00đã gán " + t
			co = append(co, h.coTen[t])
		}
	}
	h.raTen = append(h.raTen, co...)
	if len(h.raTen) > jitRaToiDa {
		return nil
	}
	p.u.hams = append(p.u.hams, h)
	u := p.hoanTat()
	if u == nil {
		return nil
	}
	for _, t := range h.raTen {
		if _, la := h.o[t]; !la {
			return nil
		}
		if t[0] != 0 && !laTho(h.bienK[t]) {
			return nil // biến được gán là danh sách, mảng: để bộ thông dịch lo
		}
	}
	u.soRa = len(h.raTen)
	return u
}
