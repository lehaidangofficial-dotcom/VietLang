package main

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ---------------------------------------------------------------- Đọc JSON (giống json.loads của Python)
type jsonParser struct {
	s     string
	i     int
	depth int
}

func parseJSON(s string) (Value, bool) {
	p := &jsonParser{s: s}
	v, ok := p.value()
	if !ok {
		return nil, false
	}
	p.ws()
	if p.i != len(p.s) {
		return nil, false
	}
	return v, true
}

func (p *jsonParser) ws() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *jsonParser) lit(word string) bool {
	if strings.HasPrefix(p.s[p.i:], word) {
		p.i += len(word)
		return true
	}
	return false
}

func (p *jsonParser) value() (Value, bool) {
	p.ws()
	if p.i >= len(p.s) {
		return nil, false
	}
	switch c := p.s[p.i]; {
	case c == '{':
		return p.object()
	case c == '[':
		return p.array()
	case c == '"':
		return p.str()
	case c == 't':
		return true, p.lit("true")
	case c == 'f':
		return false, p.lit("false")
	case c == 'n':
		return nil, p.lit("null")
	case c == 'N':
		return math.NaN(), p.lit("NaN")
	case c == 'I':
		return math.Inf(1), p.lit("Infinity")
	case c == '-' && strings.HasPrefix(p.s[p.i:], "-Infinity"):
		p.i += len("-Infinity")
		return math.Inf(-1), true
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	return nil, false
}

func (p *jsonParser) number() (Value, bool) {
	start := p.i
	if p.s[p.i] == '-' {
		p.i++
	}
	if p.i >= len(p.s) {
		return nil, false
	}
	if p.s[p.i] == '0' {
		p.i++
	} else if p.s[p.i] >= '1' && p.s[p.i] <= '9' {
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	} else {
		return nil, false
	}
	isFloat := false
	if p.i+1 < len(p.s) && p.s[p.i] == '.' && p.s[p.i+1] >= '0' && p.s[p.i+1] <= '9' {
		isFloat = true
		p.i++
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		k := p.i + 1
		if k < len(p.s) && (p.s[k] == '+' || p.s[k] == '-') {
			k++
		}
		if k < len(p.s) && p.s[k] >= '0' && p.s[k] <= '9' {
			for k < len(p.s) && p.s[k] >= '0' && p.s[k] <= '9' {
				k++
			}
			isFloat = true
			p.i = k
		}
	}
	text := p.s[start:p.i]
	if isFloat {
		f, _ := strconv.ParseFloat(text, 64)
		return f, true
	}
	if iv, err := strconv.ParseInt(text, 10, 64); err == nil {
		return iv, true
	}
	b, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, false
	}
	return normBig(b), true
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

func (p *jsonParser) hex4() (rune, bool) {
	if p.i+4 > len(p.s) {
		return 0, false
	}
	var r rune
	for k := 0; k < 4; k++ {
		h := hexVal(p.s[p.i+k])
		if h < 0 {
			return 0, false
		}
		r = r*16 + rune(h)
	}
	p.i += 4
	return r, true
}

func (p *jsonParser) str() (Value, bool) {
	s, ok := p.rawStr()
	if !ok {
		return nil, false
	}
	return s, true
}

func (p *jsonParser) rawStr() (string, bool) {
	p.i++ // dấu "
	var sb strings.Builder
	for {
		if p.i >= len(p.s) {
			return "", false
		}
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return sb.String(), true
		case c < 0x20:
			return "", false
		case c == '\\':
			p.i++
			if p.i >= len(p.s) {
				return "", false
			}
			e := p.s[p.i]
			p.i++
			switch e {
			case '"', '\\', '/':
				sb.WriteByte(e)
			case 'b':
				sb.WriteByte('\b')
			case 'f':
				sb.WriteByte('\f')
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case 'u':
				r, ok := p.hex4()
				if !ok {
					return "", false
				}
				if r >= 0xD800 && r < 0xDC00 && strings.HasPrefix(p.s[p.i:], "\\u") {
					save := p.i
					p.i += 2
					r2, ok2 := p.hex4()
					if ok2 && r2 >= 0xDC00 && r2 < 0xE000 {
						r = 0x10000 + (r-0xD800)<<10 + (r2 - 0xDC00)
					} else {
						p.i = save
					}
				}
				sb.WriteRune(r)
			default:
				return "", false
			}
		default:
			sb.WriteByte(c)
			p.i++
		}
	}
}

func (p *jsonParser) array() (Value, bool) {
	p.depth++
	if p.depth > 500 {
		return nil, false
	}
	p.i++
	items := []Value{}
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		p.depth--
		return &List{items: items}, true
	}
	for {
		v, ok := p.value()
		if !ok {
			return nil, false
		}
		items = append(items, v)
		p.ws()
		if p.i >= len(p.s) {
			return nil, false
		}
		if p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.s[p.i] == ']' {
			p.i++
			p.depth--
			return &List{items: items}, true
		}
		return nil, false
	}
}

func (p *jsonParser) object() (Value, bool) {
	p.depth++
	if p.depth > 500 {
		return nil, false
	}
	p.i++
	d := newDict()
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		p.depth--
		return d, true
	}
	for {
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			return nil, false
		}
		k, ok := p.rawStr()
		if !ok {
			return nil, false
		}
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			return nil, false
		}
		p.i++
		v, ok := p.value()
		if !ok {
			return nil, false
		}
		d.set(k, v)
		p.ws()
		if p.i >= len(p.s) {
			return nil, false
		}
		if p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.s[p.i] == '}' {
			p.i++
			p.depth--
			return d, true
		}
		return nil, false
	}
}

// ---------------------------------------------------------------- Ghi JSON (giống json.dumps(ensure_ascii=False))
func jsonString(sb *strings.Builder, s string) {
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString("\\\"")
		case '\\':
			sb.WriteString("\\\\")
		case '\n':
			sb.WriteString("\\n")
		case '\r':
			sb.WriteString("\\r")
		case '\t':
			sb.WriteString("\\t")
		case '\b':
			sb.WriteString("\\b")
		case '\f':
			sb.WriteString("\\f")
		default:
			if r < 0x20 {
				sb.WriteString("\\u00")
				sb.WriteByte("0123456789abcdef"[r>>4])
				sb.WriteByte("0123456789abcdef"[r&15])
			} else if r == utf8.RuneError {
				sb.WriteString("�")
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteByte('"')
}

func jsonKey(k Value) (string, bool) {
	switch x := k.(type) {
	case string:
		return x, true
	case int64:
		return strconv.FormatInt(x, 10), true
	case *big.Int:
		return x.String(), true
	case float64:
		return pyFloatRepr(x), true
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	case nil:
		return "null", true
	}
	return "", false
}

func dumpJSON(sb *strings.Builder, v Value, indent bool, level int) bool {
	if level > 500 {
		return false // lồng quá sâu hoặc cấu trúc vòng (ds chứa chính nó): không đổi được sang JSON
	}
	nl := func(l int) {
		if indent {
			sb.WriteByte('\n')
			sb.WriteString(strings.Repeat("  ", l))
		}
	}
	switch x := v.(type) {
	case nil:
		sb.WriteString("null")
	case bool:
		if x {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case int64:
		sb.WriteString(strconv.FormatInt(x, 10))
	case *big.Int:
		sb.WriteString(x.String())
	case float64:
		sb.WriteString(pyFloatRepr(x))
	case string:
		jsonString(sb, x)
	case *List:
		if len(x.items) == 0 {
			sb.WriteString("[]")
			return true
		}
		sb.WriteByte('[')
		for i, e := range x.items {
			if i > 0 {
				sb.WriteByte(',')
				if !indent {
					sb.WriteByte(' ')
				}
			}
			nl(level + 1)
			if !dumpJSON(sb, e, indent, level+1) {
				return false
			}
		}
		nl(level)
		sb.WriteByte(']')
	case *Dict:
		if x.size() == 0 {
			sb.WriteString("{}")
			return true
		}
		sb.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				sb.WriteByte(',')
				if !indent {
					sb.WriteByte(' ')
				}
			}
			nl(level + 1)
			ks, ok := jsonKey(k)
			if !ok {
				return false
			}
			jsonString(sb, ks)
			sb.WriteString(": ")
			if !dumpJSON(sb, x.vals[i], indent, level+1) {
				return false
			}
		}
		nl(level)
		sb.WriteByte('}')
	default:
		return false
	}
	return true
}
