package main

// Thư viện âm thanh (giai đoạn 11): đọc, ghi file WAV và phát mẫu âm thanh.
//
// Mẫu âm thanh nằm trong mảng_số thực32 (hoặc thực64), mỗi kênh một mảng, giá trị từ -1
// đến 1. Hàm xử lý âm thanh viết bằng VietLang trên các mảng này (vòng lặp, phép tính số)
// được dịch ra mã máy (mục 13.14, 13.16) nên chạy nhanh gần bằng Rust.
//
//	đọc_wav(đường_dẫn [, "thực64"])       -> từ_điển: tần_số_mẫu, số_kênh, số_mẫu, định_dạng, kênh
//	thông_tin_wav(đường_dẫn)              -> như trên nhưng không đọc mẫu (không có "kênh")
//	ghi_wav(đường_dẫn, kênh, tần_số_mẫu [, định_dạng])
//	ghi_wav(đường_dẫn, từ_điển_của_đọc_wav [, định_dạng])
//	phát_mẫu(kênh, tần_số_mẫu)            phát ra loa, chờ phát xong (Ctrl+C dừng được)
//
// Đọc được: PCM 8, 16, 24, 32 bit, số thực 32, 64 bit, WAVE_FORMAT_EXTENSIBLE, RF64 / BW64
// (file trên 4 GB). Ghi được: nguyên8, nguyên16, nguyên24, nguyên32, thực32, thực64; file
// trên 4 GB tự ghi dạng RF64.

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

// ---------------------------------------------------------------- Định dạng mẫu
const (
	wavPCM        = 1
	wavFloat      = 3
	wavExtensible = 0xFFFE
)

// wavDinhDang: cách lưu mỗi mẫu trong file.
type wavDinhDang struct {
	ten      string // tên trong VietLang
	bit      int    // số bit của mỗi mẫu
	laSoThuc bool
}

var wavDinhDangs = []wavDinhDang{
	{"nguyên8", 8, false},
	{"nguyên16", 16, false},
	{"nguyên24", 24, false},
	{"nguyên32", 32, false},
	{"thực32", 32, true},
	{"thực64", 64, true},
}

func wavTimDinhDang(s string) (wavDinhDang, bool) {
	k := strings.ToLower(stripDiacritics(s))
	for _, d := range wavDinhDangs {
		if stripDiacritics(d.ten) == k {
			return d, true
		}
	}
	return wavDinhDang{}, false
}

func wavTenDinhDang(bit int, soThuc bool) string {
	for _, d := range wavDinhDangs {
		if d.bit == bit && d.laSoThuc == soThuc {
			return d.ten
		}
	}
	return ""
}

// ---------------------------------------------------------------- Đọc
// wavThongTin: phần đầu file WAV đã đọc xong.
type wavThongTin struct {
	tanSo   int
	soKenh  int
	dd      wavDinhDang
	soMau   int64 // số mẫu của mỗi kênh
	batDau  int64 // vị trí byte đầu của dữ liệu mẫu
	cutCuoi bool  // file bị cắt cụt: dữ liệu ít hơn khai báo
}

// wavLoi: lỗi định dạng file (thông báo bằng tiếng Việt, không có tên file).
type wavLoi string

func (e wavLoi) Error() string { return string(e) }

// wavDocDau đọc phần đầu file WAV từ r (kích thước cả file là co).
func wavDocDau(r io.ReaderAt, co int64) (*wavThongTin, error) {
	var h [12]byte
	if _, err := r.ReadAt(h[:], 0); err != nil {
		return nil, wavLoi("file quá ngắn, không phải file WAV")
	}
	kieu := string(h[0:4])
	if kieu == "RIFX" {
		return nil, wavLoi("file WAV kiểu RIFX (byte lớn trước) chưa được hỗ trợ")
	}
	if (kieu != "RIFF" && kieu != "RF64" && kieu != "BW64") || string(h[8:12]) != "WAVE" {
		return nil, wavLoi("không phải file WAV (thiếu phần đầu RIFF ... WAVE)")
	}
	rf64 := kieu != "RIFF"
	var (
		ttin     wavThongTin
		coFmt    bool
		dataCo64 int64 = -1 // kích thước data trong ds64 (RF64)
		tag      int
		khoi     int // số byte mỗi khung (mọi kênh của một thời điểm)
	)
	le := binary.LittleEndian
	pos := int64(12)
	for pos+8 <= co {
		var c [8]byte
		if _, err := r.ReadAt(c[:], pos); err != nil {
			break
		}
		ten := string(c[0:4])
		n := int64(le.Uint32(c[4:8]))
		than := pos + 8
		switch ten {
		case "ds64":
			if n < 28 {
				return nil, wavLoi("khối ds64 của file RF64 bị hỏng")
			}
			var b [28]byte
			if _, err := r.ReadAt(b[:], than); err != nil {
				return nil, wavLoi("khối ds64 của file RF64 bị hỏng")
			}
			dataCo64 = int64(le.Uint64(b[8:16]))
		case "fmt ":
			if n < 16 {
				return nil, wavLoi("khối fmt bị hỏng (ngắn hơn 16 byte)")
			}
			b := make([]byte, min(n, 64))
			if _, err := r.ReadAt(b, than); err != nil {
				return nil, wavLoi("khối fmt bị hỏng")
			}
			tag = int(le.Uint16(b[0:2]))
			ttin.soKenh = int(le.Uint16(b[2:4]))
			ttin.tanSo = int(le.Uint32(b[4:8]))
			khoi = int(le.Uint16(b[12:14]))
			bit := int(le.Uint16(b[14:16]))
			if tag == wavExtensible {
				if n < 40 {
					return nil, wavLoi("khối fmt kiểu mở rộng (EXTENSIBLE) bị hỏng")
				}
				tag = int(le.Uint16(b[24:26])) // 2 byte đầu của mã định dạng con
			}
			switch {
			case tag == wavPCM && (bit == 8 || bit == 16 || bit == 24 || bit == 32):
				ttin.dd, _ = wavTimDinhDang(wavTenDinhDang(bit, false))
			case tag == wavFloat && (bit == 32 || bit == 64):
				ttin.dd, _ = wavTimDinhDang(wavTenDinhDang(bit, true))
			case tag == wavPCM || tag == wavFloat:
				return nil, wavLoi(fmt.Sprintf("số bit mỗi mẫu %d chưa được hỗ trợ", bit))
			default:
				return nil, wavLoi(fmt.Sprintf("định dạng nén mã %d chưa được hỗ trợ (chỉ đọc được PCM và số thực)", tag))
			}
			if ttin.soKenh < 1 {
				return nil, wavLoi("số kênh trong file bằng 0")
			}
			if ttin.tanSo < 1 {
				return nil, wavLoi("tần số mẫu trong file bằng 0")
			}
			if khoi != ttin.soKenh*bit/8 {
				return nil, wavLoi("khối fmt có số byte mỗi khung không khớp số kênh và số bit")
			}
			coFmt = true
		case "data":
			if !coFmt {
				return nil, wavLoi("khối data nằm trước khối fmt")
			}
			if rf64 && n == 0xFFFFFFFF && dataCo64 >= 0 {
				n = dataCo64
			}
			conLai := co - than
			if n > conLai {
				n = conLai
				ttin.cutCuoi = true
			}
			ttin.batDau = than
			ttin.soMau = n / int64(khoi)
			return &ttin, nil
		}
		if rf64 && n == 0xFFFFFFFF {
			return nil, wavLoi("file RF64 có khối " + strings.TrimSpace(ten) + " không rõ kích thước")
		}
		pos = than + n + n&1 // khối lẻ byte có thêm một byte đệm
	}
	if !coFmt {
		return nil, wavLoi("không tìm thấy khối fmt")
	}
	return nil, wavLoi("không tìm thấy khối data (dữ liệu âm thanh)")
}

// wavGiaiMa đổi dữ liệu mẫu (xen kẽ các kênh) thành từng kênh, giá trị -1 đến 1.
func wavGiaiMa(b []byte, t *wavThongTin, kind int) []*NumArray {
	ch := t.soKenh
	n := len(b) / (ch * t.dd.bit / 8)
	out := make([]*NumArray, ch)
	for c := range out {
		out[c] = newNumArray(kind, n)
	}
	ghi := func(c, i int, v float64) {
		if kind == kFloat32 {
			out[c].f32[i] = float32(v)
		} else {
			out[c].f64[i] = v
		}
	}
	le := binary.LittleEndian
	p := 0
	switch t.dd.ten {
	case "nguyên8":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				ghi(c, i, float64(int(b[p])-128)/128)
				p++
			}
		}
	case "nguyên16":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				ghi(c, i, float64(int16(le.Uint16(b[p:])))/32768)
				p += 2
			}
		}
	case "nguyên24":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				v := int32(uint32(b[p])<<8|uint32(b[p+1])<<16|uint32(b[p+2])<<24) >> 8
				ghi(c, i, float64(v)/8388608)
				p += 3
			}
		}
	case "nguyên32":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				ghi(c, i, float64(int32(le.Uint32(b[p:])))/2147483648)
				p += 4
			}
		}
	case "thực32":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				ghi(c, i, float64(math.Float32frombits(le.Uint32(b[p:]))))
				p += 4
			}
		}
	case "thực64":
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				ghi(c, i, math.Float64frombits(le.Uint64(b[p:])))
				p += 8
			}
		}
	}
	return out
}

// ---------------------------------------------------------------- Ghi
// wavNguongRF64: dữ liệu lớn hơn mức này thì ghi dạng RF64 (biến để kiểm thử đặt nhỏ lại).
var wavNguongRF64 int64 = 0xFFFFFFFF - 1024

// wavGhi ghi các kênh (cùng độ dài) ra w theo định dạng dd.
func wavGhi(w io.Writer, kenh []*NumArray, tanSo int, dd wavDinhDang) error {
	ch := len(kenh)
	n := kenh[0].extLen()
	bpm := dd.bit / 8
	khoi := ch * bpm
	dataCo := int64(n) * int64(khoi)
	moRong := !dd.laSoThuc && (ch > 2 || dd.bit > 16)
	tag := wavPCM
	if dd.laSoThuc {
		tag = wavFloat
	}
	fmtCo := 16
	if moRong {
		fmtCo = 40
	} else if dd.laSoThuc {
		fmtCo = 18
	}
	rf64 := dataCo > wavNguongRF64
	var h []byte
	le := binary.LittleEndian
	u16 := func(v int) { h = le.AppendUint16(h, uint16(v)) }
	u32 := func(v int64) { h = le.AppendUint32(h, uint32(v)) }
	u64 := func(v int64) { h = le.AppendUint64(h, uint64(v)) }
	the := func(s string) { h = append(h, s...) }
	conLai := int64(4+8+fmtCo+8) + dataCo + dataCo&1
	if dd.laSoThuc {
		conLai += 12 // khối fact
	}
	if rf64 {
		conLai += 8 + 28
		the("RF64")
		u32(0xFFFFFFFF)
	} else {
		the("RIFF")
		u32(conLai)
	}
	the("WAVE")
	if rf64 {
		the("ds64")
		u32(28)
		u64(conLai)
		u64(dataCo)
		u64(int64(n))
		u32(0)
	}
	the("fmt ")
	u32(int64(fmtCo))
	if moRong {
		u16(wavExtensible)
	} else {
		u16(tag)
	}
	u16(ch)
	u32(int64(tanSo))
	u32(int64(tanSo) * int64(khoi))
	u16(khoi)
	u16(dd.bit)
	if moRong {
		u16(22)
		u16(dd.bit)
		u32(wavMatNaKenh(ch))
		// mã định dạng con: 0000xxxx-0000-0010-8000-00aa00389b71
		u16(tag)
		h = append(h, 0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xAA, 0, 0x38, 0x9B, 0x71)
	} else if dd.laSoThuc {
		u16(0)
	}
	if dd.laSoThuc {
		the("fact")
		u32(4)
		if n > math.MaxUint32 {
			u32(0xFFFFFFFF)
		} else {
			u32(int64(n))
		}
	}
	the("data")
	if rf64 {
		u32(0xFFFFFFFF)
	} else {
		u32(dataCo)
	}
	bw := bufio.NewWriterSize(w, 1<<20)
	if _, err := bw.Write(h); err != nil {
		return err
	}
	// ghi từng đoạn: đổi mẫu của mọi kênh vào bộ đệm rồi ghi một lần
	const doan = 16384
	buf := make([]byte, doan*khoi)
	for dau := 0; dau < n; dau += doan {
		k := min(doan, n-dau)
		for c := 0; c < ch; c++ {
			wavMaHoaKenh(buf, kenh[c], dau, k, c*bpm, khoi, dd)
		}
		if _, err := bw.Write(buf[:k*khoi]); err != nil {
			return err
		}
	}
	if dataCo&1 != 0 {
		if err := bw.WriteByte(0); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// wavMaHoaKenh ghi k mẫu của kênh a (từ mẫu dau) vào buf, mẫu đầu ở byte o, cách nhau
// buoc byte (dữ liệu WAV xen kẽ các kênh).
func wavMaHoaKenh(buf []byte, a *NumArray, dau, k, o, buoc int, dd wavDinhDang) {
	le := binary.LittleEndian
	lay := func(i int) float64 {
		if a.kind == kFloat32 {
			return float64(a.f32[dau+i])
		}
		return a.f64[dau+i]
	}
	switch {
	case dd.laSoThuc && dd.bit == 32 && a.kind == kFloat32:
		for i, x := range a.f32[dau : dau+k] {
			le.PutUint32(buf[o+i*buoc:], math.Float32bits(x))
		}
	case dd.laSoThuc && dd.bit == 32:
		for i := 0; i < k; i++ {
			le.PutUint32(buf[o+i*buoc:], math.Float32bits(float32(lay(i))))
		}
	case dd.laSoThuc:
		for i := 0; i < k; i++ {
			le.PutUint64(buf[o+i*buoc:], math.Float64bits(lay(i)))
		}
	case dd.bit == 8:
		for i := 0; i < k; i++ {
			buf[o+i*buoc] = byte(wavLuongTu(lay(i), 8) + 128)
		}
	case dd.bit == 16:
		for i := 0; i < k; i++ {
			le.PutUint16(buf[o+i*buoc:], uint16(wavLuongTu(lay(i), 16)))
		}
	case dd.bit == 24:
		for i := 0; i < k; i++ {
			v := wavLuongTu(lay(i), 24)
			p := o + i*buoc
			buf[p], buf[p+1], buf[p+2] = byte(v), byte(v>>8), byte(v>>16)
		}
	default:
		for i := 0; i < k; i++ {
			le.PutUint32(buf[o+i*buoc:], uint32(wavLuongTu(lay(i), 32)))
		}
	}
}

// wavLuongTu: đổi giá trị -1..1 sang số nguyên bit bit (làm tròn gần nhất, cắt ở hai đầu;
// NaN thành 0). Đọc chia cho 2^(bit-1) nên đọc rồi ghi lại cùng định dạng giữ nguyên mẫu.
func wavLuongTu(x float64, bit int) int64 {
	if x != x {
		return 0
	}
	m := float64(int64(1) << (bit - 1))
	v := math.Round(x * m)
	if v > m-1 {
		v = m - 1
	} else if v < -m {
		v = -m
	}
	return int64(v)
}

// wavMatNaKenh: vị trí loa chuẩn cho số kênh thường gặp (0 = không chỉ định).
func wavMatNaKenh(ch int) int64 {
	switch ch {
	case 1:
		return 0x4 // giữa
	case 2:
		return 0x3 // trái, phải
	case 4:
		return 0x33
	case 6:
		return 0x3F // 5.1
	case 8:
		return 0x63F // 7.1
	}
	return 0
}

// ---------------------------------------------------------------- Hàm có sẵn
func init() { extInstallers = append(extInstallers, installAmThanh) }

// amThanhKenh: lấy danh sách kênh từ một mảng_số (một kênh) hoặc danh sách mảng_số.
func (it *Interp) amThanhKenh(v Value, ten string) []*NumArray {
	var kenh []*NumArray
	switch x := v.(type) {
	case *NumArray:
		kenh = []*NumArray{x}
	case *List:
		for i, e := range x.items {
			a, ok := e.(*NumArray)
			if !ok {
				it.bfail("'%s': kênh thứ %d phải là mảng_số, nhận %s", ten, i+1, loai(e))
			}
			kenh = append(kenh, a)
		}
	default:
		it.bfail("'%s' cần mảng_số (một kênh) hoặc danh sách mảng_số (nhiều kênh), nhận %s", ten, loai(v))
	}
	if len(kenh) == 0 {
		it.bfail("'%s': danh sách kênh rỗng", ten)
	}
	if len(kenh) > 64 {
		it.bfail("'%s': nhiều nhất 64 kênh, nhận %d", ten, len(kenh))
	}
	n := kenh[0].extLen()
	for i, a := range kenh {
		if !a.isFloat() {
			it.bfail("'%s': kênh thứ %d là mảng_số kiểu %s, cần thực32 hoặc thực64 (giá trị từ -1 đến 1)", ten, i+1, a.kindName())
		}
		if a.extLen() != n {
			it.bfail("'%s': các kênh phải dài bằng nhau (kênh 1 có %d mẫu, kênh %d có %d mẫu)", ten, n, i+1, a.extLen())
		}
	}
	return kenh
}

func (it *Interp) amThanhTanSo(v Value, ten string) int {
	n, ok := v.(int64)
	if !ok || n < 1 || n > 1<<24 {
		it.bfail("'%s': tần số mẫu phải là số nguyên từ 1 đến %d (ví dụ 44100, 48000), nhận %s", ten, 1<<24, it.toStr(v))
	}
	return int(n)
}

func wavTuDien(t *wavThongTin) *Dict {
	d := newDict()
	d.set("tần_số_mẫu", int64(t.tanSo))
	d.set("số_kênh", int64(t.soKenh))
	d.set("số_mẫu", t.soMau)
	d.set("định_dạng", t.dd.ten)
	d.set("thời_lượng", float64(t.soMau)/float64(t.tanSo))
	return d
}

// amThanhMo: mở file WAV để đọc (kể cả file đóng gói sẵn trong .exe).
func (it *Interp) amThanhMo(p, ten string) (io.ReaderAt, int64, func()) {
	if s, ok := it.vfs[p]; ok {
		r := strings.NewReader(s)
		return r, int64(len(s)), func() {}
	}
	var f *os.File
	var st os.FileInfo
	var err error
	it.unblocked(func() {
		f, err = os.Open(p)
		if err == nil {
			st, err = f.Stat()
		}
	})
	if err != nil {
		if f != nil {
			f.Close()
		}
		if errors.Is(err, os.ErrNotExist) {
			it.bfail("'%s': không tìm thấy file '%s'", ten, p)
		}
		it.bfail("'%s': không mở được file '%s'", ten, p)
	}
	return f, st.Size(), func() { f.Close() }
}

func installAmThanh(it *Interp, reg regFn) {
	reg("thông_tin_wav", 1, 1, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "thông_tin_wav")
		r, co, dong := it.amThanhMo(p, "thông_tin_wav")
		defer dong()
		t, err := wavDocDau(r, co)
		if err != nil {
			it.bfail("'%s' không đọc được: %v", p, err)
		}
		return wavTuDien(t)
	})
	reg("đọc_wav", 1, 2, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "đọc_wav")
		kind := kFloat32
		if len(a) > 1 {
			k := it.needStr(a[1], "đọc_wav")
			switch stripDiacritics(strings.ToLower(k)) {
			case "thuc32":
			case "thuc64":
				kind = kFloat64
			default:
				it.bfail("'đọc_wav': kiểu mảng phải là \"thực32\" hoặc \"thực64\", nhận \"%s\"", k)
			}
		}
		r, co, dong := it.amThanhMo(p, "đọc_wav")
		defer dong()
		t, err := wavDocDau(r, co)
		if err != nil {
			it.bfail("'%s' không đọc được: %v", p, err)
		}
		khoi := int64(t.soKenh * t.dd.bit / 8)
		if t.soMau*khoi > 1<<34 {
			it.bfail("'%s' quá lớn để đọc hết vào bộ nhớ (%d mẫu mỗi kênh)", p, t.soMau)
		}
		b := make([]byte, t.soMau*khoi)
		var rerr error
		it.unblocked(func() { _, rerr = r.ReadAt(b, t.batDau) })
		if rerr != nil && rerr != io.EOF {
			it.bfail("'%s': lỗi khi đọc dữ liệu âm thanh", p)
		}
		d := wavTuDien(t)
		ks := wavGiaiMa(b, t, kind)
		items := make([]Value, len(ks))
		for i, k := range ks {
			items[i] = k
		}
		d.set("kênh", &List{items: items})
		return d
	})
	reg("ghi_wav", 2, 4, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "ghi_wav")
		var kenh []*NumArray
		var tanSo int
		dd := wavDinhDangs[1] // nguyên16
		ddArg := Value(nil)
		if d, ok := a[1].(*Dict); ok {
			// ghi_wav(đường_dẫn, từ_điển_của_đọc_wav [, định_dạng])
			if len(a) > 3 {
				it.bfail("'ghi_wav' với từ điển nhận nhiều nhất 3 tham số")
			}
			kv, ok1, _ := d.get("kênh")
			tv, ok2, _ := d.get("tần_số_mẫu")
			if !ok1 || !ok2 {
				it.bfail("'ghi_wav': từ điển cần có \"kênh\" và \"tần_số_mẫu\" (như kết quả của đọc_wav)")
			}
			kenh = it.amThanhKenh(kv, "ghi_wav")
			tanSo = it.amThanhTanSo(tv, "ghi_wav")
			if dv, ok, _ := d.get("định_dạng"); ok {
				ddArg = dv
			}
			if len(a) > 2 {
				ddArg = a[2]
			}
		} else {
			if len(a) < 3 {
				it.bfail("'ghi_wav' cần đường dẫn, kênh và tần số mẫu: ghi_wav(\"a.wav\", kênh, 48000)")
			}
			kenh = it.amThanhKenh(a[1], "ghi_wav")
			tanSo = it.amThanhTanSo(a[2], "ghi_wav")
			if len(a) > 3 {
				ddArg = a[3]
			}
		}
		if ddArg != nil {
			s := it.needStr(ddArg, "ghi_wav")
			var ok bool
			if dd, ok = wavTimDinhDang(s); !ok {
				it.bfail("'ghi_wav': định dạng \"%s\" không có; dùng nguyên8, nguyên16, nguyên24, nguyên32, thực32 hoặc thực64", s)
			}
		}
		var err error
		it.unblocked(func() {
			var f *os.File
			if f, err = os.Create(p); err != nil {
				return
			}
			err = wavGhi(f, kenh, tanSo, dd)
			if e := f.Close(); err == nil {
				err = e
			}
		})
		if err != nil {
			it.bfail("'ghi_wav': không ghi được file '%s'", p)
		}
		return nil
	})
	reg("phát_mẫu", 2, 2, func(it *Interp, a []Value) Value {
		kenh := it.amThanhKenh(a[0], "phát_mẫu")
		tanSo := it.amThanhTanSo(a[1], "phát_mẫu")
		ch := len(kenh)
		if ch > 8 {
			it.bfail("'phát_mẫu': phát được nhiều nhất 8 kênh, nhận %d", ch)
		}
		n := kenh[0].extLen()
		if n == 0 {
			return nil // không có mẫu nào: không cần mở thiết bị (giống nhau trên mọi hệ điều hành)
		}
		mau := make([]int16, n*ch)
		for i := 0; i < n; i++ {
			for c := 0; c < ch; c++ {
				mau[i*ch+c] = int16(wavLuongTu(kenh[c].getF(i), 16))
			}
		}
		if err := amThanhPhat(it, mau, ch, tanSo); err != nil {
			it.bfail("'phát_mẫu': %v", err)
		}
		return nil
	})
}
