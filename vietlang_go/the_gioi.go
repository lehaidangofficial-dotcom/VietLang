package main

// Giai đoạn 6: luồng riêng chạy song song thật trên nhiều lõi CPU.
//
// Mỗi luồng riêng là một "thế giới" (theGioi): có bộ thông dịch, khóa và bản sao
// biến toàn cục của riêng nó. Hai thế giới không bao giờ dùng chung một giá trị
// thay đổi được (danh sách, từ điển, đối tượng...), nên chạy song song mà không
// cần khóa toàn cục và không thể hỏng dữ liệu, giống quy tắc Send của Rust:
//   - khi tạo luồng riêng: hàm, đối số và biến toàn cục được chép sang;
//   - khi luồng riêng trả kết quả hoặc gửi qua kênh: giá trị được chép ra;
//   - thứ dùng chung được giữa các luồng: kênh, khóa, số_chung, dữ_liệu_chung,
//     hàm có sẵn, lớp / kiểu (không đổi sau khi khai báo), thư viện C.
// Hàm, lớp, kiểu tạo bên trong luồng riêng không gửi ra ngoài được (báo lỗi rõ).

import (
	"fmt"
	"math/big"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

type theGioi struct {
	khoa       sync.Mutex
	coLuong    int32         // 1: thế giới này đã tạo luồng thường (cần nhường lượt)
	envMap     map[*Env]*Env // môi trường của hàm nơi khác -> bản sao trong thế giới này
	ffiDangGoi int32
	ffiLoiCho  []ffiLoiGoiLai
	goiLaiRanh []*Interp
}

// envHam: môi trường để chạy hàm f trong thế giới của it.
func (it *Interp) envHam(f *Func) *Env {
	if f.tg == it.tg {
		return f.env
	}
	return it.dichEnv(f.env, f.name)
}

// dichEnv: bản sao trong thế giới của it của môi trường e (thuộc thế giới khác).
func (it *Interp) dichEnv(e *Env, ten string) *Env {
	if it.tg != nil {
		if d, ok := it.tg.envMap[e]; ok {
			return d
		}
	}
	panic(it.errf(it.callLine, "Hàm '%s' dùng biến của luồng khác chưa được chép sang luồng này "+
		"(qua kênh chỉ gửi được hàm khai báo ở cấp ngoài cùng)", ten))
}

// ---------------------------------------------------------------- Giá trị không mang sang được
// Biến toàn cục giữ giá trị không chép được (luồng, kết nối mạng...) vẫn có trong
// luồng riêng nhưng thành giá trị này; dùng tới sẽ báo lỗi rõ ràng.
type khongMangDuoc struct{ loai string }

func (k *khongMangDuoc) extType() string {
	return k.loai + " (không mang sang luồng riêng được)"
}
func (k *khongMangDuoc) extStr(it *Interp) string {
	return "<" + k.loai + " của luồng khác: không dùng được trong luồng riêng>"
}

// ---------------------------------------------------------------- Bộ chép
type boChep struct {
	it      *Interp  // bộ thông dịch nguồn (đang chạy việc chép)
	nguon   *theGioi // thế giới nguồn
	dich    *Interp  // vào: bộ thông dịch của thế giới mới
	vao     bool     // true: chép vào thế giới mới; false: chép ra (kết quả, kênh)
	choPhep *theGioi // chép ra: ngoài chương trình chính, còn được giữ hàm / lớp của thế giới này
	memo    map[interface{}]Value
	envMemo map[*Env]*Env
	moiTr   int // > 0: đang chép nội dung môi trường (giá trị không chép được -> khongMangDuoc)
}

func (c *boChep) loi(format string, a ...interface{}) {
	panic(c.it.errf(c.it.callLine, format, a...))
}

// duocGiu: hàm / kiểu thuộc thế giới tg có được giữ nguyên (dùng chung) khi chép không.
func (c *boChep) duocGiu(tg *theGioi) bool {
	if c.vao {
		return true
	}
	return tg == nil || tg == c.choPhep
}

func (c *boChep) chep(v Value) Value {
	switch x := v.(type) {
	case nil, bool, int64, float64, string, *big.Int, *Builtin:
		return v
	case *List:
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &List{}
		n.datKieu(x.kieuPT())
		c.memo[x] = n
		if p := x.phu; p != nil && p.loai != lkChung {
			// danh sách lưu thẳng số: chép dãy số, không đổi danh sách gốc
			n.batDauGon(p.loai)
			n.phu.so, n.phu.thuc = banChep(p.so), banChep(p.thuc)
			return n
		}
		n.vals = make([]Value, len(x.vals))
		for i, e := range x.vals {
			n.vals[i] = c.chep(e)
		}
		return n
	case *Dict:
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := newDict()
		c.memo[x] = n
		for i, k := range x.keys {
			n.set(c.chep(k), c.chep(x.vals[i]))
		}
		return n
	case *Object:
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &Object{cls: c.lop(x.cls), hinh: x.hinh, o: make([]Value, len(x.o))}
		c.memo[x] = n
		for i, e := range x.o {
			n.o[i] = c.chep(e)
		}
		return n
	case *Func:
		return c.ham(x)
	case *Bound:
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &Bound{fn: c.ham(x.fn), owner: c.lop(x.owner)}
		c.memo[x] = n
		if o, ok := c.chep(x.obj).(*Object); ok {
			n.obj = o
		}
		return n
	case *Super:
		n := &Super{cls: c.lop(x.cls)}
		if o, ok := c.chep(x.obj).(*Object); ok {
			n.obj = o
		}
		return n
	case *Class:
		return c.lop(x)
	case *EnumType:
		return c.kieuLK(x)
	case *EnumVal:
		c.kieuLK(x.v.typ)
		if len(x.vals) == 0 {
			return x
		}
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &EnumVal{v: x.v, vals: make([]Value, len(x.vals))}
		c.memo[x] = n
		for i, e := range x.vals {
			n.vals[i] = c.chep(e)
		}
		return n
	case *Iface:
		return c.giaoDien(x)
	case *NumArray:
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &NumArray{kind: x.kind, b: append([]byte(nil), x.b...), i16: append([]int16(nil), x.i16...),
			i32: append([]int32(nil), x.i32...), i64: append([]int64(nil), x.i64...),
			f32: append([]float32(nil), x.f32...), f64: append([]float64(nil), x.f64...)}
		c.memo[x] = n
		return n
	case *Module:
		if !c.vao {
			return c.khongDuoc(v)
		}
		if y, ok := c.memo[x]; ok {
			return y
		}
		n := &Module{name: x.name}
		c.memo[x] = n
		n.env = c.env(x.env)
		return n
	case *Channel:
		c.it.chiaSeKenh(x)
		return x
	case *Lock, *soChung, *duLieuChung, *DLL, *CStruct, *CCallback, *khongMangDuoc:
		return v
	}
	return c.khongDuoc(v)
}

func (c *boChep) khongDuoc(v Value) Value {
	if c.moiTr > 0 {
		return &khongMangDuoc{loai(v)}
	}
	if c.vao {
		c.loi("Không mang giá trị loại %s sang luồng riêng được", loai(v))
	}
	c.loi("Không gửi giá trị loại %s ra khỏi luồng riêng được", loai(v))
	return nil
}

// envNguon: môi trường mà hàm (thuộc thế giới tg, môi trường e) dùng khi chạy ở thế giới nguồn.
func (c *boChep) envNguon(e *Env, tg *theGioi) *Env {
	if tg == c.nguon {
		return e
	}
	if c.nguon != nil {
		return c.nguon.envMap[e]
	}
	return nil
}

// ganEnv: thế giới mới có bản sao môi trường e (của hàm / thuộc tính thuộc thế giới tg).
func (c *boChep) ganEnv(e *Env, tg *theGioi) {
	if e == nil {
		return
	}
	m := c.dich.tg.envMap
	if _, ok := m[e]; ok {
		return
	}
	if src := c.envNguon(e, tg); src != nil {
		m[e] = c.env(src) // c.env tự nhớ môi trường đang chép nên không lặp vô hạn
	}
}

func (c *boChep) ham(f *Func) *Func {
	if !c.duocGiu(f.tg) {
		c.loi("Hàm '%s' tạo bên trong luồng riêng không gửi ra ngoài được (hãy khai báo nó ở cấp ngoài cùng)", f.name)
	}
	if c.vao {
		c.ganEnv(f.env, f.tg)
	}
	return f
}

func (c *boChep) lop(k *Class) *Class {
	if k == nil {
		return nil
	}
	if !c.duocGiu(k.tg) {
		c.loi("Lớp '%s' khai báo bên trong luồng riêng không gửi ra ngoài được (hãy khai báo nó ở cấp ngoài cùng)", k.name)
	}
	if !c.vao {
		return k
	}
	if _, ok := c.memo[k]; ok {
		return k
	}
	c.memo[k] = k
	c.lop(k.parent)
	for _, m := range k.methods {
		c.ham(m)
	}
	for _, f := range k.fields {
		c.ganEnv(f.env, k.tg)
	}
	for _, g := range k.ifaces {
		c.giaoDien(g)
	}
	return k
}

func (c *boChep) kieuLK(t *EnumType) *EnumType {
	if !c.duocGiu(t.tg) {
		c.loi("Kiểu '%s' khai báo bên trong luồng riêng không gửi ra ngoài được (hãy khai báo nó ở cấp ngoài cùng)", t.name)
	}
	if !c.vao {
		return t
	}
	if _, ok := c.memo[t]; ok {
		return t
	}
	c.memo[t] = t
	for _, m := range t.methods {
		c.ham(m)
	}
	for _, g := range t.ifaces {
		c.giaoDien(g)
	}
	return t
}

func (c *boChep) giaoDien(g *Iface) *Iface {
	if !c.duocGiu(g.tg) {
		c.loi("Giao diện '%s' khai báo bên trong luồng riêng không gửi ra ngoài được", g.name)
	}
	if !c.vao {
		return g
	}
	if _, ok := c.memo[g]; ok {
		return g
	}
	c.memo[g] = g
	for _, m := range g.defaults {
		c.ham(m)
	}
	for _, p := range g.parents {
		c.giaoDien(p)
	}
	return g
}

// env: bản sao của môi trường e (thuộc thế giới nguồn) cho thế giới mới.
// Môi trường gốc (hàm có sẵn, không đổi khi chạy) dùng chung.
func (c *boChep) env(e *Env) *Env {
	if e == nil {
		return nil
	}
	if e == c.it.root {
		return e
	}
	if d, ok := c.envMemo[e]; ok {
		return d
	}
	ne := &Env{consts: e.consts, tv: e.tv}
	c.envMemo[e] = ne
	ne.parent = c.env(e.parent)
	c.moiTr++
	defer func() { c.moiTr-- }()
	if x := e.ext; x != nil {
		nx := &envExt{}
		if x.dense != nil {
			nx.dense = make([]Value, len(x.dense))
			for i, v := range x.dense {
				if v == unsetV {
					nx.dense[i] = unsetV
				} else {
					nx.dense[i] = c.chep(v)
				}
			}
		}
		if x.m != nil {
			nx.m = make(map[Sym]Value, len(x.m))
			for k, v := range x.m {
				nx.m[k] = c.chep(v)
			}
		}
		ne.ext = nx
	}
	n := len(e.syms)
	if n <= envInline {
		ne.syms = ne.inlS[:n]
		ne.vals = ne.inlV[:n]
	} else {
		ne.syms = make([]Sym, n)
		ne.vals = make([]Value, n)
	}
	copy(ne.syms, e.syms)
	for i, v := range e.vals[:n] {
		ne.vals[i] = c.chep(v)
	}
	return ne
}

// ---------------------------------------------------------------- Tạo thế giới mới
// taoTheGioi: bộ thông dịch mới có bản sao biến toàn cục và mô đun của it.
func (it *Interp) taoTheGioi() (*Interp, *boChep) {
	w := &Interp{
		root: it.root, baseDir: it.baseDir, curMod: it.curMod, argv: it.argv, vfs: it.vfs,
		astack: make([]Value, 4096), tg: &theGioi{envMap: map[*Env]*Env{}},
	}
	c := &boChep{it: it, nguon: it.tg, dich: w, vao: true, memo: map[interface{}]Value{}, envMemo: map[*Env]*Env{}}
	w.globals = c.env(it.globals)
	w.modules = make(map[string]*Module, len(it.modules))
	c.moiTr++
	for k, m := range it.modules {
		if nm, ok := c.chep(m).(*Module); ok {
			w.modules[k] = nm
		}
	}
	c.moiTr--
	// môi trường toàn cục / mô đun của nguồn: hàm của nguồn chạy trong luồng riêng dùng bản sao
	for src, dst := range c.envMemo {
		if _, ok := w.tg.envMap[src]; !ok {
			w.tg.envMap[src] = dst
		}
	}
	if it.tg != nil {
		// hàm của thế giới cha (chương trình chính) mà nguồn đang dùng qua bản dịch
		for goc, banNguon := range it.tg.envMap {
			if d, ok := c.envMemo[banNguon]; ok {
				if _, co := w.tg.envMap[goc]; !co {
					w.tg.envMap[goc] = d
				}
			}
		}
	}
	return w, c
}

// chepRa: chép giá trị v (của thế giới của it) ra ngoài; choPhep: thế giới nhận
// (được giữ hàm / lớp của nó), nil nếu không biết (kênh) hoặc là chương trình chính.
func (it *Interp) chepRa(v Value, choPhep *theGioi) Value {
	switch v.(type) {
	case nil, bool, int64, float64, string, *big.Int:
		return v
	}
	c := &boChep{it: it, nguon: it.tg, choPhep: choPhep, memo: map[interface{}]Value{}}
	return c.chep(v)
}

func laHamGoiDuoc(f Value) bool {
	switch f.(type) {
	case *Func, *Bound, *Builtin, *Class:
		return true
	}
	return false
}

// chayTrongTheGioi: chạy f(args) trong thế giới w (đã giữ khóa của w), chép kết quả ra cho cha.
// Trả về kết quả, hoặc lỗi.
func chayTrongTheGioi(w *Interp, f Value, args []Value, line int, cha *theGioi) (kq Value, verr *VietError, msg string) {
	defer func() {
		if r := recover(); r != nil {
			switch x := r.(type) {
			case *VietError:
				verr = x
			case exitSignal:
				flushOut()
				osExit(x.code)
			case *propSignal:
				msg = "dấu ? dùng ngoài hàm"
			default:
				msg = fmt.Sprint(r)
			}
		}
	}()
	r := w.call(f, args, line)
	w.callLine = line
	return w.chepRa(r, cha), nil, ""
}

// spawnRieng: luồng_riêng(hàm, đối số...): chạy song song thật trong thế giới riêng.
func (it *Interp) spawnRieng(f Value, args []Value) *Thread {
	if !laHamGoiDuoc(f) {
		it.bfail("'luồng_riêng' cần một hàm, nhưng gặp %s", loai(f))
	}
	w, c := it.taoTheGioi()
	fc := c.chep(f)
	ac := make([]Value, len(args))
	for i, a := range args {
		ac[i] = c.chep(a)
	}
	t := &Thread{id: atomic.AddInt64(&threadSeq, 1), done: make(chan struct{}), rieng: true}
	atomic.AddInt32(&liveThreads, 1)
	line := it.callLine
	cha := it.tg
	theGioiSong.Store(w, struct{}{})
	batDauSongSong()
	go func() {
		w.tg.khoa.Lock()
		defer func() {
			xongSongSong()
			theGioiSong.Delete(w)
			atomic.AddInt32(&liveThreads, -1)
			close(t.done)
			w.tg.khoa.Unlock()
		}()
		t.result, t.err, t.errMsg = chayTrongTheGioi(w, fc, ac, line, cha)
	}()
	return t
}

// songSong: song_song(hàm, danh_sách[, số_luồng]): gọi hàm với từng phần tử trên
// nhiều lõi CPU cùng lúc, trả danh sách kết quả đúng thứ tự.
func (it *Interp) songSong(f Value, ds *List, soLuong int) *List {
	if !laHamGoiDuoc(f) {
		it.bfail("'song_song' cần một hàm, nhưng gặp %s", loai(f))
	}
	n := len(ds.ds())
	out := &List{vals: make([]Value, n)}
	if n == 0 {
		return out
	}
	if soLuong <= 0 {
		soLuong = runtime.NumCPU()
	}
	if soLuong > n {
		soLuong = n
	}
	// Chia phần tử xoay vòng cho các luồng; mỗi phần tử được chép một lần vào đúng
	// thế giới sẽ xử lý nó.
	type tho struct {
		w     *Interp
		f     Value
		viTri []int
		phan  []Value
	}
	thos := make([]*tho, soLuong)
	for k := range thos {
		w, c := it.taoTheGioi()
		th := &tho{w: w, f: c.chep(f)}
		for i := k; i < n; i += soLuong {
			th.viTri = append(th.viTri, i)
			th.phan = append(th.phan, c.chep(ds.ds()[i]))
		}
		thos[k] = th
	}
	atomic.AddInt32(&liveThreads, int32(soLuong))
	line := it.callLine
	cha := it.tg
	var loiMu sync.Mutex
	loiViTri := -1
	var loiV *VietError
	loiMsg := ""
	var wg sync.WaitGroup
	batDauSongSong()
	defer xongSongSong()
	for _, th := range thos {
		wg.Add(1)
		theGioiSong.Store(th.w, struct{}{})
		go func(th *tho) {
			th.w.tg.khoa.Lock()
			defer func() {
				theGioiSong.Delete(th.w)
				atomic.AddInt32(&liveThreads, -1)
				th.w.tg.khoa.Unlock()
				wg.Done()
			}()
			for j, i := range th.viTri {
				if atomic.LoadInt32(&th.w.stop) != 0 {
					return
				}
				kq, verr, msg := chayTrongTheGioi(th.w, th.f, []Value{th.phan[j]}, line, cha)
				th.phan[j] = nil
				if verr != nil || msg != "" {
					loiMu.Lock()
					if loiViTri < 0 { // lỗi đầu tiên; các luồng khác sau đó chỉ bị dừng
						loiViTri, loiV, loiMsg = i, verr, msg
						for _, k := range thos {
							atomic.StoreInt32(&k.w.stop, 1)
						}
					}
					loiMu.Unlock()
					return
				}
				out.ds()[i] = kq
			}
		}(th)
	}
	xong := make(chan struct{})
	go func() { wg.Wait(); close(xong) }()
	it.unblocked(func() {
		for {
			select {
			case <-xong:
				return
			case <-time.After(50 * time.Millisecond):
				if it.stopped() {
					for _, k := range thos {
						atomic.StoreInt32(&k.w.stop, 1)
					}
				}
			}
		}
	})
	if loiViTri >= 0 {
		if loiV != nil {
			if loiV.Msg == "Chương trình bị dừng bởi người dùng" && it.stopped() {
				it.bfail("Chương trình bị dừng bởi người dùng")
			}
			it.bfail("Lỗi trong song_song (phần tử thứ %d): %s", loiViTri, loiV.Error())
		}
		it.bfail("Lỗi trong song_song (phần tử thứ %d): %s", loiViTri, loiMsg)
	}
	if it.stopped() {
		it.bfail("Chương trình bị dừng bởi người dùng")
	}
	return out
}

// Khi có luồng riêng chạy, bộ dọn rác chạy thưa hơn (GOGC 400 thay vì 100): các luồng
// tạo nhiều giá trị ngắn hạn, dọn rác dày làm các lõi phải chờ nhau. Đo trên 4 lõi:
// song_song nhanh hơn tuần tự 2,6 lần với mức mặc định, 3,3 đến 4 lần với 400. Hết luồng
// riêng thì trả lại như cũ. Người dùng tự đặt biến môi trường GOGC thì không đổi.
var gcSS struct {
	mu  sync.Mutex
	dem int
	cu  int
	doi bool
}

func batDauSongSong() {
	gcSS.mu.Lock()
	if gcSS.dem == 0 && os.Getenv("GOGC") == "" {
		gcSS.cu = debug.SetGCPercent(400)
		gcSS.doi = true
	}
	gcSS.dem++
	gcSS.mu.Unlock()
}

func xongSongSong() {
	gcSS.mu.Lock()
	gcSS.dem--
	if gcSS.dem == 0 && gcSS.doi {
		debug.SetGCPercent(gcSS.cu)
		gcSS.doi = false
	}
	gcSS.mu.Unlock()
}

// theGioiSong: các bộ thông dịch luồng riêng đang chạy (để dừng cả khi bấm Ctrl+C).
var theGioiSong sync.Map

func dungMoiTheGioi() {
	theGioiSong.Range(func(k, _ interface{}) bool {
		atomic.StoreInt32(&k.(*Interp).stop, 1)
		return true
	})
}

// ---------------------------------------------------------------- Kênh dùng giữa các thế giới
// chiaSeKenh: kênh được mang sang thế giới khác; từ nay mọi giá trị gửi qua đều được chép.
// Gọi khi đang giữ khóa của thế giới nguồn (chưa thế giới nào khác có kênh này).
func (it *Interp) chiaSeKenh(ch *Channel) {
	if atomic.LoadInt32(&ch.chung) != 0 {
		return
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if atomic.LoadInt32(&ch.chung) != 0 {
		return
	}
	// chép lại các giá trị đã nằm sẵn trong kênh (kênh đã đóng thì không gửi lại được)
	if atomic.LoadInt32(&ch.closed) != 0 {
		atomic.StoreInt32(&ch.chung, 1)
		return
	}
	var cu []Value
	for len(ch.ch) > 0 {
		cu = append(cu, <-ch.ch)
	}
	for _, v := range cu {
		ch.ch <- it.chepRa(v, nil)
	}
	atomic.StoreInt32(&ch.chung, 1)
}

// ---------------------------------------------------------------- số_chung
// Số nguyên dùng chung giữa các luồng, đổi giá trị nguyên tử (như AtomicI64 của Rust).
type soChung struct{ v int64 }

func (s *soChung) extType() string { return "số_chung" }
func (s *soChung) extStr(it *Interp) string {
	return fmt.Sprintf("<số_chung %d>", atomic.LoadInt64(&s.v))
}

func (s *soChung) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	switch stripDiacritics(name) {
	case "lay", "gia_tri":
		return &Builtin{name: name, lo: 0, hi: 0, fn: func(it *Interp, a []Value) Value {
			return atomic.LoadInt64(&s.v)
		}}, true
	case "dat":
		return &Builtin{name: name, lo: 1, hi: 1, fn: func(it *Interp, a []Value) Value {
			atomic.StoreInt64(&s.v, int64(it.needInt(a[0], "số_chung.đặt")))
			return nil
		}}, true
	case "cong":
		return &Builtin{name: name, lo: 0, hi: 1, fn: func(it *Interp, a []Value) Value {
			d := int64(1)
			if len(a) > 0 {
				d = int64(it.needInt(a[0], "số_chung.cộng"))
			}
			return atomic.AddInt64(&s.v, d)
		}}, true
	case "doi_neu", "so_sanh_doi":
		return &Builtin{name: name, lo: 2, hi: 2, fn: func(it *Interp, a []Value) Value {
			return atomic.CompareAndSwapInt64(&s.v, int64(it.needInt(a[0], "số_chung.đổi_nếu")), int64(it.needInt(a[1], "số_chung.đổi_nếu")))
		}}, true
	}
	it.fail(line, "số_chung không có thuộc tính '%s' (có: lấy, đặt, cộng, đổi_nếu)", name)
	return nil, false
}

// ---------------------------------------------------------------- dữ_liệu_chung
// Một giá trị dùng chung giữa các luồng, có khóa (như Arc<Mutex<T>> của Rust).
// Mỗi lần đọc / sửa đều làm trên bản sao, nên không luồng nào giữ được tham chiếu
// tới dữ liệu chung sau khi nhả khóa.
type duLieuChung struct {
	mu  sync.Mutex
	v   Value
	chu atomic.Pointer[Interp] // bộ thông dịch đang giữ khóa (để báo lỗi gọi lồng thay vì treo)
}

func (d *duLieuChung) extType() string          { return "dữ_liệu_chung" }
func (d *duLieuChung) extStr(it *Interp) string { return "<dữ_liệu_chung>" }

func (d *duLieuChung) giu(it *Interp, ten string) {
	if d.chu.Load() == it {
		it.bfail("'%s': đang sửa dữ_liệu_chung này rồi (gọi lồng sẽ chờ mãi)", ten)
	}
	if !d.mu.TryLock() {
		it.unblocked(func() { d.mu.Lock() })
	}
	d.chu.Store(it)
}

func (d *duLieuChung) nha() {
	d.chu.Store(nil)
	d.mu.Unlock()
}

// lay: bản sao giá trị đang giữ, cho thế giới của it.
func (d *duLieuChung) lay(it *Interp) Value {
	c := &boChep{it: it, nguon: nil, choPhep: it.tg, memo: map[interface{}]Value{}}
	return c.chep(d.v)
}

func (d *duLieuChung) extGetAttr(it *Interp, name string, line int) (Value, bool) {
	switch stripDiacritics(name) {
	case "doc", "lay":
		return &Builtin{name: name, lo: 0, hi: 0, fn: func(it *Interp, a []Value) Value {
			d.giu(it, "dữ_liệu_chung.đọc")
			defer d.nha()
			return d.lay(it)
		}}, true
	case "ghi", "dat":
		return &Builtin{name: name, lo: 1, hi: 1, fn: func(it *Interp, a []Value) Value {
			v := it.chepRa(a[0], nil)
			d.giu(it, "dữ_liệu_chung.ghi")
			d.v = v
			d.nha()
			return nil
		}}, true
	case "sua":
		return &Builtin{name: name, lo: 1, hi: 1, fn: func(it *Interp, a []Value) Value {
			f := a[0]
			if !laHamGoiDuoc(f) {
				it.bfail("'dữ_liệu_chung.sửa' cần một hàm, nhưng gặp %s", loai(f))
			}
			d.giu(it, "dữ_liệu_chung.sửa")
			defer d.nha()
			line := it.callLine
			moi := it.call(f, []Value{d.lay(it)}, line)
			d.v = it.chepRa(moi, nil)
			return moi
		}}, true
	}
	it.fail(line, "dữ_liệu_chung không có thuộc tính '%s' (có: đọc, ghi, sửa)", name)
	return nil, false
}

// ---------------------------------------------------------------- Đăng ký hàm có sẵn
func init() { extInstallers = append(extInstallers, installTheGioi) }

func installTheGioi(it *Interp, reg regFn) {
	reg("luồng_riêng", 1, -1, func(it *Interp, a []Value) Value {
		return it.spawnRieng(a[0], append([]Value(nil), a[1:]...))
	})
	// song_song(danh_sách, hàm[, số_luồng]) giống ánh_xạ; viết song_song(hàm, danh_sách) cũng được.
	reg("song_song", 2, 3, func(it *Interp, a []Value) Value {
		f, x := a[1], a[0]
		if _, ok := a[0].(*List); !ok {
			f, x = a[0], a[1]
		}
		ds, ok := x.(*List)
		if !ok {
			it.bfail("'song_song' cần một danh sách và một hàm, nhưng gặp %s và %s", loai(a[0]), loai(a[1]))
		}
		n := 0
		if len(a) > 2 && a[2] != nil {
			n = it.needInt(a[2], "song_song")
			if n < 1 {
				it.bfail("'song_song': số luồng phải từ 1 trở lên")
			}
		}
		return it.songSong(f, ds, n)
	})
	reg("số_chung", 0, 1, func(it *Interp, a []Value) Value {
		s := &soChung{}
		if len(a) > 0 && a[0] != nil {
			s.v = int64(it.needInt(a[0], "số_chung"))
		}
		return s
	})
	reg("dữ_liệu_chung", 1, 1, func(it *Interp, a []Value) Value {
		return &duLieuChung{v: it.chepRa(a[0], nil)}
	})
}
