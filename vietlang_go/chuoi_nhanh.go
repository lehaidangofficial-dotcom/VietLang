package main

// Giai đoạn 14: chỉ số trong chuỗi.
//
// Chuỗi lưu dạng UTF-8 nên ký tự thứ i không nằm ở byte thứ i. Trước đây mỗi lần s[i]
// hay s[a:b] phải đếm lại từ đầu chuỗi (s[a:b] còn đổi cả chuỗi sang mảng ký tự), nên
// vòng lặp đi qua một chuỗi dài bằng chỉ số tốn thời gian theo bình phương độ dài.
// Giờ bộ thông dịch nhớ thông tin của chuỗi vừa dùng: chuỗi chỉ gồm chữ ASCII thì ký tự
// thứ i là byte thứ i; chuỗi có chữ khác thì nhớ vị trí byte của mỗi ký tự thứ 64·k.
// Chuỗi không đúng UTF-8 đi theo cách cũ để kết quả giữ y nguyên.

import (
	"unicode/utf8"
	"unsafe"
)

const chuoiNhoMuc = 64 // khoảng cách (số ký tự) giữa hai mốc

type chiMucChuoi struct {
	p     *byte
	n     int
	dung  bool    // đúng UTF-8
	ascii bool    // chỉ gồm byte < 0x80
	dem   int     // số ký tự
	moc   []int32 // moc[k]: vị trí byte của ký tự thứ 64·k (chuỗi có chữ ngoài ASCII)
}

// chiMuc: thông tin chỉ số của s (nhớ cho chuỗi vừa dùng).
func (it *Interp) chiMuc(s string) *chiMucChuoi {
	c := &it.cmc
	if len(s) > 0 && c.p == unsafe.StringData(s) && c.n == len(s) {
		return c
	}
	c.p, c.n = unsafe.StringData(s), len(s)
	c.ascii = true
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			c.ascii = false
			break
		}
	}
	c.moc = c.moc[:0]
	if c.ascii {
		c.dung, c.dem = true, len(s)
		return c
	}
	c.dung = utf8.ValidString(s)
	if !c.dung || len(s) > 1<<31-1 {
		c.dung = false
		c.dem = utf8.RuneCountInString(s)
		return c
	}
	dem := 0
	for pos := range s {
		if dem%chuoiNhoMuc == 0 {
			c.moc = append(c.moc, int32(pos))
		}
		dem++
	}
	c.dem = dem
	return c
}

// viTri: vị trí byte của ký tự thứ i (0 <= i <= dem) trong s (c phải là chiMuc(s), dung).
func (c *chiMucChuoi) viTri(s string, i int) int {
	if c.ascii {
		return i
	}
	if i >= c.dem {
		return len(s)
	}
	pos := int(c.moc[i/chuoiNhoMuc])
	for k := i % chuoiNhoMuc; k > 0; k-- {
		_, w := utf8.DecodeRuneInString(s[pos:])
		pos += w
	}
	return pos
}

// kyTu: ký tự thứ i (0 <= i < dem) của s.
func (c *chiMucChuoi) kyTu(s string, i int) string {
	if c.ascii {
		return s[i : i+1]
	}
	p := c.viTri(s, i)
	_, w := utf8.DecodeRuneInString(s[p:])
	return s[p : p+w]
}
