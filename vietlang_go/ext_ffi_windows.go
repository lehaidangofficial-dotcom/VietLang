//go:build windows

package main

// Gọi hàm trong DLL của Windows (FFI), không cần cgo.
//   đặt k = nạp_dll("kernel32.dll")
//   in(gọi_dll(k, "GetTickCount"))
// Tham số: số nguyên, logic, rỗng (=0), chuỗi, mảng_số (truyền con trỏ tới dữ liệu).
// Chuỗi được truyền dạng UTF-16 nếu tên hàm kết thúc bằng 'W', ngược lại dạng UTF-8 có số 0 cuối.
// Giới hạn: chỉ tham số nguyên/con trỏ, giá trị trả về là số nguyên (con trỏ cũng là số).

import (
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

type DLL struct {
	name  string
	dll   *syscall.DLL
	procs map[string]*syscall.Proc
}

func (d *DLL) extType() string          { return "thư_viện_dll" }
func (d *DLL) extStr(it *Interp) string { return "<dll " + d.name + ">" }

func init() { extInstallers = append(extInstallers, installFFI) }

func (it *Interp) ffiArg(v Value, wide bool, keep *[]interface{}) uintptr {
	switch x := v.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case int64:
		return uintptr(x)
	case float64:
		it.bfail("'gọi_dll' chưa hỗ trợ tham số số thực; hãy dùng số nguyên")
	case string:
		if wide {
			u := utf16.Encode([]rune(x + "\x00"))
			*keep = append(*keep, u)
			return uintptr(unsafe.Pointer(&u[0]))
		}
		b := append([]byte(x), 0)
		*keep = append(*keep, b)
		return uintptr(unsafe.Pointer(&b[0]))
	case *NumArray:
		if x.extLen() == 0 {
			return 0
		}
		*keep = append(*keep, x)
		switch x.kind {
		case kByte:
			return uintptr(unsafe.Pointer(&x.b[0]))
		case kInt16:
			return uintptr(unsafe.Pointer(&x.i16[0]))
		case kInt32:
			return uintptr(unsafe.Pointer(&x.i32[0]))
		case kInt64:
			return uintptr(unsafe.Pointer(&x.i64[0]))
		case kFloat32:
			return uintptr(unsafe.Pointer(&x.f32[0]))
		default:
			return uintptr(unsafe.Pointer(&x.f64[0]))
		}
	}
	it.bfail("'gọi_dll' không truyền được giá trị loại %s", loai(v))
	return 0
}

func installFFI(it *Interp, reg regFn) {
	reg("nạp_dll", 1, 1, func(it *Interp, a []Value) Value {
		name := it.needStr(a[0], "nạp_dll")
		d, err := syscall.LoadDLL(name)
		if err != nil {
			it.bfail("Không nạp được DLL '%s': %v", name, err)
		}
		return &DLL{name: name, dll: d, procs: map[string]*syscall.Proc{}}
	})
	reg("gọi_dll", 2, -1, func(it *Interp, a []Value) Value {
		d, ok := a[0].(*DLL)
		if !ok {
			it.bfail("'gọi_dll' cần DLL (từ nạp_dll) ở tham số đầu, nhưng gặp %s", loai(a[0]))
		}
		fname := it.needStr(a[1], "gọi_dll")
		p := d.procs[fname]
		if p == nil {
			var err error
			p, err = d.dll.FindProc(fname)
			if err != nil {
				it.bfail("DLL '%s' không có hàm '%s'", d.name, fname)
			}
			d.procs[fname] = p
		}
		wide := strings.HasSuffix(fname, "W")
		var keep []interface{}
		args := make([]uintptr, 0, len(a)-2)
		for _, v := range a[2:] {
			args = append(args, it.ffiArg(v, wide, &keep))
		}
		if len(args) > 15 {
			it.bfail("'gọi_dll' chỉ hỗ trợ tối đa 15 tham số")
		}
		r, _, _ := syscall.SyscallN(p.Addr(), args...)
		runtime.KeepAlive(keep)
		return int64(r)
	})
	reg("lỗi_hệ_thống", 0, 0, func(it *Interp, a []Value) Value {
		r, _, _ := syscall.SyscallN(procGetLastError.Addr())
		return int64(r)
	})
	reg("utf16_thành_chuỗi", 1, 1, func(it *Interp, a []Value) Value {
		arr := it.needArr(a[0], "utf16_thành_chuỗi")
		if arr.kind != kInt16 {
			it.bfail("'utf16_thành_chuỗi' cần mảng_số kiểu nguyên16")
		}
		u := make([]uint16, 0, len(arr.i16))
		for _, c := range arr.i16 {
			if c == 0 {
				break
			}
			u = append(u, uint16(c))
		}
		return string(utf16.Decode(u))
	})
	reg("đọc_chuỗi_con_trỏ", 1, 2, func(it *Interp, a []Value) Value {
		ptr, ok := a[0].(int64)
		if !ok || ptr == 0 {
			return nil
		}
		wide := len(a) > 1 && truthy(a[1])
		const max = 1 << 20
		if wide {
			var u []uint16
			for i := 0; i < max; i++ {
				c := *(*uint16)(ptrAt(uintptr(ptr) + uintptr(i*2)))
				if c == 0 {
					break
				}
				u = append(u, c)
			}
			return string(utf16.Decode(u))
		}
		var b []byte
		for i := 0; i < max; i++ {
			c := *(*byte)(ptrAt(uintptr(ptr) + uintptr(i)))
			if c == 0 {
				break
			}
			b = append(b, c)
		}
		return string(b)
	})
}

var procGetLastError = syscall.NewLazyDLL("kernel32.dll").NewProc("GetLastError")

// ptrAt biến một địa chỉ do DLL / Windows trả về (bộ nhớ ngoài Go) thành con trỏ.
// Viết qua biến trung gian để go vet không báo nhầm "possible misuse of unsafe.Pointer".
func ptrAt(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}
