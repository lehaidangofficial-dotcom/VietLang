//go:build darwin

package main

// Giai đoạn 16: phần vẽ giao diện trên macOS bằng Cocoa (AppKit có sẵn trên mọi máy Mac),
// gọi thẳng qua purego/objc, không cần cgo.
//
// Nội dung cửa sổ là một khung lật tọa độ (gốc ở góc trên bên trái như Windows và GTK).
// Nút, nhãn tự vẽ nền, viền bằng lớp (layer) để màu giống bản Windows.

import (
	"fmt"
	"os"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type nsPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type nsSize struct {
	_    structs.HostLayout
	W, H float64
}

type nsRect struct {
	_      structs.HostLayout
	Origin nsPoint
	Size   nsSize
}

func khungNS(x, y, w, h int) nsRect {
	return nsRect{Origin: nsPoint{X: float64(x), Y: float64(y)}, Size: nsSize{W: float64(w), H: float64(h)}}
}

var ns struct {
	app       objc.ID
	dieuKhien objc.ID // đối tượng nhận sự kiện (nút, hẹn giờ, đóng cửa sổ)
	khung     objc.Class
	viec      map[uintptr]func()
	soViec    uintptr
	mu        sync.Mutex
	dangChay  bool
	gio       map[uintptr]gioNS
	soGio     uintptr
	theoSo    map[uintptr]*Widget // số (tag) -> phần tử
	sel       map[string]objc.SEL
}

type gioNS struct {
	w  *Widget
	id uintptr
}

func sel(ten string) objc.SEL {
	if s, ok := ns.sel[ten]; ok {
		return s
	}
	s := objc.RegisterName(ten)
	ns.sel[ten] = s
	return s
}

func lop(ten string) objc.ID { return objc.ID(objc.GetClass(ten)) }

func nsChuoi(s string) objc.ID {
	return lop("NSString").Send(sel("stringWithUTF8String:"), xoaNul(s))
}

func xoaNul(s string) string {
	b := []byte(s)
	n := 0
	for _, c := range b {
		if c != 0 {
			b[n] = c
			n++
		}
	}
	return string(b[:n])
}

func chuoiNS(id objc.ID) string {
	if id == 0 {
		return ""
	}
	p := uintptr(id.Send(sel("UTF8String")))
	if p == 0 {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(nil), p+uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), p)), n))
}

func mauNS(c int32) objc.ID {
	return lop("NSColor").Send(sel("colorWithSRGBRed:green:blue:alpha:"),
		float64(c&255)/255, float64((c>>8)&255)/255, float64((c>>16)&255)/255, float64(1))
}

type cocoaNen struct{}

func taoGuiNen() guiNen { return cocoaNen{} }

func (cocoaNen) khoiTao() error {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Cocoa.framework/Cocoa", purego.RTLD_GLOBAL|purego.RTLD_LAZY); err != nil {
		return fmt.Errorf("không nạp được Cocoa: %v", err)
	}
	ns.sel = map[string]objc.SEL{}
	ns.viec = map[uintptr]func(){}
	ns.gio = map[uintptr]gioNS{}
	ns.theoSo = map[uintptr]*Widget{}
	// khung lật tọa độ
	khung, err := objc.RegisterClass("VietLangKhung", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: sel("isFlipped"), Fn: func(self objc.ID, cmd objc.SEL) bool { return true }},
	})
	if err != nil {
		return err
	}
	ns.khung = khung
	dk, err := objc.RegisterClass("VietLangDieuKhien", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("bam:"), Fn: func(self objc.ID, cmd objc.SEL, nguon objc.ID) {
			guiBam(ns.theoSo[uintptr(nguon.Send(sel("tag")))])
		}},
		{Cmd: sel("bamNhan:"), Fn: func(self objc.ID, cmd objc.SEL, nhan objc.ID) {
			v := nhan.Send(sel("view"))
			guiBam(ns.theoSo[uintptr(v.Send(sel("tag")))])
		}},
		{Cmd: sel("gio:"), Fn: func(self objc.ID, cmd objc.SEL, t objc.ID) {
			k := uintptr(t.Send(sel("userInfo")).Send(sel("unsignedLongLongValue")))
			if k == 0 {
				if guiDung() {
					cocoaNen{}.thoatVong()
				}
				return
			}
			g, ok := ns.gio[k]
			if !ok {
				t.Send(sel("invalidate"))
				return
			}
			if !guiHetGio(g.w, g.id) {
				t.Send(sel("invalidate"))
				delete(ns.gio, k)
			}
		}},
		{Cmd: sel("windowWillClose:"), Fn: func(self objc.ID, cmd objc.SEL, tb objc.ID) {
			cs := tb.Send(sel("object"))
			for _, w := range gui.windows {
				if objc.ID(w.nat) == cs {
					cocoaGiuKhoa(func() { guiDaDong(w) })
				}
			}
		}},
		{Cmd: sel("chayViec:"), Fn: func(self objc.ID, cmd objc.SEL, so objc.ID) {
			k := uintptr(so.Send(sel("unsignedLongLongValue")))
			ns.mu.Lock()
			f := ns.viec[k]
			delete(ns.viec, k)
			ns.mu.Unlock()
			if f != nil {
				f()
			}
		}},
	})
	if err != nil {
		return err
	}
	ns.dieuKhien = objc.ID(dk).Send(sel("new"))
	ns.app = lop("NSApplication").Send(sel("sharedApplication"))
	if ns.app == 0 {
		return fmt.Errorf("không mở được ứng dụng Cocoa")
	}
	ns.app.Send(sel("setActivationPolicy:"), 0) // NSApplicationActivationPolicyRegular
	ns.app.Send(sel("finishLaunching"))
	return nil
}

func cocoaGiuKhoa(f func()) {
	if !gui.holds {
		gil.Lock()
		gui.holds = true
		defer func() {
			gui.holds = false
			gil.Unlock()
		}()
	}
	f()
}

func soNS(v uintptr) objc.ID {
	return lop("NSNumber").Send(sel("numberWithUnsignedLongLong:"), uint64(v))
}

func (cocoaNen) taoCuaSo(w *Widget) error {
	cs := lop("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		khungNS(0, 0, w.w, w.h), uint64(1|2|4|8), uint64(2), false)
	if cs == 0 {
		return fmt.Errorf("NSWindow lỗi")
	}
	cs.Send(sel("setReleasedWhenClosed:"), false)
	noiDung := objc.ID(ns.khung).Send(sel("alloc")).Send(sel("initWithFrame:"), khungNS(0, 0, w.w, w.h))
	noiDung.Send(sel("setWantsLayer:"), true)
	cs.Send(sel("setContentView:"), noiDung)
	cs.Send(sel("setTitle:"), nsChuoi(w.text))
	cs.Send(sel("setDelegate:"), ns.dieuKhien)
	cs.Send(sel("center"))
	w.nat, w.nat2 = uintptr(cs), uintptr(noiDung)
	cocoaNen{}.kieu(w)
	return nil
}

func (cocoaNen) taoPhanTu(c *Widget) error {
	var v objc.ID
	khung := khungNS(c.x, c.y, c.w, c.h)
	switch c.kind {
	case gdButton:
		v = lop("NSButton").Send(sel("alloc")).Send(sel("initWithFrame:"), khung)
		v.Send(sel("setBordered:"), false)
		v.Send(sel("setTarget:"), ns.dieuKhien)
		v.Send(sel("setAction:"), sel("bam:"))
	case gdLabel:
		v = lop("NSTextField").Send(sel("alloc")).Send(sel("initWithFrame:"), khung)
		v.Send(sel("setEditable:"), false)
		v.Send(sel("setSelectable:"), false)
		v.Send(sel("setBezeled:"), false)
		v.Send(sel("setDrawsBackground:"), false)
		g := lop("NSClickGestureRecognizer").Send(sel("alloc")).Send(sel("initWithTarget:action:"), ns.dieuKhien, sel("bamNhan:"))
		v.Send(sel("addGestureRecognizer:"), g)
	case gdEdit:
		if c.h >= 60 {
			cuon := lop("NSScrollView").Send(sel("alloc")).Send(sel("initWithFrame:"), khung)
			cuon.Send(sel("setHasVerticalScroller:"), true)
			tv := lop("NSTextView").Send(sel("alloc")).Send(sel("initWithFrame:"), khungNS(0, 0, c.w, c.h))
			cuon.Send(sel("setDocumentView:"), tv)
			c.nat3 = uintptr(tv)
			v = cuon
		} else {
			v = lop("NSTextField").Send(sel("alloc")).Send(sel("initWithFrame:"), khung)
		}
	}
	if v == 0 {
		return fmt.Errorf("Cocoa không tạo được phần tử")
	}
	v.Send(sel("setWantsLayer:"), true)
	if c.kind != gdEdit || c.nat3 == 0 {
		v.Send(sel("setTag:"), int64(c.id))
	}
	ns.theoSo[uintptr(c.id)] = c
	c.nat = uintptr(v)
	objc.ID(c.win.nat2).Send(sel("addSubview:"), v)
	cocoaNen{}.datChu(c)
	cocoaNen{}.kieu(c)
	return nil
}

func phongNS(co int) objc.ID {
	if co <= 0 {
		co = 15
	}
	return lop("NSFont").Send(sel("systemFontOfSize:"), float64(co))
}

func (cocoaNen) kieu(w *Widget) {
	if w.closed || w.nat == 0 {
		return
	}
	if w.kind == gdWindow {
		objc.ID(w.nat).Send(sel("setBackgroundColor:"), mauNS(w.bg))
		return
	}
	v := objc.ID(w.nat)
	lp := v.Send(sel("layer"))
	if lp != 0 {
		if w.hasBg {
			lp.Send(sel("setBackgroundColor:"), mauNS(w.bg).Send(sel("CGColor")))
		} else {
			lp.Send(sel("setBackgroundColor:"), objc.ID(0))
		}
		if w.hasBorder && w.borderW > 0 {
			lp.Send(sel("setBorderColor:"), mauNS(w.border).Send(sel("CGColor")))
			lp.Send(sel("setBorderWidth:"), float64(w.borderW))
		} else {
			lp.Send(sel("setBorderWidth:"), float64(0))
		}
	}
	phong := phongNS(w.fontSize)
	switch w.kind {
	case gdButton:
		cocoaNen{}.datChu(w)
	case gdLabel:
		v.Send(sel("setFont:"), phong)
		v.Send(sel("setTextColor:"), mauNS(w.fg))
	case gdEdit:
		if w.nat3 != 0 {
			tv := objc.ID(w.nat3)
			tv.Send(sel("setFont:"), phong)
			tv.Send(sel("setTextColor:"), mauNS(w.fg))
			tv.Send(sel("setBackgroundColor:"), mauNS(w.bg))
		} else {
			v.Send(sel("setFont:"), phong)
			v.Send(sel("setTextColor:"), mauNS(w.fg))
			v.Send(sel("setBackgroundColor:"), mauNS(w.bg))
			v.Send(sel("setDrawsBackground:"), true)
		}
	}
}

func (cocoaNen) datChu(w *Widget) {
	v := objc.ID(w.nat)
	switch w.kind {
	case gdWindow:
		v.Send(sel("setTitle:"), nsChuoi(w.text))
	case gdButton:
		// chữ của nút có màu và cỡ riêng: dùng chuỗi có định dạng
		thuoc := lop("NSMutableDictionary").Send(sel("dictionary"))
		thuoc.Send(sel("setObject:forKey:"), mauNS(w.fg), nsChuoi("NSColor"))
		thuoc.Send(sel("setObject:forKey:"), phongNS(w.fontSize), nsChuoi("NSFont"))
		dl := lop("NSAttributedString").Send(sel("alloc")).Send(sel("initWithString:attributes:"), nsChuoi(w.text), thuoc)
		v.Send(sel("setAttributedTitle:"), dl)
	case gdLabel:
		v.Send(sel("setStringValue:"), nsChuoi(w.text))
	case gdEdit:
		if w.nat3 != 0 {
			objc.ID(w.nat3).Send(sel("setString:"), nsChuoi(w.text))
		} else {
			v.Send(sel("setStringValue:"), nsChuoi(w.text))
		}
	}
}

func (cocoaNen) layChu(w *Widget) string {
	if w.nat3 != 0 {
		return chuoiNS(objc.ID(w.nat3).Send(sel("string")))
	}
	return chuoiNS(objc.ID(w.nat).Send(sel("stringValue")))
}

func (cocoaNen) datCho(w *Widget) {
	if w.kind == gdWindow {
		objc.ID(w.nat).Send(sel("setContentSize:"), nsSize{W: float64(w.w), H: float64(w.h)})
		return
	}
	objc.ID(w.nat).Send(sel("setFrame:"), khungNS(w.x, w.y, w.w, w.h))
}

func (cocoaNen) hien(w *Widget, co bool) {
	if w.kind == gdWindow {
		if co {
			objc.ID(w.nat).Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
		} else {
			objc.ID(w.nat).Send(sel("orderOut:"), objc.ID(0))
		}
		return
	}
	objc.ID(w.nat).Send(sel("setHidden:"), !co)
}

func (cocoaNen) hienCuaSo(w *Widget) {
	objc.ID(w.nat).Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	ns.app.Send(sel("activateIgnoringOtherApps:"), true)
}

func (cocoaNen) dongCuaSo(w *Widget) {
	if w.nat != 0 {
		objc.ID(w.nat).Send(sel("close"))
	}
}

func (cocoaNen) henGio(w *Widget, id uintptr, ms int) uintptr {
	ns.soGio++
	k := ns.soGio
	ns.gio[k] = gioNS{w, id}
	t := lop("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"),
		float64(ms)/1000, ns.dieuKhien, sel("gio:"), soNS(k), true)
	return uintptr(t)
}

func (cocoaNen) huyHenGio(t *guiTimer) {
	if t.nat != 0 {
		objc.ID(t.nat).Send(sel("invalidate"))
		t.nat = 0
	}
}

func (cocoaNen) hopThoai(noiDung, tieuDe string, hoi bool) bool {
	a := lop("NSAlert").Send(sel("new"))
	a.Send(sel("setMessageText:"), nsChuoi(tieuDe))
	a.Send(sel("setInformativeText:"), nsChuoi(noiDung))
	if hoi {
		a.Send(sel("addButtonWithTitle:"), nsChuoi("Có"))
		a.Send(sel("addButtonWithTitle:"), nsChuoi("Không"))
	} else {
		a.Send(sel("addButtonWithTitle:"), nsChuoi("OK"))
	}
	r := objc.Send[int64](a, sel("runModal"))
	return r == 1000 // NSAlertFirstButtonReturn
}

func (cocoaNen) chup(w *Widget, duong string) error {
	if w.closed {
		return fmt.Errorf("cửa sổ đã đóng")
	}
	v := objc.ID(w.nat2)
	b := objc.Send[nsRect](v, sel("bounds"))
	rep := v.Send(sel("bitmapImageRepForCachingDisplayInRect:"), b)
	if rep == 0 {
		return fmt.Errorf("không đọc được điểm ảnh")
	}
	v.Send(sel("cacheDisplayInRect:toBitmapImageRep:"), b, rep)
	data := rep.Send(sel("representationUsingType:properties:"), uint64(4), lop("NSDictionary").Send(sel("dictionary")))
	if data == 0 {
		return fmt.Errorf("không tạo được ảnh PNG")
	}
	n := int(data.Send(sel("length")))
	p := uintptr(data.Send(sel("bytes")))
	if n <= 0 || p == 0 {
		return fmt.Errorf("ảnh rỗng")
	}
	return os.WriteFile(duong, append([]byte(nil), unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), p)), n)...), 0o644)
}

func (cocoaNen) chayVong() {
	t := lop("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"),
		float64(0.2), ns.dieuKhien, sel("gio:"), soNS(0), true)
	ns.dangChay = true
	ns.app.Send(sel("run"))
	ns.dangChay = false
	t.Send(sel("invalidate"))
}

func (cocoaNen) thoatVong() {
	if !ns.dangChay {
		return
	}
	ns.app.Send(sel("stop:"), objc.ID(0))
	// stop: chỉ có tác dụng sau sự kiện kế tiếp: gửi một sự kiện rỗng
	ev := lop("NSEvent").Send(sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
		uint64(15), nsPoint{}, uint64(0), float64(0), int64(0), objc.ID(0), int16(0), int64(0), int64(0))
	ns.app.Send(sel("postEvent:atStart:"), ev, true)
}

// goiTren: chạy f trên luồng giao diện (gọi từ luồng khác).
func (cocoaNen) goiTren(f func()) {
	ns.mu.Lock()
	ns.soViec++
	k := ns.soViec
	ns.viec[k] = f
	ns.mu.Unlock()
	ns.dieuKhien.Send(sel("performSelectorOnMainThread:withObject:waitUntilDone:"), sel("chayViec:"), soNS(k), false)
}
