package main

import (
	"math/bits"
	"slices"
)

// Giai đoạn 13: sắp xếp danh sách lưu thẳng số nguyên bằng cơ số (radix sort): chỉ xét
// các bit mà các số khác nhau; khoảng khác nhau hẹp (tới 16 bit) thì đếm một lượt là
// xong, rộng hơn thì xếp từng byte. Kết quả giống hệt sắp xếp thường (số nguyên bằng
// nhau không phân biệt được).

// sapXepSo: trả về bản sắp xếp tăng dần của src (không sửa src).
func sapXepSo(src []int64) []int64 {
	n := len(src)
	if n < 4096 {
		out := banChep(src)
		slices.Sort(out)
		return out
	}
	// bit dấu lật lại để số âm đứng trước khi so như số không dấu
	const lat = 1 << 63
	dau := uint64(src[0]) ^ lat
	var khac uint64
	for _, x := range src {
		khac |= (uint64(x) ^ lat) ^ dau
	}
	out := make([]int64, n)
	if khac == 0 {
		chepDan(out, src)
		return out
	}
	thap := uint(bits.TrailingZeros64(khac))
	rong := uint(bits.Len64(khac)) - thap
	if rong <= 16 {
		dem := make([]int, 1<<rong)
		mat := uint64(1)<<rong - 1
		for _, x := range src {
			dem[((uint64(x)^lat)>>thap)&mat]++
		}
		tong := 0
		for i, c := range dem {
			dem[i] = tong
			tong += c
		}
		for _, x := range src {
			k := ((uint64(x) ^ lat) >> thap) & mat
			out[dem[k]] = x
			dem[k]++
		}
		return out
	}
	// xếp từng byte (từ byte thấp), chỉ những byte có số khác nhau
	tam := make([]int64, n)
	nguon, dich := src, out
	lan := 0
	for b := uint(0); b < 64; b += 8 {
		if (khac>>b)&0xFF == 0 {
			continue
		}
		var vt [256]int
		for _, x := range nguon {
			vt[byte((uint64(x)^lat)>>b)]++
		}
		tong := 0
		for i, c := range vt {
			vt[i] = tong
			tong += c
		}
		for _, x := range nguon {
			k := byte((uint64(x) ^ lat) >> b)
			dich[vt[k]] = x
			vt[k]++
		}
		nguon = dich
		if lan%2 == 0 {
			dich = tam
		} else {
			dich = out
		}
		lan++
	}
	if &nguon[0] != &out[0] {
		chepDan(out, nguon)
	}
	return out
}
