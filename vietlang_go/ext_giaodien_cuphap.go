package main

// Cú pháp kiểu câu cho giao diện (VietLang 1.2):
//   tạo cửa sổ "Nhạc" rộng 400
//   tạo nút "Phát" màu đỏ viền xanh chữ trắng là nút_phát
//   khi bấm nút "Phát" thì
//       in("đang phát")
//   hết
// Mỗi câu được dịch thành lời gọi hàm có sẵn (_gd_tạo, _gd_tìm, khi_bấm).

import "strings"

func rgb(r, g, b int) int32 { return int32(r&255 | (g&255)<<8 | (b&255)<<16) }

var colorNames = map[string]int32{
	"do": rgb(220, 38, 38), "xanh": rgb(37, 99, 235), "xanh_duong": rgb(37, 99, 235),
	"xanh_la": rgb(22, 163, 74), "la": rgb(22, 163, 74), "vang": rgb(250, 204, 21),
	"den": rgb(0, 0, 0), "trang": rgb(255, 255, 255), "xam": rgb(156, 163, 175),
	"xam_nhat": rgb(229, 231, 235), "xam_dam": rgb(75, 85, 99), "cam": rgb(249, 115, 22),
	"tim": rgb(147, 51, 234), "hong": rgb(236, 72, 153), "nau": rgb(146, 64, 14),
	"xanh_nhat": rgb(147, 197, 253), "xanh_dam": rgb(30, 58, 138), "do_dam": rgb(153, 27, 27),
	"xanh_la_nhat": rgb(134, 239, 172), "xanh_la_dam": rgb(20, 83, 45), "bac": rgb(203, 213, 225),
	"xanh_ngoc": rgb(20, 184, 166),
}

func normColorName(s string) string {
	return strings.ToLower(stripDiacritics(strings.ReplaceAll(strings.TrimSpace(s), " ", "_")))
}

func isColorWord(s string) bool { _, ok := colorNames[normColorName(s)]; return ok }

// ---------------------------------------------------------------- phân tích câu
func normWord(t *Token) string {
	if t.kind != tId && t.kind != tKw {
		return ""
	}
	return strings.ToLower(stripDiacritics(t.s))
}

// guiNoun: đọc danh từ sau 'tạo'/'bấm' ở vị trí k; trả về loại và số token.
func (ps *Parser) guiNoun(k int) (string, int) {
	a, b := normWord(ps.peekN(k)), normWord(ps.peekN(k+1))
	switch {
	case a == "cua" && b == "so", a == "cua_so":
		if a == "cua_so" {
			return "cửa_sổ", 1
		}
		return "cửa_sổ", 2
	case a == "o" && b == "nhap":
		return "ô_nhập", 2
	case a == "o_nhap":
		return "ô_nhập", 1
	case a == "nut":
		return "nút", 1
	case a == "nhan":
		return "nhãn", 1
	}
	return "", 0
}

func (ps *Parser) gdCall(line int, name string, args ...Expr) Expr {
	return &Call{line, &Var{line, name, symOf(name)}, args}
}

var gdOptionWords = map[string]bool{"tai": true, "rong": true, "cao": true, "mau": true, "chu": true,
	"vien": true, "day": true, "co": true, "ben": true, "canh": true}

func (ps *Parser) gdColor() Expr {
	t := ps.peek()
	if t.kind == tId && isColorWord(t.s) {
		line := ps.next().line
		name := normColorName(t.s)
		for {
			n := ps.peek()
			if n.kind == tId && isColorWord(name+"_"+normColorName(n.s)) {
				ps.next()
				name += "_" + normColorName(n.s)
				continue
			}
			break
		}
		return &Lit{line, name}
	}
	return ps.add()
}

func (ps *Parser) guiStatement() Stmt {
	t := ps.peek()
	if t.kind == tId && normWord(t) == "tao" {
		kind, n := ps.guiNoun(1)
		if kind == "" {
			return nil
		}
		line := ps.next().line
		for i := 0; i < n; i++ {
			ps.next()
		}
		var text Expr = &Lit{line, nil}
		nt := ps.peek()
		if nt.kind == tStr || nt.kind == tNum || (nt.kind == tOp && nt.s == "(") ||
			(nt.kind == tId && !gdOptionWords[normWord(nt)]) {
			text = ps.add()
		}
		var keys, vals []Expr
		opt := func(k string, v Expr) {
			keys = append(keys, &Lit{line, k})
			vals = append(vals, v)
		}
		alias := ""
		for {
			o := ps.peek()
			if o.kind == tKw && o.s == "là" {
				ps.next()
				alias = ps.expectId("sau 'là' để đặt tên")
				continue
			}
			w := normWord(o)
			if o.kind != tId || !gdOptionWords[w] {
				break
			}
			ps.next()
			switch w {
			case "ben", "canh":
				if w == "ben" && normWord(ps.peek()) == "canh" {
					ps.next()
				}
				opt("cạnh", &Lit{line, true})
			case "tai":
				opt("x", ps.add())
				ps.expectOp(",", " giữa hai tọa độ của 'tại x, y'")
				opt("y", ps.add())
			case "rong":
				opt("rộng", ps.add())
			case "cao":
				opt("cao", ps.add())
			case "mau":
				if normWord(ps.peek()) == "chu" {
					ps.next()
					opt("màu_chữ", ps.gdColor())
				} else {
					opt("màu", ps.gdColor())
				}
			case "chu":
				if normWord(ps.peek()) == "mau" {
					ps.next()
				}
				opt("màu_chữ", ps.gdColor())
			case "vien":
				opt("viền", ps.gdColor())
				if normWord(ps.peek()) == "day" {
					ps.next()
					opt("dày", ps.add())
				}
			case "day":
				opt("dày", ps.add())
			case "co":
				if normWord(ps.peek()) == "chu" {
					ps.next()
				}
				opt("cỡ_chữ", ps.add())
			}
		}
		call := ps.gdCall(line, "_gd_tạo", &Lit{line, kind}, text, &DictLit{line, keys, vals})
		if alias != "" {
			return &Let{line, alias, call, symOf(alias), nil, false}
		}
		return &ExprStmt{line, call}
	}
	// khi bấm nút "Phát" thì ... hết   |   khi bấm tên_biến thì ... hết
	if t.kind == tKw && t.s == "khi" && normWord(ps.peekN(1)) == "bam" {
		t2 := ps.peekN(2)
		if !(t2.kind == tId || t2.kind == tStr) {
			return nil
		}
		line := ps.next().line
		ps.next()
		var target Expr
		if kind, n := ps.guiNoun(0); kind != "" && ps.peekN(n).kind != tKw {
			for i := 0; i < n; i++ {
				ps.next()
			}
			target = ps.gdCall(line, "_gd_tìm", &Lit{line, kind}, ps.add())
		} else {
			target = ps.add()
		}
		ps.expectKw("thì", " sau 'khi bấm ...'")
		body := ps.block(false)
		ps.expectKw("hết", " để đóng 'khi bấm'")
		fn := &Lambda{line, nil, body, newFnInfo(nil, body)}
		return &ExprStmt{line, ps.gdCall(line, "khi_bấm", target, fn)}
	}
	return nil
}
