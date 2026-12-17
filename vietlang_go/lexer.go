package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// ---------------------------------------------------------------- Lỗi
type VietError struct {
	Msg  string
	Line int
	EOF  bool   // lỗi do hết file quá sớm (REPL dùng để đọc tiếp)
	File string // tên file mô đun nơi xảy ra lỗi ("" = file chính)
	Src  string // mã nguồn của mô đun đó
}

func (e *VietError) Error() string {
	if e.Line > 0 {
		if e.File != "" {
			return fmt.Sprintf("Lỗi (file %s, dòng %d): %s", e.File, e.Line, e.Msg)
		}
		return fmt.Sprintf("Lỗi (dòng %d): %s", e.Line, e.Msg)
	}
	return "Lỗi: " + e.Msg
}

type exitSignal struct{ code int }

// ---------------------------------------------------------------- Tiện ích tiếng Việt
func stripDiacritics(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if a, ok := stripTable[r]; ok {
			sb.WriteRune(a)
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func normalizeSource(src string) []rune {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	rs := []rune(src)
	out := make([]rune, 0, len(rs))
	for _, r := range rs {
		if r >= 0x300 && r <= 0x36F && len(out) > 0 {
			if c, ok := composeTable[[2]rune{out[len(out)-1], r}]; ok {
				out[len(out)-1] = c
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// ---------------------------------------------------------------- Từ khóa
var keywordList = []string{"đặt", "nếu", "thì", "khác", "hết", "khi", "làm", "lặp", "mỗi", "trong",
	"từ", "đến", "bước", "hàm", "trả", "về", "thoát", "tiếp", "thử", "bắt",
	"đúng", "sai", "rỗng", "và", "hoặc", "không", "lớp", "kế_thừa", "nạp", "là",
	"chọn", "trường_hợp"}

var kwMap = map[string]string{}

func init() {
	for _, k := range keywordList {
		kwMap[k] = k
		kwMap[stripDiacritics(k)] = k
	}
}

// ---------------------------------------------------------------- Token
type TokKind int

const (
	tNum TokKind = iota
	tStr
	tId
	tKw
	tOp
	tNl
	tEOF
)

type Token struct {
	kind TokKind
	s    string // tên, từ khóa chuẩn, toán tử, hoặc nội dung chuỗi
	num  Value
	line int
}

var internTab = map[string]string{}
var internMu sync.Mutex

func intern(s string) string {
	internMu.Lock()
	defer internMu.Unlock()
	if v, ok := internTab[s]; ok {
		return v
	}
	internTab[s] = s
	return s
}

var ops2 = map[string]bool{"==": true, "!=": true, "<=": true, ">=": true, "**": true, "//": true,
	"+=": true, "-=": true, "*=": true, "/=": true, "%=": true, "??": true}

const ops1 = "+-*/%<>=()[]{},:;.|?"

func isDigitR(r rune) bool { return r >= '0' && r <= '9' }

func lexError(msg string, line int) {
	panic(&VietError{Msg: msg, Line: line})
}

func lex(src string) []Token {
	rs := normalizeSource(src)
	n := len(rs)
	toks := make([]Token, 0, n/3+4)
	i, line := 0, 1
	for i < n {
		c := rs[i]
		switch {
		case c == '\n':
			toks = append(toks, Token{kind: tNl, s: "\n", line: line})
			line++
			i++
			continue
		case c == ' ' || c == '\t' || c == 0xFEFF:
			i++
			continue
		case c == '#':
			for i < n && rs[i] != '\n' {
				i++
			}
			continue
		case isDigitR(c):
			j := i
			for j < n && isDigitR(rs[j]) {
				j++
			}
			isFloat := false
			if j+1 < n && rs[j] == '.' && isDigitR(rs[j+1]) {
				j++
				for j < n && isDigitR(rs[j]) {
					j++
				}
				isFloat = true
			}
			end := j
			if j < n && (rs[j] == 'e' || rs[j] == 'E') {
				k := j + 1
				if k < n && (rs[k] == '+' || rs[k] == '-') {
					k++
				}
				if k < n && isDigitR(rs[k]) {
					for k < n && isDigitR(rs[k]) {
						k++
					}
					isFloat = true
					end = k
				}
			}
			text := string(rs[i:end])
			var v Value
			if isFloat {
				f, _ := strconv.ParseFloat(text, 64)
				v = f
			} else if iv, err := strconv.ParseInt(text, 10, 64); err == nil {
				v = iv
			} else {
				b := new(big.Int)
				b.SetString(text, 10)
				v = normBig(b)
			}
			toks = append(toks, Token{kind: tNum, num: v, s: text, line: line})
			i = end
			continue
		case unicode.IsLetter(c) || c == '_':
			j := i + 1
			for j < n && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || rs[j] == '_') {
				j++
			}
			w := string(rs[i:j])
			if k, ok := kwMap[strings.ToLower(w)]; ok {
				toks = append(toks, Token{kind: tKw, s: k, line: line})
			} else {
				toks = append(toks, Token{kind: tId, s: intern(w), line: line})
			}
			i = j
			continue
		case (c == '"' || c == '\'') && i+2 < n && rs[i+1] == c && rs[i+2] == c:
			// Chuỗi nhiều dòng: ba dấu nháy mở và đóng
			startLine := line
			j := i + 3
			var buf []rune
			for {
				if j+2 >= n {
					lexError("Chuỗi nhiều dòng chưa được đóng bằng ba dấu nháy", startLine)
				}
				if rs[j] == c && rs[j+1] == c && rs[j+2] == c {
					j += 3
					break
				}
				d := rs[j]
				if d == '\n' {
					line++
				}
				if d == '\\' {
					e := rs[j+1]
					switch e {
					case 'n':
						buf = append(buf, '\n')
					case 't':
						buf = append(buf, '\t')
					case '\\', '"', '\'':
						buf = append(buf, e)
					default:
						buf = append(buf, '\\', e)
					}
					j += 2
					continue
				}
				buf = append(buf, d)
				j++
			}
			if len(buf) > 0 && buf[0] == '\n' {
				buf = buf[1:]
			}
			toks = append(toks, Token{kind: tStr, s: string(buf), line: startLine})
			i = j
			continue
		case c == '"' || c == '\'':
			q := c
			j := i + 1
			var buf []rune
			for {
				if j >= n || rs[j] == '\n' {
					lexError("Chuỗi chưa được đóng dấu nháy", line)
				}
				d := rs[j]
				if d == q {
					j++
					break
				}
				if d == '\\' {
					j++
					if j >= n {
						lexError("Chuỗi chưa được đóng dấu nháy", line)
					}
					e := rs[j]
					switch e {
					case 'n':
						buf = append(buf, '\n')
					case 't':
						buf = append(buf, '\t')
					case '\\':
						buf = append(buf, '\\')
					case '"':
						buf = append(buf, '"')
					case '\'':
						buf = append(buf, '\'')
					case '0':
						buf = append(buf, 0)
					default:
						buf = append(buf, '\\', e)
					}
				} else {
					buf = append(buf, d)
				}
				j++
			}
			toks = append(toks, Token{kind: tStr, s: string(buf), line: line})
			i = j
			continue
		}
		if i+1 < n {
			two := string(rs[i : i+2])
			if (two == "++" || two == "--") && incDecHere(toks, rs, i+2) {
				toks = append(toks, Token{kind: tOp, s: two, line: line})
				i += 2
				continue
			}
			if ops2[two] {
				toks = append(toks, Token{kind: tOp, s: two, line: line})
				i += 2
				continue
			}
		}
		if c < 128 && strings.IndexRune(ops1, c) >= 0 {
			toks = append(toks, Token{kind: tOp, s: string(c), line: line})
			i++
			continue
		}
		lexError(fmt.Sprintf("Ký tự lạ: '%c'", c), line)
	}
	toks = append(toks, Token{kind: tNl, s: "\n", line: line})
	toks = append(toks, Token{kind: tEOF, line: line})
	return toks
}

// incDecHere: "x++" / "x--" chỉ được hiểu là tăng/giảm 1 khi đứng ngay sau một tên,
// ')' hoặc ']' và là phần cuối của câu lệnh. Nhờ vậy "a--b" (a trừ âm b) vẫn giữ nghĩa cũ.
func incDecHere(toks []Token, rs []rune, j int) bool {
	if len(toks) == 0 {
		return false
	}
	prev := toks[len(toks)-1]
	if !(prev.kind == tId || (prev.kind == tOp && (prev.s == ")" || prev.s == "]"))) {
		return false
	}
	// đang ở trong ( [ { thì xuống dòng không kết thúc câu lệnh: giữ nghĩa cũ
	open := 0
	for _, t := range toks {
		if t.kind == tOp {
			switch t.s {
			case "(", "[", "{":
				open++
			case ")", "]", "}":
				open--
			}
		}
	}
	if open > 0 {
		return false
	}
	for ; j < len(rs); j++ {
		switch rs[j] {
		case ' ', '\t', '\r':
			continue
		case '\n', ';', '#':
			return true
		}
		return false
	}
	return true
}
