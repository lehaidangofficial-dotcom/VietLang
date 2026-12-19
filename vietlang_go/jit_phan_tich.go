package main

// Giai đoạn 7: dịch hàm tính toán ra mã máy lúc chạy (JIT).
//
// File này (dùng cho mọi máy) phân tích một hàm VietLang xem có dịch được không và suy
// ra kiểu của mọi biến, mọi biểu thức. Phần sinh mã máy nằm ở jit_x64.go.
//
// Hàm dịch được khi nó chỉ làm việc với số nguyên, số thực, logic: biến cục bộ, phép
// tính, so sánh, nếu / khi / lặp từ … đến, gọi hàm dịch được khác (kể cả đệ quy), đọc
// biến số ở ngoài. Từ giai đoạn 9, hàm còn được đọc / ghi phần tử mảng_số, đọc phần tử
// danh sách số, gọi độ_dài, căn, tuyệt_đối.
//
// Ngoài việc ghi vào mảng_số, hàm như vậy không có tác dụng phụ, nên khi mã máy gặp
// trường hợp hiếm (tràn số nguyên 64 bit, chia cho 0, chia không hết, chỉ số ngoài phạm
// vi, đệ quy quá sâu...) thì bỏ kết quả, trả các phần tử mảng đã ghi về như cũ (xem
// jit_chay.go) và chạy lại cả lần gọi bằng bộ thông dịch: kết quả, lỗi, thông báo luôn
// giống hệt khi không dịch.

type jk uint8 // kiểu của giá trị trong mã máy

const (
	jkChua   jk = iota // chưa biết
	jkNguyen           // int64
	jkThuc             // float64
	jkLogic            // bool (0 / 1)
	jkRong             // hàm không trả về gì

	// Giai đoạn 9: giá trị là con trỏ tới mảng_số (theo kiểu phần tử) hoặc danh sách.
	jkMangByte // mảng_số byte
	jkMang16   // mảng_số nguyên16
	jkMang32   // mảng_số nguyên32
	jkMang64   // mảng_số nguyên64
	jkMangT32  // mảng_số thực32
	jkMangT64  // mảng_số thực64
	jkDSNguyen // danh sách mà phần tử đầu là số nguyên (đọc phần tử nào khác kiểu thì chạy lại)
	jkDSThuc   // danh sách mà phần tử đầu là số thực

	// Giai đoạn 13: danh sách lưu thẳng số (List.phu.so / List.phu.thuc). Mã máy đọc,
	// ghi, thêm phần tử thẳng vào dãy số.
	jkGonNguyen // danh sách chỉ gồm số nguyên (cả danh sách rỗng: đổi sang dạng này lúc vào)
	jkGonThuc   // danh sách chỉ gồm số thực
)

func jkCua(v Value) jk {
	switch x := v.(type) {
	case int64:
		return jkNguyen
	case float64:
		return jkThuc
	case bool:
		return jkLogic
	case *NumArray:
		return jkMangByte + jk(x.kind)
	case *List:
		kieu := x.kieuPT()
		switch x.loai() {
		case lkNguyen:
			if kieuKhaiBaoHop(kieu, jkNguyen) {
				return jkGonNguyen
			}
			return jkChua
		case lkThuc:
			if kieuKhaiBaoHop(kieu, jkThuc) {
				return jkGonThuc
			}
			return jkChua
		}
		if len(x.vals) == 0 {
			if kieuKhaiBaoHop(kieu, jkNguyen) {
				return jkGonNguyen // lúc vào mã máy đổi sang dạng lưu thẳng số nguyên
			}
			return jkDSNguyen
		}
		switch x.vals[0].(type) {
		case int64:
			return jkDSNguyen
		case float64:
			return jkDSThuc
		}
	}
	return jkChua
}

// laMang: mảng_số (đọc và ghi được). laDS: danh sách (chỉ đọc). laTho: giá trị đơn.
func laMang(k jk) bool { return k >= jkMangByte && k <= jkMangT64 }
func laDS(k jk) bool   { return k == jkDSNguyen || k == jkDSThuc }
func laGon(k jk) bool  { return k == jkGonNguyen || k == jkGonThuc }
func laChua(k jk) bool { return laMang(k) || laDS(k) || laGon(k) }
func laTho(k jk) bool  { return k == jkNguyen || k == jkThuc || k == jkLogic }

// kieuPhanTu: kiểu của một phần tử đọc ra từ mảng / danh sách kiểu k.
func kieuPhanTu(k jk) jk {
	switch k {
	case jkMangT32, jkMangT64, jkDSThuc, jkGonThuc:
		return jkThuc
	}
	return jkNguyen
}

// jitDonVi: một hàm gốc với một bộ kiểu tham số, cùng mọi hàm nó gọi.
type jitDonVi struct {
	hams   []*jitHam
	vao    []jitVao  // giá trị số đọc từ ngoài, nạp lúc bắt đầu chạy
	goi    []jitGoi  // cách tìm lại hàm thứ k (k >= 1) lúc bắt đầu chạy
	dung   []jitDung // hàm có sẵn được gọi (độ_dài, căn...), kiểm tra lại lúc chạy
	ma     *jitMa    // mã máy (nil: không dịch được trên máy này)
	soLan  int32     // số lần chạy
	soBo   int32     // số lần phải chạy lại bằng bộ thông dịch
	chet   int32     // 1: thôi dùng mã máy (phải chạy lại quá nhiều)
	ketQua jk

	coChua bool // có đụng tới mảng / danh sách: không nhả khóa cho luồng khác khi chạy
	coGhi  bool // có ghi vào mảng_số: phải trả lại như cũ khi chạy lại bằng bộ thông dịch
	coThem bool // có thêm phần tử vào danh sách: phải trả độ dài về như cũ khi chạy lại
	soRa   int  // vòng lặp dịch riêng (jit_vong.go): số biến phải ghi lại khi chạy xong
	ghi    jitCachGhi
}

// jitDung: lời gọi hàm có sẵn trong mã đã dịch. Lúc chạy, tên 'sym' tìm trong môi
// trường của hàm thứ 'tu' phải ra đúng hàm có sẵn 'b' (tên có thể đã bị gán lại).
type jitDung struct {
	tu  int
	sym Sym
	b   *Builtin
}

// các hàm có sẵn mà mã máy làm thay được
const (
	jdDoDai = iota
	jdCan
	jdTuyetDoi
	jdThem
)

var jitHamCoSan = map[string]int{"độ_dài": jdDoDai, "căn": jdCan, "tuyệt_đối": jdTuyetDoi, "thêm": jdThem}

// jitSoDoiSo: số đối số của hàm có sẵn mà mã máy làm thay.
var jitSoDoiSo = [...]int{jdDoDai: 1, jdCan: 1, jdTuyetDoi: 1, jdThem: 2}

type jitVao struct {
	ham int
	sym Sym
	k   jk
}

// jitGoi: một chỗ gọi hàm trong mã đã dịch. Lúc chạy, tên 'sym' tìm trong môi trường
// của hàm thứ 'tu' phải ra đúng hàm thứ 'k' (cùng thân hàm, cùng môi trường).
type jitGoi struct {
	tu  int
	sym Sym
	k   int
}

type jitHam struct {
	fi     *FnInfo
	ten    string
	params []string
	body   []Stmt
	sig    []jk
	ret    jk
	env    *Env // môi trường ngoài của hàm (lúc phân tích)

	cucBo map[string]bool // tên khai báo trong hàm (tham số, đặt, biến lặp)
	bienK map[string]jk
	o     map[string]int  // số thứ tự ô nhớ của biến cục bộ (tham số: 0..n-1)
	vaoI  map[string]int  // tên ở ngoài -> chỉ số trong jitDonVi.vao
	goiI  map[*Call]int   // lời gọi -> chỉ số hàm trong đơn vị
	dungI map[*Call]int   // lời gọi hàm có sẵn -> loại (jdDoDai...)
	exK   map[Expr]jk     // kiểu của từng biểu thức
	lapO  map[*For][3]int // ô nhớ ẩn của vòng lặp từ...đến: đếm, cận, bước
	soO   int

	vong  bool     // thân là một vòng lặp dịch riêng (jit_vong.go): không có 'trả về'
	raTen []string // vòng lặp dịch riêng: biến ghi lại vào môi trường khi chạy xong
	ra    []int    // ô nhớ của các biến đó
	// biến khai báo trong vòng lặp dịch riêng mà lúc vào chưa có: tên ô cờ "đã gán"
	// (chạy xong cờ = 0 thì không tạo biến, như bộ thông dịch)
	coTen map[string]string
}

type jitPT struct {
	u      *jitDonVi
	it     *Interp
	ghiNho map[jitKhoa]int
	doi    bool // có kiểu nào vừa thay đổi
	chat   bool // lượt kiểm tra cuối: chưa biết = không dịch được
	hong   bool
}

type jitKhoa struct {
	fi  *FnInfo
	sig string
	env *Env
}

func sigChuoi(s []jk) string {
	b := make([]byte, len(s))
	for i, k := range s {
		b[i] = byte('0' + k)
	}
	return string(b)
}

// jitCauTruc: kiểm tra phần không phụ thuộc kiểu (chỉ làm một lần cho mỗi hàm).
// Hàm phải có vòng lặp hoặc gọi hàm khác thì dịch mới đáng.
func jitCauTruc(fi *FnInfo, body []Stmt) bool {
	if fi.hasProp || fi.tparams != nil {
		return false
	}
	ok, dang := true, false
	if !duyetCay(body, func(n interface{}) {
		switch x := n.(type) {
		case *Let:
			if x.hang || x.val == nil {
				ok = false
			}
		case *While, *For:
			dang = true
		case *Call:
			dang = true
		case *Lambda, *FuncDef, *ClassDef, *EnumDef, *IfaceDef, *Import, *Try, *ForEach,
			*Switch, *Match, *Dot, *ListLit, *DictLit, *Slice, *Coalesce, *Propagate, *TestDef:
			ok = false
		}
	}) {
		return false
	}
	return ok && dang
}

// jitPhanTich: phân tích hàm gốc f với các đối số args; trả về đơn vị (chưa sinh mã) hoặc nil.
func (it *Interp) jitPhanTich(f *Func, base *Env, args []Value) *jitDonVi {
	sig := make([]jk, len(args))
	for i, a := range args {
		if sig[i] = jkCua(a); sig[i] == jkChua {
			return nil
		}
	}
	p := &jitPT{u: &jitDonVi{}, it: it, ghiNho: map[jitKhoa]int{}}
	p.themHam(f.info, f.name, f.params, f.body, sig, base)
	if p.hong {
		return nil
	}
	return p.hoanTat()
}

// hoanTat: suy kiểu cho tới khi không còn gì thay đổi, kiểm tra lần cuối, đặt ô nhớ.
func (p *jitPT) hoanTat() *jitDonVi {
	for vong := 0; vong < 30; vong++ {
		p.doi = false
		for i := 0; i < len(p.u.hams) && !p.hong; i++ {
			p.luot(p.u.hams[i])
		}
		if p.hong {
			return nil
		}
		if !p.doi {
			break
		}
	}
	if p.doi {
		return nil
	}
	p.chat = true
	for i := 0; i < len(p.u.hams) && !p.hong; i++ {
		h := p.u.hams[i]
		p.luot(h)
		if !p.hong && !p.ganChac(h) {
			p.hong = true
		}
	}
	if p.hong || p.doi || len(p.u.vao) > 200 || len(p.u.hams[0].params) > 30 {
		return nil
	}
	for _, h := range p.u.hams {
		if h.ret == jkChua {
			return nil
		}
		// hàm khai báo kiểu trả về: kết quả phải luôn khớp kiểu (nếu chạy hết thân hàm
		// mà không 'trả về' thì mã máy bỏ kết quả, bộ thông dịch chạy lại và báo lỗi)
		if h.fi.ret != nil && (h.ret == jkRong || !kieuKhaiBaoHop(h.fi.ret, h.ret)) {
			return nil
		}
		p.xepO(h)
	}
	p.u.ketQua = p.u.hams[0].ret
	return p.u
}

func (p *jitPT) themHam(fi *FnInfo, ten string, params []string, body []Stmt, sig []jk, env *Env) int {
	k := jitKhoa{fi, sigChuoi(sig), env}
	if i, ok := p.ghiNho[k]; ok {
		return i
	}
	if len(p.u.hams) >= 64 || !jitCauTrucCache(fi, body) {
		p.hong = true
		return -1
	}
	h := &jitHam{fi: fi, ten: ten, params: params, body: body, sig: sig, env: env,
		cucBo: map[string]bool{}, bienK: map[string]jk{}, vaoI: map[string]int{},
		goiI: map[*Call]int{}, dungI: map[*Call]int{}, exK: map[Expr]jk{}, lapO: map[*For][3]int{}}
	for i, pr := range params {
		h.cucBo[pr] = true
		h.bienK[pr] = sig[i]
	}
	if !duyetCay(body, func(n interface{}) {
		switch x := n.(type) {
		case *Let:
			h.cucBo[x.name] = true
		case *For:
			h.cucBo[x.v] = true
		}
	}) {
		p.hong = true
		return -1
	}
	p.u.hams = append(p.u.hams, h)
	i := len(p.u.hams) - 1
	p.ghiNho[k] = i
	return i
}

// jitCauTrucCache: như jitCauTruc nhưng hàm được gọi thì không bắt buộc có vòng lặp.
func jitCauTrucCache(fi *FnInfo, body []Stmt) bool {
	if fi.hasProp || fi.tparams != nil {
		return false
	}
	ok := true
	if !duyetCay(body, func(n interface{}) {
		switch x := n.(type) {
		case *Let:
			if x.hang || x.val == nil {
				ok = false
			}
		case *Lambda, *FuncDef, *ClassDef, *EnumDef, *IfaceDef, *Import, *Try, *ForEach,
			*Switch, *Match, *Dot, *ListLit, *DictLit, *Slice, *Coalesce, *Propagate, *TestDef:
			ok = false
		}
	}) {
		return false
	}
	return ok
}

func (p *jitPT) datBien(h *jitHam, ten string, k jk) {
	if k == jkChua || p.hong {
		return
	}
	cu := h.bienK[ten]
	if cu == jkChua {
		h.bienK[ten] = k
		p.doi = true
		return
	}
	if cu != k {
		p.hong = true // biến đổi kiểu giữa chừng: để bộ thông dịch lo
	}
}

func (p *jitPT) datVe(h *jitHam, k jk) {
	if k == jkChua || p.hong {
		return
	}
	if laChua(k) {
		p.hong = true // trả về mảng / danh sách: để bộ thông dịch lo
		return
	}
	if h.ret == jkChua {
		h.ret = k
		p.doi = true
		return
	}
	if h.ret != k {
		p.hong = true
	}
}

// kieuKhaiBaoHop: kiểu khai báo (đặt x: nguyên) có nhận giá trị kiểu k không (chắc chắn).
func kieuKhaiBaoHop(kb *Kieu, k jk) bool {
	if kb == nil {
		return true
	}
	if kb.coTV {
		return false
	}
	for _, a := range kb.alts {
		switch a.ten {
		case "bất_kỳ":
			return true
		case "số", "thực": // 'thực' nhận cả số nguyên (xem khopDon)
			if k == jkNguyen || k == jkThuc {
				return true
			}
		case "nguyên":
			if k == jkNguyen {
				return true
			}
		case "logic":
			if k == jkLogic {
				return true
			}
		}
	}
	return false
}

func (p *jitPT) luot(h *jitHam) {
	p.khoi(h, h.body, 0)
	if p.chat && !p.hong && h.ret == jkChua {
		h.ret = jkRong // không có 'trả về' nào có giá trị
	}
}

func (p *jitPT) khoi(h *jitHam, ss []Stmt, lap int) {
	for _, s := range ss {
		if p.hong {
			return
		}
		p.cau(h, s, lap)
	}
}

func (p *jitPT) cau(h *jitHam, s Stmt, lap int) {
	switch x := s.(type) {
	case *Let:
		k := p.bt(h, x.val)
		if p.chat && !kieuKhaiBaoHop(x.kieu, k) {
			p.hong = true
		}
		p.datBien(h, x.name, k)
	case *Assign:
		if ix, ok := x.target.(*Index); ok {
			p.ganPhanTu(h, x, ix)
			return
		}
		v, ok := x.target.(*Var)
		if !ok || !h.cucBo[v.name] {
			p.hong = true // gán biến ở ngoài hàm: có tác dụng phụ
			return
		}
		k := p.bt(h, x.val)
		if p.chat && (!kieuKhaiBaoHop(x.kieu, k) || x.kieuKhoa != nil) {
			p.hong = true
		}
		p.datBien(h, v.name, k)
	case *ExprStmt:
		p.btHoacRong(h, x.e)
	case *If:
		p.dieuKien(h, x.cond)
		p.khoi(h, x.body, lap)
		p.khoi(h, x.els, lap)
	case *While:
		p.dieuKien(h, x.cond)
		p.khoi(h, x.body, lap+1)
	case *For:
		for _, e := range []Expr{x.a, x.b, x.step} {
			if e == nil {
				continue
			}
			if k := p.bt(h, e); k != jkNguyen && (k != jkChua || p.chat) {
				p.hong = true
			}
		}
		p.datBien(h, x.v, jkNguyen)
		p.khoi(h, x.body, lap+1)
	case *Return:
		if h.vong {
			p.hong = true // 'trả về' trong vòng lặp dịch riêng: thoát khỏi cả hàm ngoài
			return
		}
		if x.e == nil {
			p.datVe(h, jkRong)
			return
		}
		p.datVe(h, p.bt(h, x.e))
	case *Break, *Continue:
		if lap == 0 {
			p.hong = true
		}
	default:
		p.hong = true
	}
}

func (p *jitPT) dieuKien(h *jitHam, e Expr) {
	k := p.bt(h, e)
	if (p.chat && k == jkChua) || laChua(k) {
		p.hong = true
	}
}

// ganPhanTu: a[i] = x, với a là biến mảng_số (trong hàm hoặc ở ngoài).
func (p *jitPT) ganPhanTu(h *jitHam, x *Assign, ix *Index) {
	if _, ok := ix.obj.(*Var); !ok || x.kieu != nil || x.kieuKhoa != nil {
		p.hong = true
		return
	}
	ko := p.bt(h, ix.obj)
	ki := p.bt(h, ix.idx)
	kv := p.bt(h, x.val)
	switch {
	case ko != jkChua && laGon(ko):
		// danh sách lưu thẳng số: chỉ ghi được số cùng loại (khác loại thì danh sách
		// phải đổi sang dạng chung, để bộ thông dịch lo)
		if kv != jkChua && kv != kieuPhanTu(ko) {
			p.hong = true
		}
	case ko != jkChua && !laMang(ko): // danh sách dạng chung: để bộ thông dịch lo
		p.hong = true
	case ki != jkChua && ki != jkNguyen:
		p.hong = true
	case kv != jkChua && !laTho(kv):
		p.hong = true
	case p.chat && (ko == jkChua || ki == jkChua || kv == jkChua):
		p.hong = true
	}
	p.u.coGhi = true
	p.u.coChua = true
}

// btHoacRong: biểu thức đứng riêng làm câu lệnh: cho phép gọi hàm không trả về gì.
func (p *jitPT) btHoacRong(h *jitHam, e Expr) {
	if c, ok := e.(*Call); ok {
		k := p.goiHam(h, c)
		if p.chat && k == jkChua {
			p.hong = true
		}
		return
	}
	if k := p.bt(h, e); p.chat && k == jkChua {
		p.hong = true
	}
}

func (p *jitPT) ghi(h *jitHam, e Expr, k jk) jk {
	if p.chat && k == jkChua {
		p.hong = true
	}
	h.exK[e] = k
	return k
}

func laSo(k jk) bool { return k == jkNguyen || k == jkThuc }

func (p *jitPT) bt(h *jitHam, e Expr) jk {
	if p.hong {
		return jkChua
	}
	switch x := e.(type) {
	case *Lit:
		k := jkCua(x.val)
		if k == jkChua {
			p.hong = true // chuỗi, rỗng, số nguyên lớn...
		}
		return p.ghi(h, e, k)
	case *Var:
		if h.cucBo[x.name] {
			return p.ghi(h, e, h.bienK[x.name])
		}
		return p.ghi(h, e, p.ngoai(h, x))
	case *Neg:
		k := p.bt(h, x.e)
		if k != jkChua && !laSo(k) {
			p.hong = true
		}
		return p.ghi(h, e, k)
	case *Not:
		if k := p.bt(h, x.e); k != jkChua && !laTho(k) {
			p.hong = true
		}
		return p.ghi(h, e, jkLogic)
	case *And:
		return p.ghi(h, e, p.cung(p.bt(h, x.l), p.bt(h, x.r)))
	case *Or:
		return p.ghi(h, e, p.cung(p.bt(h, x.l), p.bt(h, x.r)))
	case *Ternary:
		p.dieuKien(h, x.cond)
		return p.ghi(h, e, p.cung(p.bt(h, x.yes), p.bt(h, x.no)))
	case *Bin:
		return p.ghi(h, e, p.phepTinh(x.op, p.bt(h, x.l), p.bt(h, x.r)))
	case *Call:
		k := p.goiHam(h, x)
		if k == jkRong {
			p.hong = true // dùng kết quả của hàm không trả về gì
		}
		return p.ghi(h, e, k)
	case *Index:
		if _, ok := x.obj.(*Var); !ok {
			p.hong = true
			return jkChua
		}
		ko := p.bt(h, x.obj)
		ki := p.bt(h, x.idx)
		if (ko != jkChua && !laChua(ko)) || (ki != jkChua && ki != jkNguyen) {
			p.hong = true // chuỗi, từ điển, chỉ số không phải số nguyên...
			return jkChua
		}
		if ko == jkChua {
			return p.ghi(h, e, jkChua)
		}
		p.u.coChua = true
		return p.ghi(h, e, kieuPhanTu(ko))
	}
	p.hong = true
	return jkChua
}

func (p *jitPT) cung(a, b jk) jk {
	if laChua(a) || laChua(b) {
		p.hong = true
		return jkChua
	}
	if a == jkChua {
		return b
	}
	if b == jkChua {
		return a
	}
	if a != b || a == jkRong {
		p.hong = true
		return jkChua
	}
	return a
}

func (p *jitPT) phepTinh(op int, a, b jk) jk {
	if a == jkRong || b == jkRong || laChua(a) || laChua(b) {
		p.hong = true
		return jkChua
	}
	switch op {
	case opEq, opNe:
		if a == jkChua || b == jkChua {
			return jkLogic
		}
		if (a == jkLogic) != (b == jkLogic) {
			p.hong = true
		}
		return jkLogic
	case opLt, opGt, opLe, opGe:
		if a == jkLogic || b == jkLogic {
			p.hong = true
		}
		return jkLogic
	case opIn:
		p.hong = true
		return jkChua
	}
	if a == jkLogic || b == jkLogic {
		p.hong = true
		return jkChua
	}
	if a == jkChua || b == jkChua {
		if a == jkThuc || b == jkThuc {
			return jkThuc
		}
		return jkChua
	}
	nguyen := a == jkNguyen && b == jkNguyen
	switch op {
	case opAdd, opSub, opMul, opDiv:
		if nguyen {
			return jkNguyen
		}
		return jkThuc
	case opFloorDiv, opMod, opPow:
		if nguyen {
			return jkNguyen
		}
		p.hong = true // // và % của số thực, lũy thừa số thực: để bộ thông dịch lo
		return jkChua
	}
	p.hong = true
	return jkChua
}

// ngoai: tên không khai báo trong hàm: đọc giá trị số ở môi trường ngoài.
func (p *jitPT) ngoai(h *jitHam, x *Var) jk {
	if i, ok := h.vaoI[x.name]; ok {
		return p.u.vao[i].k
	}
	v, ok := h.env.lookup(x.sym)
	if !ok {
		p.hong = true
		return jkChua
	}
	k := jkCua(v)
	if k == jkChua {
		p.hong = true
		return jkChua
	}
	p.u.vao = append(p.u.vao, jitVao{ham: p.soHam(h), sym: x.sym, k: k})
	h.vaoI[x.name] = len(p.u.vao) - 1
	return k
}

func (p *jitPT) goiHam(h *jitHam, c *Call) jk {
	v, ok := c.f.(*Var)
	if !ok || h.cucBo[v.name] {
		p.hong = true
		return jkChua
	}
	if i, ok := h.goiI[c]; ok {
		// đã biết hàm được gọi; kiểm tra kiểu đối số vẫn như cũ
		g := p.u.hams[i]
		for j, a := range c.args {
			if k := p.bt(h, a); k != jkChua && k != g.sig[j] {
				p.hong = true
			}
		}
		return g.ret
	}
	if loai, ok := h.dungI[c]; ok {
		return p.goiCoSan(h, c, loai)
	}
	fv, ok := h.env.lookup(v.sym)
	if !ok {
		p.hong = true
		return jkChua
	}
	if b, ok := fv.(*Builtin); ok {
		loai, co := jitHamCoSan[b.name]
		if !co || len(c.args) != jitSoDoiSo[loai] {
			p.hong = true
			return jkChua
		}
		p.u.dung = append(p.u.dung, jitDung{tu: p.soHam(h), sym: v.sym, b: b})
		h.dungI[c] = loai
		p.doi = true
		return p.goiCoSan(h, c, loai)
	}
	g, ok := fv.(*Func)
	if !ok || len(g.params) != len(c.args) {
		p.hong = true
		return jkChua
	}
	sig := make([]jk, len(c.args))
	for j, a := range c.args {
		sig[j] = p.bt(h, a)
		if sig[j] == jkChua || sig[j] == jkRong {
			return jkChua // đợi lượt sau khi biết kiểu đối số
		}
	}
	if g.info.typed {
		for j, pt := range g.info.ptypes {
			if pt != nil && !kieuKhaiBaoHop(pt, sig[j]) {
				p.hong = true
				return jkChua
			}
		}
	}
	tu := p.soHam(h)
	gi := p.themHam(g.info, g.name, g.params, g.body, sig, p.it.envHam(g))
	if gi < 0 {
		return jkChua
	}
	p.u.goi = append(p.u.goi, jitGoi{tu: tu, sym: v.sym, k: gi})
	h.goiI[c] = gi
	p.doi = true
	return p.u.hams[gi].ret
}

// soHam: số thứ tự của hàm h trong đơn vị.
func (p *jitPT) soHam(h *jitHam) int {
	for i, hh := range p.u.hams {
		if hh == h {
			return i
		}
	}
	return -1
}

// goiCoSan: kiểu kết quả của lời gọi hàm có sẵn (một đối số).
func (p *jitPT) goiCoSan(h *jitHam, c *Call, loai int) jk {
	k := p.bt(h, c.args[0])
	if k == jkChua {
		return jkChua
	}
	switch loai {
	case jdDoDai:
		if !laChua(k) {
			p.hong = true // độ dài của chuỗi, từ điển: để bộ thông dịch lo
			return jkChua
		}
		p.u.coChua = true
		return jkNguyen
	case jdCan:
		if !laSo(k) {
			p.hong = true
			return jkChua
		}
		return jkThuc
	case jdTuyetDoi:
		if !laSo(k) {
			p.hong = true
			return jkChua
		}
		return k
	case jdThem:
		// thêm(ds, x): ds lưu thẳng số, x cùng loại số với phần tử
		if !laGon(k) {
			p.hong = true
			return jkChua
		}
		kv := p.bt(h, c.args[1])
		if kv == jkChua {
			return jkChua
		}
		if kv != kieuPhanTu(k) {
			p.hong = true
			return jkChua
		}
		p.u.coChua = true
		p.u.coThem = true
		return jkRong
	}
	p.hong = true
	return jkChua
}

// ganChac: mọi biến cục bộ đều được gán trước khi đọc (theo mọi đường chạy).
func (p *jitPT) ganChac(h *jitHam) bool {
	ok := true
	doc := func(e Expr, c map[string]bool) {
		duyetCay([]Stmt{&ExprStmt{e: e}}, func(n interface{}) {
			if v, la := n.(*Var); la && h.cucBo[v.name] && !c[v.name] {
				ok = false
			}
		})
	}
	chep := func(m map[string]bool) map[string]bool {
		r := make(map[string]bool, len(m))
		for k, v := range m {
			r[k] = v
		}
		return r
	}
	// khoi trả về tập biến chắc chắn đã gán sau khối, và khối có luôn nhảy ra không
	var khoi func(ss []Stmt, c map[string]bool) (map[string]bool, bool)
	khoi = func(ss []Stmt, c map[string]bool) (map[string]bool, bool) {
		for _, s := range ss {
			switch x := s.(type) {
			case *Let:
				doc(x.val, c)
				c[x.name] = true
			case *Assign:
				doc(x.val, c)
				if ix, la := x.target.(*Index); la {
					doc(ix, c)
				} else if !c[x.target.(*Var).name] {
					ok = false // gán khi biến chưa có: bộ thông dịch sẽ gán biến ở ngoài
				}
			case *ExprStmt:
				doc(x.e, c)
			case *If:
				doc(x.cond, c)
				a, ra := khoi(x.body, chep(c))
				b, rb := khoi(x.els, chep(c))
				switch {
				case ra && rb:
					return c, true
				case ra:
					c = b
				case rb:
					c = a
				default:
					n := map[string]bool{}
					for k := range a {
						if b[k] {
							n[k] = true
						}
					}
					c = n
				}
			case *While:
				doc(x.cond, c)
				khoi(x.body, chep(c))
			case *For:
				for _, e := range []Expr{x.a, x.b, x.step} {
					if e != nil {
						doc(e, c)
					}
				}
				b := chep(c)
				b[x.v] = true
				khoi(x.body, b)
			case *Return:
				if x.e != nil {
					doc(x.e, c)
				}
				return c, true
			case *Break, *Continue:
				return c, true
			}
		}
		return c, false
	}
	c := map[string]bool{}
	for _, pr := range h.params {
		c[pr] = true
	}
	khoi(h.body, c)
	return ok
}

// jitOToiDa: số ô nhớ (biến cục bộ, ô ẩn của vòng lặp) nhiều nhất của một hàm được dịch.
const jitOToiDa = 4096

// xepO: đặt ô nhớ cho biến cục bộ và ô ẩn của vòng lặp.
func (p *jitPT) xepO(h *jitHam) {
	h.o = map[string]int{}
	for i, pr := range h.params {
		h.o[pr] = i
	}
	n := len(h.params)
	ten := make([]string, 0)
	duyetCay(h.body, func(nd interface{}) {
		switch x := nd.(type) {
		case *Let:
			ten = append(ten, x.name)
		case *For:
			ten = append(ten, x.v)
			h.lapO[x] = [3]int{}
		}
	})
	for _, t := range h.coTen {
		ten = append(ten, t) // cờ "đã gán" của vòng lặp dịch riêng
	}
	for _, t := range ten {
		if _, ok := h.o[t]; !ok {
			h.o[t] = n
			n++
		}
	}
	for f := range h.lapO {
		h.lapO[f] = [3]int{n, n + 1, n + 2}
		n += 3
	}
	h.soO = n
	h.ra = h.ra[:0]
	for _, t := range h.raTen {
		h.ra = append(h.ra, h.o[t])
	}
}
