package main

// Giai đoạn 11: thư viện âm thanh (đọc, ghi WAV, phát mẫu).

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// q: chuỗi VietLang cho đường dẫn (Windows có dấu \).
func amQ(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

// Đọc rồi ghi lại cùng định dạng phải giữ nguyên từng byte dữ liệu mẫu, với mọi định dạng
// và số kênh, kể cả giá trị biên (âm lớn nhất, dương lớn nhất).
func TestGiaiDoan11GhiDocGiuNguyen(t *testing.T) {
	dir := t.TempDir()
	for _, dd := range wavDinhDangs {
		for _, ch := range []int{1, 2, 3, 6} {
			kenh := make([]*NumArray, ch)
			for c := range kenh {
				a := newNumArray(kFloat64, 50)
				for i := 0; i < 50; i++ {
					a.f64[i] = math.Sin(float64(i*(c+1))) * 0.9
				}
				a.f64[0], a.f64[1], a.f64[2] = -1, 1, 0
				kenh[c] = a
			}
			var b1 bytes.Buffer
			if err := wavGhi(&b1, kenh, 44100, dd); err != nil {
				t.Fatal(err)
			}
			r := bytes.NewReader(b1.Bytes())
			tt, err := wavDocDau(r, int64(b1.Len()))
			if err != nil {
				t.Fatalf("%s %d kênh: %v", dd.ten, ch, err)
			}
			if tt.dd.ten != dd.ten || tt.soKenh != ch || tt.tanSo != 44100 || tt.soMau != 50 || tt.cutCuoi {
				t.Fatalf("%s %d kênh: đọc ra %+v", dd.ten, ch, tt)
			}
			du := b1.Bytes()[tt.batDau : tt.batDau+tt.soMau*int64(ch*dd.bit/8)]
			ks := wavGiaiMa(du, tt, kFloat64)
			var b2 bytes.Buffer
			if err := wavGhi(&b2, ks, 44100, dd); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
				t.Fatalf("%s %d kênh: ghi lại khác bản đầu", dd.ten, ch)
			}
			if dd.laSoThuc {
				for c := range ks {
					for i := 0; i < 50; i++ {
						want := kenh[c].f64[i]
						if dd.bit == 32 {
							want = float64(float32(want))
						}
						if ks[c].f64[i] != want {
							t.Fatalf("%s: mẫu %d kênh %d = %v, cần %v", dd.ten, i, c, ks[c].f64[i], want)
						}
					}
				}
			}
		}
		_ = dir
	}
}

func TestGiaiDoan11LuongTu(t *testing.T) {
	for _, c := range []struct {
		x   float64
		bit int
		v   int64
	}{
		{1, 16, 32767}, {-1, 16, -32768}, {2, 16, 32767}, {-7, 16, -32768}, {0.5, 16, 16384},
		{math.NaN(), 16, 0}, {math.Inf(1), 24, 8388607}, {math.Inf(-1), 32, -2147483648},
		{-1, 8, -128}, {1, 8, 127}, {1, 24, 8388607},
	} {
		if v := wavLuongTu(c.x, c.bit); v != c.v {
			t.Fatalf("wavLuongTu(%v, %d) = %d, cần %d", c.x, c.bit, v, c.v)
		}
	}
}

// wavTay: dựng file WAV từ các khối cho sẵn (để thử file lạ, file hỏng).
func wavTay(kieu string, khoi ...[]byte) []byte {
	var than []byte
	for _, k := range khoi {
		than = append(than, k...)
	}
	h := append([]byte(kieu), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(h[4:], uint32(4+len(than)))
	return append(append(h, "WAVE"...), than...)
}

func wavKhoi(ten string, du []byte) []byte {
	b := append([]byte(ten), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(b[4:], uint32(len(du)))
	b = append(b, du...)
	if len(du)%2 == 1 {
		b = append(b, 0)
	}
	return b
}

func wavFmt(tag, ch, rate, bit int, them []byte) []byte {
	le := binary.LittleEndian
	b := le.AppendUint16(nil, uint16(tag))
	b = le.AppendUint16(b, uint16(ch))
	b = le.AppendUint32(b, uint32(rate))
	b = le.AppendUint32(b, uint32(rate*ch*bit/8))
	b = le.AppendUint16(b, uint16(ch*bit/8))
	b = le.AppendUint16(b, uint16(bit))
	return append(b, them...)
}

func TestGiaiDoan11FileLa(t *testing.T) {
	le := binary.LittleEndian
	mau16 := le.AppendUint16(le.AppendUint16(nil, 0x8000), 0x7FFF) // -32768, 32767
	// khối lạ có số byte lẻ (phải bỏ qua cả byte đệm), khối LIST trước fmt
	f := wavTay("RIFF", wavKhoi("LIST", []byte("abc")), wavKhoi("fmt ", wavFmt(1, 1, 8000, 16, nil)),
		wavKhoi("junk", []byte{1}), wavKhoi("data", mau16))
	tt, err := wavDocDau(bytes.NewReader(f), int64(len(f)))
	if err != nil || tt.soMau != 2 || tt.dd.ten != "nguyên16" {
		t.Fatalf("khối lẻ byte: %+v %v", tt, err)
	}
	ks := wavGiaiMa(f[tt.batDau:tt.batDau+4], tt, kFloat64)
	if ks[0].f64[0] != -1 || ks[0].f64[1] != 32767.0/32768 {
		t.Fatalf("giá trị: %v", ks[0].f64)
	}
	// EXTENSIBLE: 24 bit trong khung 24, mã con PCM
	ext := make([]byte, 24)
	le.PutUint16(ext[0:], 22)
	le.PutUint16(ext[2:], 24)
	le.PutUint32(ext[4:], 3)
	le.PutUint16(ext[8:], 1)
	f = wavTay("RIFF", wavKhoi("fmt ", wavFmt(wavExtensible, 2, 96000, 24, ext)), wavKhoi("data", make([]byte, 12)))
	if tt, err = wavDocDau(bytes.NewReader(f), int64(len(f))); err != nil || tt.dd.ten != "nguyên24" || tt.soMau != 2 || tt.tanSo != 96000 {
		t.Fatalf("EXTENSIBLE: %+v %v", tt, err)
	}
	// file bị cắt cụt: khai báo 100 byte nhưng chỉ còn 5 byte -> đọc 2 mẫu trọn vẹn
	d := wavKhoi("data", make([]byte, 5))
	le.PutUint32(d[4:], 100)
	f = wavTay("RIFF", wavKhoi("fmt ", wavFmt(1, 1, 8000, 16, nil)), d[:13])
	if tt, err = wavDocDau(bytes.NewReader(f), int64(len(f))); err != nil || tt.soMau != 2 || !tt.cutCuoi {
		t.Fatalf("cắt cụt: %+v %v", tt, err)
	}
	// lỗi rõ ràng bằng tiếng Việt
	for _, c := range []struct {
		f   []byte
		loi string
	}{
		{[]byte("abc"), "quá ngắn"},
		{[]byte("RIFX\x00\x00\x00\x00WAVE"), "RIFX"},
		{[]byte("RIFF\x00\x00\x00\x00AVI "), "không phải file WAV"},
		{wavTay("RIFF", wavKhoi("fmt ", wavFmt(2, 1, 8000, 4, nil)), wavKhoi("data", mau16)), "nén mã 2"},
		{wavTay("RIFF", wavKhoi("fmt ", wavFmt(1, 1, 8000, 12, nil)), wavKhoi("data", mau16)), "12"},
		{wavTay("RIFF", wavKhoi("data", mau16), wavKhoi("fmt ", wavFmt(1, 1, 8000, 16, nil))), "trước khối fmt"},
		{wavTay("RIFF", wavKhoi("fmt ", wavFmt(1, 1, 8000, 16, nil))), "không tìm thấy khối data"},
		{wavTay("RIFF", wavKhoi("data", mau16)), "trước khối fmt"},
		{wavTay("RIFF", wavKhoi("LIST", nil)), "không tìm thấy khối fmt"},
		{wavTay("RIFF", wavKhoi("fmt ", wavFmt(1, 0, 8000, 16, nil)), wavKhoi("data", mau16)), "số kênh"},
		{wavTay("RIFF", wavKhoi("fmt ", wavFmt(1, 1, 0, 16, nil)), wavKhoi("data", mau16)), "tần số mẫu"},
	} {
		_, err := wavDocDau(bytes.NewReader(c.f), int64(len(c.f)))
		if err == nil || !strings.Contains(err.Error(), c.loi) {
			t.Fatalf("cần lỗi chứa %q, nhận %v", c.loi, err)
		}
	}
}

// File lớn hơn ngưỡng tự ghi dạng RF64 và đọc lại được (đặt ngưỡng nhỏ để thử nhanh).
func TestGiaiDoan11RF64(t *testing.T) {
	cu := wavNguongRF64
	wavNguongRF64 = 100
	defer func() { wavNguongRF64 = cu }()
	a := newNumArray(kFloat32, 1000)
	for i := range a.f32 {
		a.f32[i] = float32(i%200)/100 - 1
	}
	for _, dd := range wavDinhDangs {
		var b bytes.Buffer
		if err := wavGhi(&b, []*NumArray{a, a}, 48000, dd); err != nil {
			t.Fatal(err)
		}
		if string(b.Bytes()[0:4]) != "RF64" {
			t.Fatalf("%s: cần ghi dạng RF64", dd.ten)
		}
		tt, err := wavDocDau(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil || tt.soMau != 1000 || tt.soKenh != 2 || tt.dd.ten != dd.ten {
			t.Fatalf("%s: %+v %v", dd.ten, tt, err)
		}
	}
}

func TestGiaiDoan11HamCoSan(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.wav")
	got := evalStr(t, `
đặt t = mảng_số("thực32", 1000)
lặp i từ 0 đến 999 làm
    t[i] = 0.5 * sin(i / 10)
hết
ghi_wav(`+amQ(p)+`, [t, t], 44100, "nguyên24")
đặt d = đọc_wav(`+amQ(p)+`)
ghi_wav(`+amQ(p)+`, d, "thực32")
đặt e = đọc_wav(`+amQ(p)+`, "thực64")
đặt lech = 0.0
lặp i từ 0 đến 999 làm
    lech = lớn_nhất(lech, tuyệt_đối(e["kênh"][1][i] - t[i]))
hết
ghi_wav(`+amQ(p)+`, t, 8000)
đặt m = thông_tin_wav(`+amQ(p)+`)`,
		`[d["định_dạng"], d["số_kênh"], d["số_mẫu"], kiểu_mảng(d["kênh"][0]), e["định_dạng"], kiểu_mảng(e["kênh"][0]), lech < 0.0000002, m]`)
	want := `["nguyên24", 2, 1000, "thực32", "thực32", "thực64", đúng, {"tần_số_mẫu": 8000, "số_kênh": 1, "số_mẫu": 1000, "định_dạng": "nguyên16", "thời_lượng": 0.125}]`
	if got != want {
		t.Fatalf("nhận %s\ncần   %s", got, want)
	}
	for _, c := range []struct{ src, loi string }{
		{`ghi_wav(` + amQ(p) + `, [mảng_số("thực32", 3), mảng_số("thực32", 4)], 8000)`, "dài bằng nhau"},
		{`ghi_wav(` + amQ(p) + `, mảng_số("nguyên16", 3), 8000)`, "cần thực32 hoặc thực64"},
		{`ghi_wav(` + amQ(p) + `, [1, 2], 8000)`, "phải là mảng_số"},
		{`ghi_wav(` + amQ(p) + `, [], 8000)`, "rỗng"},
		{`ghi_wav(` + amQ(p) + `, mảng_số("thực32", 3), 0)`, "tần số mẫu"},
		{`ghi_wav(` + amQ(p) + `, mảng_số("thực32", 3), 8000, "mp3")`, "không có"},
		{`ghi_wav(` + amQ(p) + `, mảng_số("thực32", 3))`, "cần đường dẫn, kênh và tần số mẫu"},
		{`ghi_wav(` + amQ(p) + `, {"kênh": 1})`, "\"kênh\" và \"tần_số_mẫu\""},
		{`ghi_wav(` + amQ(filepath.Join(dir, "khong", "co", "x.wav")) + `, mảng_số("thực32", 3), 8000)`, "không ghi được"},
		{`đọc_wav(` + amQ(filepath.Join(dir, "x.wav")) + `)`, "không tìm thấy file"},
		{`đọc_wav(` + amQ(p) + `, "nguyên16")`, "thực32"},
		{`phát_mẫu(mảng_số("thực32", 3), -1)`, "tần số mẫu"},
	} {
		err := runSrc(t, c.src)
		if err == nil || !strings.Contains(err.Msg, c.loi) {
			t.Fatalf("%s: cần lỗi chứa %q, nhận %v", c.src, c.loi, err)
		}
	}
	os.WriteFile(filepath.Join(dir, "hong.wav"), []byte("không phải wav"), 0o644)
	if err := runSrc(t, `đọc_wav(`+amQ(filepath.Join(dir, "hong.wav"))+`)`); err == nil || !strings.Contains(err.Msg, "không đọc được: không phải file WAV") {
		t.Fatalf("file hỏng: %v", err)
	}
}

// Phát mẫu: máy kiểm thử thường không có loa, nên chỉ cần không sập và báo lỗi tiếng Việt
// (hoặc phát được).
func TestGiaiDoan11PhatMau(t *testing.T) {
	err := runSrc(t, `phát_mẫu(mảng_số("thực32", 800), 8000)`)
	if err != nil && !strings.Contains(err.Msg, "phát_mẫu") {
		t.Fatalf("lỗi lạ: %v", err)
	}
	if err := runSrc(t, `phát_mẫu(mảng_số("thực32", 0), 8000)`); err != nil {
		t.Fatalf("mảng rỗng: %v", err)
	}
}

func TestGiaiDoan11AnToan(t *testing.T) {
	dir := t.TempDir()
	old, oldRoot := safeMode, safeRoot
	safeMode = true
	setSafeRoot(dir)
	defer func() { safeMode, safeRoot = old, oldRoot }()
	ngoai := filepath.Join(t.TempDir(), "b.wav")
	for _, src := range []string{
		`ghi_wav(` + amQ(filepath.Join(dir, "a.wav")) + `, mảng_số("thực32", 3), 8000)`,
		`đọc_wav(` + amQ(ngoai) + `)`,
		`thông_tin_wav(` + amQ(ngoai) + `)`,
	} {
		if err := runSrc(t, src); err == nil || !strings.Contains(err.Msg, "an toàn") {
			t.Fatalf("%s: cần bị chặn, nhận %v", src, err)
		}
	}
}
