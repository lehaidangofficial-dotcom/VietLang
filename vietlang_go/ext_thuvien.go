package main

// Thư viện chuẩn mở rộng (VietLang 1.2): biểu thức chính quy, file nhị phân,
// chạy chương trình khác, HTTP (máy khách + máy chủ), TCP socket, base64, băm.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func init() { extInstallers = append(extInstallers, installStdlib) }

// ---------------------------------------------------------------- tiện ích
func mkDict(kv ...interface{}) *Dict {
	d := newDict()
	for i := 0; i+1 < len(kv); i += 2 {
		d.set(kv[i].(string), kv[i+1])
	}
	return d
}

func strList(ss []string) *List {
	items := make([]Value, len(ss))
	for i, s := range ss {
		items[i] = s
	}
	return &List{items: items}
}

// toBytes: chuỗi hoặc mảng_số byte -> []byte
func (it *Interp) toBytes(v Value, name string) []byte {
	switch x := v.(type) {
	case string:
		return []byte(x)
	case *NumArray:
		if x.kind == kByte {
			return x.b
		}
	case nil:
		return nil
	}
	it.bfail("'%s' cần chuỗi hoặc mảng_số kiểu byte, nhưng gặp %s", name, loai(v))
	return nil
}

func byteArr(b []byte) *NumArray {
	a := newNumArray(kByte, 0)
	a.b = b
	return a
}

func (it *Interp) optDict(a []Value, i int, name string) *Dict {
	if i >= len(a) || a[i] == nil {
		return nil
	}
	d, ok := a[i].(*Dict)
	if !ok {
		it.bfail("'%s' cần từ điển ở tham số thứ %d, nhưng gặp %s", name, i+1, loai(a[i]))
	}
	return d
}

func headerDict(h http.Header) *Dict {
	d := newDict()
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		d.set(k, strings.Join(h[k], ", "))
	}
	return d
}

// ---------------------------------------------------------------- regex
var reCache = map[string]*regexp.Regexp{}
var reMu sync.Mutex

func (it *Interp) re(p Value, name string) *regexp.Regexp {
	s := it.needStr(p, name)
	reMu.Lock()
	r, ok := reCache[s]
	reMu.Unlock()
	if ok {
		return r
	}
	r, err := regexp.Compile(s)
	if err != nil {
		it.bfail("Biểu thức chính quy sai: %v", err)
	}
	reMu.Lock()
	if len(reCache) > 500 {
		reCache = map[string]*regexp.Regexp{}
	}
	reCache[s] = r
	reMu.Unlock()
	return r
}

// ---------------------------------------------------------------- TCP
type TcpConn struct {
	c  net.Conn
	rd *bufio.Reader
}

func (t *TcpConn) extType() string          { return "kết_nối" }
func (t *TcpConn) extStr(it *Interp) string { return "<kết_nối " + t.c.RemoteAddr().String() + ">" }

type TcpListener struct{ l net.Listener }

func (t *TcpListener) extType() string          { return "cổng_nghe" }
func (t *TcpListener) extStr(it *Interp) string { return "<cổng_nghe " + t.l.Addr().String() + ">" }

type HttpServer struct {
	srv  *http.Server
	ln   net.Listener
	done chan struct{}
}

func (s *HttpServer) extType() string { return "máy_chủ_http" }
func (s *HttpServer) extStr(it *Interp) string {
	return "<máy_chủ_http " + s.ln.Addr().String() + ">"
}

func addrPort(a net.Addr) int64 {
	if t, ok := a.(*net.TCPAddr); ok {
		return int64(t.Port)
	}
	return 0
}

// ---------------------------------------------------------------- HTTP máy chủ
func (it *Interp) startHTTP(addr Value, handler Value) *HttpServer {
	var address string
	switch x := addr.(type) {
	case int64:
		address = fmt.Sprintf(":%d", x)
	case string:
		address = x
	default:
		it.bfail("Máy chủ HTTP cần cổng (số) hoặc địa chỉ (chuỗi)")
	}
	switch handler.(type) {
	case *Func, *Bound, *Builtin:
	default:
		it.bfail("Máy chủ HTTP cần một hàm xử lý yêu cầu")
	}
	ln, err := net.Listen("tcp", address)
	if err != nil {
		it.bfail("Không mở được cổng %s: %v", address, err)
	}
	base := it
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		q := newDict()
		for k, v := range r.URL.Query() {
			q.set(k, strings.Join(v, ","))
		}
		gil.Lock()
		child := base.newChild()
		req := mkDict("phương_thức", r.Method, "đường_dẫn", r.URL.Path, "truy_vấn", q,
			"nội_dung", string(body), "tiêu_đề", headerDict(r.Header), "địa_chỉ", r.RemoteAddr)
		var res Value
		var errText string
		func() {
			defer func() {
				if x := recover(); x != nil {
					if ve, ok := x.(*VietError); ok {
						errText = ve.Error()
					} else {
						errText = fmt.Sprint(x)
					}
				}
			}()
			res = child.call(handler, []Value{req}, 0)
		}()
		code, ctype, out := 200, "text/html; charset=utf-8", ""
		extra := map[string]string{}
		var outBytes []byte
		if errText != "" {
			// Không gửi chi tiết lỗi (dòng mã, đường dẫn file...) cho người truy cập:
			// in ra màn hình máy chủ để người lập trình xem, trình duyệt chỉ nhận thông báo chung.
			flushOut()
			fmt.Fprintf(os.Stderr, "[máy chủ HTTP] Lỗi khi xử lý %s %s: %s\n", r.Method, r.URL.Path, errText)
			code, ctype, out = 500, "text/plain; charset=utf-8", "Lỗi máy chủ (500)"
		} else {
			switch x := res.(type) {
			case nil:
			case string:
				out = x
			case *NumArray:
				if x.kind == kByte {
					outBytes = append([]byte(nil), x.b...)
					ctype = "application/octet-stream"
				}
			case *Dict:
				if !isResponseDict(x) {
					out = jsonEncodeValue(child, res)
					ctype = "application/json; charset=utf-8"
					break
				}
				if v, ok, _ := x.get("mã"); ok {
					if n, ok := v.(int64); ok {
						code = int(n)
					}
				}
				if v, ok, _ := x.get("nội_dung"); ok {
					if na, ok := v.(*NumArray); ok && na.kind == kByte {
						outBytes = append([]byte(nil), na.b...)
					} else if v != nil {
						out = child.toStr(v)
					}
				}
				if v, ok, _ := x.get("tiêu_đề"); ok {
					if hd, ok := v.(*Dict); ok {
						for i, k := range hd.keys {
							extra[child.toStr(k)] = child.toStr(hd.vals[i])
						}
					}
				}
			default:
				out = jsonEncodeValue(child, res)
				ctype = "application/json; charset=utf-8"
			}
		}
		gil.Unlock()
		w.Header().Set("Content-Type", ctype)
		for k, v := range extra {
			w.Header().Set(k, v)
		}
		w.WriteHeader(code)
		if outBytes != nil {
			w.Write(outBytes)
		} else {
			io.WriteString(w, out)
		}
	})
	s := &HttpServer{srv: &http.Server{Handler: mux, ReadHeaderTimeout: 20 * time.Second,
		ReadTimeout: 120 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 1 << 20},
		ln: ln, done: make(chan struct{})}
	atomic.StoreInt32(&threadsOn, 1)
	atomic.AddInt32(&liveThreads, 1)
	go func() {
		s.srv.Serve(ln)
		atomic.AddInt32(&liveThreads, -1)
		close(s.done)
	}()
	return s
}

// ---------------------------------------------------------------- đăng ký
func installStdlib(it *Interp, reg regFn) {
	// --- biểu thức chính quy ---
	reg("regex_khớp", 2, 2, func(it *Interp, a []Value) Value {
		return it.re(a[0], "regex_khớp").MatchString(it.needStr(a[1], "regex_khớp"))
	})
	reg("regex_tìm", 2, 2, func(it *Interp, a []Value) Value {
		r := it.re(a[0], "regex_tìm")
		m := r.FindStringIndex(it.needStr(a[1], "regex_tìm"))
		if m == nil {
			return nil
		}
		return a[1].(string)[m[0]:m[1]]
	})
	reg("regex_tìm_tất_cả", 2, 2, func(it *Interp, a []Value) Value {
		return strList(it.re(a[0], "regex_tìm_tất_cả").FindAllString(it.needStr(a[1], "regex_tìm_tất_cả"), -1))
	})
	reg("regex_nhóm", 2, 2, func(it *Interp, a []Value) Value {
		m := it.re(a[0], "regex_nhóm").FindStringSubmatch(it.needStr(a[1], "regex_nhóm"))
		if m == nil {
			return nil
		}
		return strList(m)
	})
	reg("regex_thay", 3, 3, func(it *Interp, a []Value) Value {
		r := it.re(a[0], "regex_thay")
		s := it.needStr(a[1], "regex_thay")
		switch f := a[2].(type) {
		case string:
			return r.ReplaceAllString(s, f)
		case *Func, *Bound, *Builtin:
			return r.ReplaceAllStringFunc(s, func(m string) string {
				return it.toStr(it.call(f, []Value{m}, it.callLine))
			})
		}
		it.bfail("'regex_thay' cần chuỗi hoặc hàm ở tham số thứ ba")
		return nil
	})
	reg("regex_tách", 2, 2, func(it *Interp, a []Value) Value {
		return strList(it.re(a[0], "regex_tách").Split(it.needStr(a[1], "regex_tách"), -1))
	})

	// --- byte và file nhị phân ---
	reg("đọc_byte", 1, 1, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "đọc_byte")
		if s, ok := it.vfs[p]; ok {
			return byteArr([]byte(s))
		}
		var data []byte
		var err error
		it.unblocked(func() { data, err = os.ReadFile(p) })
		if err != nil {
			it.bfail("Không đọc được file '%s'", p)
		}
		return byteArr(data)
	})
	reg("ghi_byte", 2, 3, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "ghi_byte")
		b := append([]byte(nil), it.toBytes(a[1], "ghi_byte")...)
		appendMode := len(a) > 2 && truthy(a[2])
		var err error
		it.unblocked(func() {
			if appendMode {
				var f *os.File
				f, err = os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
				if err == nil {
					_, err = f.Write(b)
					f.Close()
				}
			} else {
				err = os.WriteFile(p, b, 0o644)
			}
		})
		if err != nil {
			it.bfail("Không ghi được file '%s'", p)
		}
		return nil
	})
	reg("xóa_file", 1, 1, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "xóa_file")
		if err := os.Remove(p); err != nil {
			it.bfail("Không xóa được file '%s'", p)
		}
		return nil
	})
	reg("tạo_thư_mục", 1, 1, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "tạo_thư_mục")
		if err := os.MkdirAll(p, 0o755); err != nil {
			it.bfail("Không tạo được thư mục '%s'", p)
		}
		return nil
	})
	numKind := func(s Value) (int, int) {
		k := it.needKind(s, "byte_đọc_số")
		sizes := []int{1, 2, 4, 8, 4, 8}
		return k, sizes[k]
	}
	order := func(a []Value, i int) binary.ByteOrder {
		if i < len(a) && truthy(a[i]) {
			return binary.BigEndian
		}
		return binary.LittleEndian
	}
	// byte_đọc_số(mảng_byte, vị_trí, kiểu, lớn_trước=sai)
	reg("byte_đọc_số", 3, 4, func(it *Interp, a []Value) Value {
		b := it.toBytes(a[0], "byte_đọc_số")
		pos := it.needInt(a[1], "byte_đọc_số")
		k, n := numKind(a[2])
		if pos < 0 || pos+n > len(b) {
			it.bfail("'byte_đọc_số': vị trí %d vượt quá độ dài %d", pos, len(b))
		}
		o := order(a, 3)
		p := b[pos : pos+n]
		switch k {
		case kByte:
			return int64(p[0])
		case kInt16:
			return int64(int16(o.Uint16(p)))
		case kInt32:
			return int64(int32(o.Uint32(p)))
		case kInt64:
			return int64(o.Uint64(p))
		case kFloat32:
			return float64(math.Float32frombits(o.Uint32(p)))
		}
		return math.Float64frombits(o.Uint64(p))
	})
	// byte_ghi_số(mảng_byte, vị_trí, kiểu, giá_trị, lớn_trước=sai)
	reg("byte_ghi_số", 4, 5, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "byte_ghi_số")
		if arr.kind != kByte {
			it.bfail("'byte_ghi_số' cần mảng_số kiểu byte")
		}
		pos := it.needInt(a[1], "byte_ghi_số")
		k, n := numKind(a[2])
		if pos < 0 || pos+n > len(arr.b) {
			it.bfail("'byte_ghi_số': vị trí %d vượt quá độ dài %d", pos, len(arr.b))
		}
		f, ok := toFloat(a[3])
		if !ok {
			it.badArg("byte_ghi_số")
		}
		iv := wrapInt(f)
		if x, ok := a[3].(int64); ok {
			iv = x
		}
		o := order(a, 4)
		p := arr.b[pos : pos+n]
		switch k {
		case kByte:
			p[0] = byte(iv)
		case kInt16:
			o.PutUint16(p, uint16(iv))
		case kInt32:
			o.PutUint32(p, uint32(iv))
		case kInt64:
			o.PutUint64(p, uint64(iv))
		case kFloat32:
			o.PutUint32(p, math.Float32bits(float32(f)))
		default:
			o.PutUint64(p, math.Float64bits(f))
		}
		return nil
	})
	reg("base64_mã_hóa", 1, 1, func(it *Interp, a []Value) Value {
		return base64.StdEncoding.EncodeToString(it.toBytes(a[0], "base64_mã_hóa"))
	})
	reg("base64_giải_mã", 1, 1, func(it *Interp, a []Value) Value {
		b, err := base64.StdEncoding.DecodeString(it.needStr(a[0], "base64_giải_mã"))
		if err != nil {
			it.bfail("Chuỗi base64 không hợp lệ")
		}
		return byteArr(b)
	})
	reg("băm_sha256", 1, 1, func(it *Interp, a []Value) Value {
		h := sha256.Sum256(it.toBytes(a[0], "băm_sha256"))
		return hex.EncodeToString(h[:])
	})
	reg("băm_md5", 1, 1, func(it *Interp, a []Value) Value {
		h := md5.Sum(it.toBytes(a[0], "băm_md5"))
		return hex.EncodeToString(h[:])
	})
	reg("mã_hóa_url", 1, 1, func(it *Interp, a []Value) Value {
		return url.QueryEscape(it.needStr(a[0], "mã_hóa_url"))
	})
	reg("giải_mã_url", 1, 1, func(it *Interp, a []Value) Value {
		s, err := url.QueryUnescape(it.needStr(a[0], "giải_mã_url"))
		if err != nil {
			it.badArg("giải_mã_url")
		}
		return s
	})

	// --- chạy chương trình khác ---
	// chạy_lệnh("dir")  hoặc  chạy_lệnh("git", ["status"], đầu_vào)
	reg("chạy_lệnh", 1, 3, func(it *Interp, a []Value) Value {
		name := it.needStr(a[0], "chạy_lệnh")
		var cmd *exec.Cmd
		if len(a) > 1 && a[1] != nil {
			l := it.needList(a[1], "chạy_lệnh")
			args := make([]string, len(l.items))
			for i, x := range l.items {
				args[i] = it.toStr(x)
			}
			cmd = exec.Command(name, args...)
		} else if runtime.GOOS == "windows" {
			cmd = shellCommand(name)
		} else {
			cmd = exec.Command("sh", "-c", name)
		}
		cmd.Dir = it.baseDir
		if len(a) > 2 && a[2] != nil {
			cmd.Stdin = bytes.NewReader(it.toBytes(a[2], "chạy_lệnh"))
		}
		var so, se bytes.Buffer
		cmd.Stdout, cmd.Stderr = &so, &se
		flushOut()
		var err error
		it.unblocked(func() { err = cmd.Run() })
		code := int64(0)
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = int64(ee.ExitCode())
			} else {
				it.bfail("Không chạy được '%s': %v", name, err)
			}
		}
		return mkDict("mã", code, "ra", decodeSource(so.Bytes()), "lỗi", decodeSource(se.Bytes()))
	})
	reg("biến_môi_trường", 1, 2, func(it *Interp, a []Value) Value {
		k := it.needStr(a[0], "biến_môi_trường")
		if len(a) > 1 {
			if a[1] == nil {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, it.toStr(a[1]))
			}
			return nil
		}
		v, ok := os.LookupEnv(k)
		if !ok {
			return nil
		}
		return v
	})

	// --- HTTP máy khách ---
	client := &http.Client{Timeout: 60 * time.Second}
	doReq := func(it *Interp, method, u string, body []byte, hdr *Dict, name string) Value {
		var rd io.Reader
		if body != nil {
			rd = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(context.Background(), method, u, rd)
		if err != nil {
			it.bfail("'%s': địa chỉ không hợp lệ: %s", name, u)
		}
		req.Header.Set("User-Agent", "VietLang/"+version)
		if hdr != nil {
			for i, k := range hdr.keys {
				req.Header.Set(it.toStr(k), it.toStr(hdr.vals[i]))
			}
		}
		var resp *http.Response
		var data []byte
		it.unblocked(func() {
			resp, err = client.Do(req)
			if err == nil {
				data, err = io.ReadAll(io.LimitReader(resp.Body, 256<<20))
				resp.Body.Close()
			}
		})
		if err != nil {
			it.bfail("Lỗi kết nối HTTP: %v", err)
		}
		return mkDict("mã", int64(resp.StatusCode), "nội_dung", decodeSource(data),
			"byte", byteArr(data), "tiêu_đề", headerDict(resp.Header))
	}
	reg("http_lấy", 1, 2, func(it *Interp, a []Value) Value {
		return doReq(it, "GET", it.needStr(a[0], "http_lấy"), nil, it.optDict(a, 1, "http_lấy"), "http_lấy")
	})
	reg("http_gửi", 2, 3, func(it *Interp, a []Value) Value {
		var body []byte
		hdr := it.optDict(a, 2, "http_gửi")
		if d, ok := a[1].(*Dict); ok {
			body = []byte(jsonEncodeValue(it, d))
			if hdr == nil {
				hdr = mkDict("Content-Type", "application/json; charset=utf-8")
			}
		} else {
			body = it.toBytes(a[1], "http_gửi")
		}
		return doReq(it, "POST", it.needStr(a[0], "http_gửi"), body, hdr, "http_gửi")
	})
	reg("http_yêu_cầu", 2, 4, func(it *Interp, a []Value) Value {
		var body []byte
		if len(a) > 2 && a[2] != nil {
			body = it.toBytes(a[2], "http_yêu_cầu")
		}
		return doReq(it, strings.ToUpper(it.needStr(a[0], "http_yêu_cầu")), it.needStr(a[1], "http_yêu_cầu"),
			body, it.optDict(a, 3, "http_yêu_cầu"), "http_yêu_cầu")
	})

	// --- HTTP máy chủ ---
	reg("máy_chủ_http", 2, 2, func(it *Interp, a []Value) Value {
		return it.startHTTP(a[0], a[1])
	})
	reg("http_phục_vụ", 2, 2, func(it *Interp, a []Value) Value {
		s := it.startHTTP(a[0], a[1])
		writeOut(fmt.Sprintf("Máy chủ HTTP đang chạy tại http://localhost:%d (Ctrl+C để dừng)\n", addrPort(s.ln.Addr())))
		flushOut()
		it.unblocked(func() {
			for !it.stopped() {
				select {
				case <-s.done:
					return
				case <-time.After(100 * time.Millisecond):
				}
			}
			s.srv.Close()
		})
		if it.stopped() {
			it.bfail("Chương trình bị dừng bởi người dùng")
		}
		return nil
	})
	reg("dừng_máy_chủ", 1, 1, func(it *Interp, a []Value) Value {
		s, ok := a[0].(*HttpServer)
		if !ok {
			it.bfail("'dừng_máy_chủ' cần máy_chủ_http")
		}
		it.unblocked(func() {
			s.srv.Close()
			<-s.done
		})
		return nil
	})
	reg("cổng_của", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *HttpServer:
			return addrPort(x.ln.Addr())
		case *TcpListener:
			return addrPort(x.l.Addr())
		case *TcpConn:
			return addrPort(x.c.LocalAddr())
		}
		it.bfail("'cổng_của' cần máy chủ, cổng nghe hoặc kết nối")
		return nil
	})

	// --- TCP ---
	reg("tcp_kết_nối", 1, 2, func(it *Interp, a []Value) Value {
		addr := it.needStr(a[0], "tcp_kết_nối")
		to := 30.0
		if len(a) > 1 {
			if f, ok := toFloat(a[1]); ok {
				to = f
			}
		}
		var c net.Conn
		var err error
		it.unblocked(func() { c, err = net.DialTimeout("tcp", addr, time.Duration(to*float64(time.Second))) })
		if err != nil {
			it.bfail("Không kết nối được tới %s: %v", addr, err)
		}
		return &TcpConn{c: c, rd: bufio.NewReader(c)}
	})
	reg("tcp_lắng_nghe", 1, 1, func(it *Interp, a []Value) Value {
		addr := ""
		switch x := a[0].(type) {
		case int64:
			addr = fmt.Sprintf(":%d", x)
		default:
			addr = it.needStr(a[0], "tcp_lắng_nghe")
		}
		l, err := net.Listen("tcp", addr)
		if err != nil {
			it.bfail("Không mở được cổng %s: %v", addr, err)
		}
		return &TcpListener{l}
	})
	reg("tcp_chấp_nhận", 1, 1, func(it *Interp, a []Value) Value {
		l, ok := a[0].(*TcpListener)
		if !ok {
			it.bfail("'tcp_chấp_nhận' cần cổng_nghe")
		}
		var c net.Conn
		var err error
		it.unblocked(func() { c, err = l.l.Accept() })
		if err != nil {
			it.bfail("Lỗi chấp nhận kết nối: %v", err)
		}
		return &TcpConn{c: c, rd: bufio.NewReader(c)}
	})
	needConn := func(it *Interp, v Value, name string) *TcpConn {
		c, ok := v.(*TcpConn)
		if !ok {
			it.bfail("'%s' cần kết_nối, nhưng gặp %s", name, loai(v))
		}
		return c
	}
	reg("tcp_gửi", 2, 2, func(it *Interp, a []Value) Value {
		c := needConn(it, a[0], "tcp_gửi")
		b := append([]byte(nil), it.toBytes(a[1], "tcp_gửi")...)
		var err error
		it.unblocked(func() { _, err = c.c.Write(b) })
		if err != nil {
			it.bfail("Lỗi gửi dữ liệu: %v", err)
		}
		return nil
	})
	reg("tcp_nhận", 1, 2, func(it *Interp, a []Value) Value {
		c := needConn(it, a[0], "tcp_nhận")
		n := 4096
		if len(a) > 1 {
			n = it.needInt(a[1], "tcp_nhận")
		}
		buf := make([]byte, n)
		var k int
		var err error
		it.unblocked(func() { k, err = c.rd.Read(buf) })
		if k == 0 && err != nil {
			return nil
		}
		return decodeSource(buf[:k])
	})
	reg("tcp_nhận_dòng", 1, 1, func(it *Interp, a []Value) Value {
		c := needConn(it, a[0], "tcp_nhận_dòng")
		var s string
		var err error
		it.unblocked(func() { s, err = c.rd.ReadString('\n') })
		if s == "" && err != nil {
			return nil
		}
		return strings.TrimRight(s, "\r\n")
	})
	reg("tcp_đóng", 1, 1, func(it *Interp, a []Value) Value {
		switch x := a[0].(type) {
		case *TcpConn:
			x.c.Close()
		case *TcpListener:
			x.l.Close()
		default:
			it.bfail("'tcp_đóng' cần kết_nối hoặc cổng_nghe")
		}
		return nil
	})
}

// isResponseDict: từ điển có khóa "mã" hoặc "nội_dung" được hiểu là phản hồi HTTP;
// từ điển khác được trả về dạng JSON.
func isResponseDict(d *Dict) bool {
	_, a, _ := d.get("mã")
	_, b, _ := d.get("nội_dung")
	return a || b
}
