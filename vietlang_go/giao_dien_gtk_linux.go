//go:build linux

package main

// Giai đoạn 16: phần vẽ giao diện trên Linux bằng GTK 3 (libgtk-3.so.0, có sẵn trên hầu
// hết máy Linux có màn hình), gọi thẳng qua purego, không cần cgo.
//
// Cửa sổ chứa một GtkFixed để đặt phần tử đúng tọa độ như bản Windows. Màu, viền, cỡ chữ
// đặt bằng CSS riêng cho từng phần tử.

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var gtk struct {
	initCheck        func(argc, argv uintptr) int32
	windowNew        func(kind int32) uintptr
	windowSetTitle   func(w uintptr, s string)
	windowSetDefSize func(w uintptr, x, y int32)
	windowResize     func(w uintptr, x, y int32)
	windowSetPos     func(w uintptr, pos int32)
	windowPresent    func(w uintptr)
	fixedNew         func() uintptr
	fixedPut         func(f, w uintptr, x, y int32)
	fixedMove        func(f, w uintptr, x, y int32)
	containerAdd     func(c, w uintptr)
	widgetSetSize    func(w uintptr, x, y int32)
	widgetShowAll    func(w uintptr)
	widgetShow       func(w uintptr)
	widgetHide       func(w uintptr)
	widgetDestroy    func(w uintptr)
	widgetStyleCtx   func(w uintptr) uintptr
	widgetGetWindow  func(w uintptr) uintptr
	widgetAllocW     func(w uintptr) int32
	widgetAllocH     func(w uintptr) int32
	widgetQueueDraw  func(w uintptr)
	buttonNew        func(s string) uintptr
	buttonSetLabel   func(b uintptr, s string)
	labelNew         func(s string) uintptr
	labelSetText     func(l uintptr, s string)
	labelSetXalign   func(l uintptr, v float32)
	labelSetYalign   func(l uintptr, v float32)
	labelSetLineWrap func(l uintptr, v int32)
	eventBoxNew      func() uintptr
	entryNew         func() uintptr
	entrySetText     func(e uintptr, s string)
	entryGetText     func(e uintptr) string
	scrolledNew      func(h, v uintptr) uintptr
	textViewNew      func() uintptr
	textViewGetBuf   func(t uintptr) uintptr
	textViewSetWrap  func(t uintptr, mode int32)
	textBufSetText   func(b uintptr, s string, n int32)
	textBufGetBounds func(b, start, end uintptr)
	textBufGetText   func(b, start, end uintptr, hidden int32) uintptr
	cssNew           func() uintptr
	cssLoad          func(p uintptr, data string, n int, err uintptr) int32
	styleAddProvider func(ctx, p uintptr, prio uint32)
	styleAddClass    func(ctx uintptr, s string)
	signalConnect    func(inst uintptr, sig string, cb, data, destroy uintptr, flags int32) uint64
	timeoutAdd       func(ms uint32, cb, data uintptr) uint32
	sourceRemove     func(id uint32) int32
	idleAdd          func(cb, data uintptr) uint32
	gtkMain          func()
	gtkMainQuit      func()
	eventsPending    func() int32
	mainIteration    func() int32
	msgDialogNew     func(parent uintptr, flags, kind, buttons int32, format uintptr) uintptr
	msgDialogMarkup  func(d uintptr, s string)
	markupEscape     func(s string, n int) uintptr
	dialogRun        func(d uintptr) int32
	gFree            func(p uintptr)
	objectUnref      func(p uintptr)
	pixbufFromWindow func(w uintptr, x, y, wi, he int32) uintptr
	pixbufPixels     func(p uintptr) uintptr
	pixbufRowstride  func(p uintptr) int32
	pixbufChannels   func(p uintptr) int32
	pixbufWidth      func(p uintptr) int32
	pixbufHeight     func(p uintptr) int32
	cbBam, cbBamNhan uintptr
	cbDong, cbGio    uintptr
	cbIdle           uintptr
	mu               sync.Mutex
	viec             []func()
	dangChay         bool
}

type gtkNen struct{}

func taoGuiNen() guiNen { return gtkNen{} }

// gtkWidgets: số của phần tử -> phần tử (dữ liệu truyền qua tín hiệu GTK là số này).
var gtkWidgets = map[uintptr]*Widget{}

func (gtkNen) khoiTao() error {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return fmt.Errorf("không có màn hình (cần chạy trong môi trường đồ họa)")
	}
	h, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("máy chưa có thư viện GTK 3 (libgtk-3.so.0); cài gói libgtk-3-0")
	}
	var loi error
	nap := func(fp any, ten string) {
		if loi != nil {
			return
		}
		defer func() {
			if r := recover(); r != nil {
				loi = fmt.Errorf("thư viện GTK thiếu hàm %s", ten)
			}
		}()
		purego.RegisterLibFunc(fp, h, ten)
	}
	nap(&gtk.initCheck, "gtk_init_check")
	nap(&gtk.windowNew, "gtk_window_new")
	nap(&gtk.windowSetTitle, "gtk_window_set_title")
	nap(&gtk.windowSetDefSize, "gtk_window_set_default_size")
	nap(&gtk.windowResize, "gtk_window_resize")
	nap(&gtk.windowSetPos, "gtk_window_set_position")
	nap(&gtk.windowPresent, "gtk_window_present")
	nap(&gtk.fixedNew, "gtk_fixed_new")
	nap(&gtk.fixedPut, "gtk_fixed_put")
	nap(&gtk.fixedMove, "gtk_fixed_move")
	nap(&gtk.containerAdd, "gtk_container_add")
	nap(&gtk.widgetSetSize, "gtk_widget_set_size_request")
	nap(&gtk.widgetShowAll, "gtk_widget_show_all")
	nap(&gtk.widgetShow, "gtk_widget_show")
	nap(&gtk.widgetHide, "gtk_widget_hide")
	nap(&gtk.widgetDestroy, "gtk_widget_destroy")
	nap(&gtk.widgetStyleCtx, "gtk_widget_get_style_context")
	nap(&gtk.widgetGetWindow, "gtk_widget_get_window")
	nap(&gtk.widgetAllocW, "gtk_widget_get_allocated_width")
	nap(&gtk.widgetAllocH, "gtk_widget_get_allocated_height")
	nap(&gtk.widgetQueueDraw, "gtk_widget_queue_draw")
	nap(&gtk.buttonNew, "gtk_button_new_with_label")
	nap(&gtk.buttonSetLabel, "gtk_button_set_label")
	nap(&gtk.labelNew, "gtk_label_new")
	nap(&gtk.labelSetText, "gtk_label_set_text")
	nap(&gtk.labelSetXalign, "gtk_label_set_xalign")
	nap(&gtk.labelSetYalign, "gtk_label_set_yalign")
	nap(&gtk.labelSetLineWrap, "gtk_label_set_line_wrap")
	nap(&gtk.eventBoxNew, "gtk_event_box_new")
	nap(&gtk.entryNew, "gtk_entry_new")
	nap(&gtk.entrySetText, "gtk_entry_set_text")
	nap(&gtk.entryGetText, "gtk_entry_get_text")
	nap(&gtk.scrolledNew, "gtk_scrolled_window_new")
	nap(&gtk.textViewNew, "gtk_text_view_new")
	nap(&gtk.textViewGetBuf, "gtk_text_view_get_buffer")
	nap(&gtk.textViewSetWrap, "gtk_text_view_set_wrap_mode")
	nap(&gtk.textBufSetText, "gtk_text_buffer_set_text")
	nap(&gtk.textBufGetBounds, "gtk_text_buffer_get_bounds")
	nap(&gtk.textBufGetText, "gtk_text_buffer_get_text")
	nap(&gtk.cssNew, "gtk_css_provider_new")
	nap(&gtk.cssLoad, "gtk_css_provider_load_from_data")
	nap(&gtk.styleAddProvider, "gtk_style_context_add_provider")
	nap(&gtk.styleAddClass, "gtk_style_context_add_class")
	nap(&gtk.signalConnect, "g_signal_connect_data")
	nap(&gtk.timeoutAdd, "g_timeout_add")
	nap(&gtk.sourceRemove, "g_source_remove")
	nap(&gtk.idleAdd, "g_idle_add")
	nap(&gtk.gtkMain, "gtk_main")
	nap(&gtk.gtkMainQuit, "gtk_main_quit")
	nap(&gtk.eventsPending, "gtk_events_pending")
	nap(&gtk.mainIteration, "gtk_main_iteration")
	nap(&gtk.msgDialogNew, "gtk_message_dialog_new")
	nap(&gtk.msgDialogMarkup, "gtk_message_dialog_set_markup")
	nap(&gtk.markupEscape, "g_markup_escape_text")
	nap(&gtk.dialogRun, "gtk_dialog_run")
	nap(&gtk.gFree, "g_free")
	nap(&gtk.objectUnref, "g_object_unref")
	nap(&gtk.pixbufFromWindow, "gdk_pixbuf_get_from_window")
	nap(&gtk.pixbufPixels, "gdk_pixbuf_get_pixels")
	nap(&gtk.pixbufRowstride, "gdk_pixbuf_get_rowstride")
	nap(&gtk.pixbufChannels, "gdk_pixbuf_get_n_channels")
	nap(&gtk.pixbufWidth, "gdk_pixbuf_get_width")
	nap(&gtk.pixbufHeight, "gdk_pixbuf_get_height")
	if loi != nil {
		return loi
	}
	if gtk.initCheck(0, 0) == 0 {
		return fmt.Errorf("GTK không mở được màn hình")
	}
	gtk.cbBam = purego.NewCallback(func(w, data uintptr) uintptr {
		guiBam(gtkWidgets[data])
		return 0
	})
	gtk.cbBamNhan = purego.NewCallback(func(w, ev, data uintptr) uintptr {
		guiBam(gtkWidgets[data])
		return 1
	})
	gtk.cbDong = purego.NewCallback(func(w, data uintptr) uintptr {
		if c := gtkWidgets[data]; c != nil {
			gtkGiuKhoa(func() { guiDaDong(c) })
			delete(gtkWidgets, data)
		}
		return 0
	})
	gtk.cbGio = purego.NewCallback(func(data uintptr) uintptr {
		if data == 0 {
			// hẹn giờ kiểm tra Ctrl+C
			if guiDung() {
				gtk.gtkMainQuit()
				return 0
			}
			return 1
		}
		t, ok := gtkHenGio[data]
		if !ok {
			return 0
		}
		if guiHetGio(t.w, t.id) {
			return 1
		}
		delete(gtkHenGio, data)
		return 0
	})
	gtk.cbIdle = purego.NewCallback(func(data uintptr) uintptr {
		gtk.mu.Lock()
		viec := gtk.viec
		gtk.viec = nil
		gtk.mu.Unlock()
		for _, f := range viec {
			f()
		}
		return 0
	})
	return nil
}

// gtkGiuKhoa: chạy f khi đang giữ khóa toàn cục (sự kiện đến từ vòng sự kiện GTK).
func gtkGiuKhoa(f func()) {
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

type gtkGio struct {
	w  *Widget
	id uintptr
}

var (
	gtkHenGio  = map[uintptr]gtkGio{}
	gtkSoHenGo uintptr
	gtkSoCuaSo int
)

func (gtkNen) taoCuaSo(w *Widget) error {
	win := gtk.windowNew(0)
	if win == 0 {
		return fmt.Errorf("gtk_window_new lỗi")
	}
	fixed := gtk.fixedNew()
	gtk.containerAdd(win, fixed)
	w.nat, w.nat2 = win, fixed
	gtk.windowSetTitle(win, xoaNul(w.text))
	gtk.windowSetDefSize(win, int32(w.w), int32(w.h))
	gtk.windowSetPos(win, 1) // giữa màn hình
	gtkSoCuaSo++
	w.id = -gtkSoCuaSo
	key := gtkKhoa(w)
	gtkWidgets[key] = w
	gtk.signalConnect(win, "destroy", gtk.cbDong, key, 0, 0)
	gtkNen{}.kieu(w)
	return nil
}

// gtkKhoa: số đại diện cho phần tử khi truyền qua GTK (khác 0).
func gtkKhoa(w *Widget) uintptr {
	if w.kind == gdWindow {
		return uintptr(1<<30 + -w.id)
	}
	return uintptr(w.id)
}

func xoaNul(s string) string { return strings.ReplaceAll(s, "\x00", "") }

func (gtkNen) taoPhanTu(c *Widget) error {
	var ngoai uintptr // phần đặt vào khung của cửa sổ
	switch c.kind {
	case gdButton:
		c.nat = gtk.buttonNew(xoaNul(c.text))
		ngoai = c.nat
		gtk.signalConnect(c.nat, "clicked", gtk.cbBam, gtkKhoa(c), 0, 0)
	case gdLabel:
		c.nat = gtk.labelNew(xoaNul(c.text))
		gtk.labelSetXalign(c.nat, 0)
		if strings.Contains(c.text, "\n") {
			gtk.labelSetYalign(c.nat, 0)
			gtk.labelSetLineWrap(c.nat, 1)
		}
		box := gtk.eventBoxNew()
		gtk.containerAdd(box, c.nat)
		c.nat2 = box
		ngoai = box
		gtk.signalConnect(box, "button-press-event", gtk.cbBamNhan, gtkKhoa(c), 0, 0)
	case gdEdit:
		if c.h >= 60 {
			sw := gtk.scrolledNew(0, 0)
			tv := gtk.textViewNew()
			gtk.textViewSetWrap(tv, 2) // GTK_WRAP_WORD
			gtk.containerAdd(sw, tv)
			c.nat, c.nat2, c.nat3 = tv, sw, gtk.textViewGetBuf(tv)
			gtk.textBufSetText(c.nat3, xoaNul(c.text), -1)
			ngoai = sw
		} else {
			c.nat = gtk.entryNew()
			gtk.entrySetText(c.nat, xoaNul(c.text))
			ngoai = c.nat
		}
	}
	if c.nat == 0 {
		return fmt.Errorf("GTK không tạo được phần tử")
	}
	gtkWidgets[gtkKhoa(c)] = c
	gtk.widgetSetSize(ngoai, int32(c.w), int32(c.h))
	gtk.fixedPut(c.win.nat2, ngoai, int32(c.x), int32(c.y))
	gtkNen{}.kieu(c)
	if gui.running {
		gtk.widgetShowAll(ngoai)
	}
	return nil
}

// ngoai: phần GTK chứa phần tử (để đặt chỗ, ẩn hiện).
func gtkNgoai(c *Widget) uintptr {
	if c.nat2 != 0 && c.kind != gdWindow {
		return c.nat2
	}
	return c.nat
}

var gtkCSS = map[uintptr]uintptr{} // phần GTK -> bảng CSS riêng

func gtkDatCSS(wid uintptr, css string) {
	p := gtkCSS[wid]
	if p == 0 {
		p = gtk.cssNew()
		gtkCSS[wid] = p
		gtk.styleAddProvider(gtk.widgetStyleCtx(wid), p, 800)
	}
	gtk.cssLoad(p, css, -1, 0)
}

func (gtkNen) kieu(w *Widget) {
	if w.closed || w.nat == 0 {
		return
	}
	co := w.fontSize
	if co <= 0 {
		co = 15
	}
	chu := fmt.Sprintf("font-size: %dpx; font-family: sans-serif;", co)
	vien := "border: none;"
	if w.hasBorder && w.borderW > 0 {
		vien = fmt.Sprintf("border: %dpx solid %s;", w.borderW, mauCSS(w.border))
	}
	switch w.kind {
	case gdWindow:
		gtkDatCSS(w.nat, fmt.Sprintf("window { background-color: %s; }", mauCSS(w.bg)))
	case gdButton:
		gtkDatCSS(w.nat, fmt.Sprintf(`button { background-image: none; background-color: %s; color: %s; %s
 border-radius: 0; box-shadow: none; text-shadow: none; padding: 0; min-height: 0; min-width: 0; %s }
button:active { background-color: %s; } button:hover { background-image: none; }
button label { color: %s; %s }`, mauCSS(w.bg), mauCSS(w.fg), vien, chu, mauCSS(darker(w.bg, 15)), mauCSS(w.fg), chu))
	case gdLabel:
		nen := "background-color: transparent;"
		if w.hasBg {
			nen = "background-color: " + mauCSS(w.bg) + ";"
		}
		dem := 4
		if w.hasBorder || w.hasBg {
			dem = 8
		}
		gtkDatCSS(w.nat2, fmt.Sprintf("* { %s %s }", nen, vien))
		gtkDatCSS(w.nat, fmt.Sprintf("label { color: %s; %s padding-left: %dpx; padding-right: %dpx; }", mauCSS(w.fg), chu, dem, dem))
	case gdEdit:
		nen := mauCSS(w.bg)
		if w.nat3 != 0 {
			gtkDatCSS(w.nat, fmt.Sprintf("textview, textview text { background-color: %s; color: %s; %s }", nen, mauCSS(w.fg), chu))
			if w.hasBorder {
				gtkDatCSS(w.nat2, "* { "+vien+" }")
			}
		} else {
			gtkDatCSS(w.nat, fmt.Sprintf("entry { background-color: %s; background-image: none; color: %s; %s border-radius: 0; min-height: 0; %s }",
				nen, mauCSS(w.fg), chu, map[bool]string{true: vien, false: ""}[w.hasBorder]))
		}
	}
}

func (gtkNen) datChu(w *Widget) {
	s := xoaNul(w.text)
	switch w.kind {
	case gdWindow:
		gtk.windowSetTitle(w.nat, s)
	case gdButton:
		gtk.buttonSetLabel(w.nat, s)
	case gdLabel:
		gtk.labelSetText(w.nat, s)
	case gdEdit:
		if w.nat3 != 0 {
			gtk.textBufSetText(w.nat3, s, -1)
		} else {
			gtk.entrySetText(w.nat, s)
		}
	}
}

func (gtkNen) layChu(w *Widget) string {
	if w.nat3 == 0 {
		return gtk.entryGetText(w.nat)
	}
	var dau, cuoi [128]byte // GtkTextIter (80 byte trên máy 64 bit)
	gtk.textBufGetBounds(w.nat3, uintptr(unsafe.Pointer(&dau[0])), uintptr(unsafe.Pointer(&cuoi[0])))
	p := gtk.textBufGetText(w.nat3, uintptr(unsafe.Pointer(&dau[0])), uintptr(unsafe.Pointer(&cuoi[0])), 0)
	if p == 0 {
		return ""
	}
	s := chuoiC(p)
	gtk.gFree(p)
	return s
}

// chuoiC: chép chuỗi C (kết thúc bằng 0) ở địa chỉ p.
func chuoiC(p uintptr) string {
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(nil), p+uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), p)), n))
}

func (gtkNen) datCho(w *Widget) {
	if w.kind == gdWindow {
		gtk.windowSetDefSize(w.nat, int32(w.w), int32(w.h))
		gtk.windowResize(w.nat, int32(w.w), int32(w.h))
		return
	}
	n := gtkNgoai(w)
	gtk.widgetSetSize(n, int32(w.w), int32(w.h))
	gtk.fixedMove(w.win.nat2, n, int32(w.x), int32(w.y))
}

func (gtkNen) hien(w *Widget, co bool) {
	n := gtkNgoai(w)
	if co {
		gtk.widgetShowAll(n)
	} else {
		gtk.widgetHide(n)
	}
}

func (gtkNen) hienCuaSo(w *Widget) {
	gtk.widgetShowAll(w.nat)
	gtk.windowPresent(w.nat)
}

func (gtkNen) dongCuaSo(w *Widget) {
	if w.nat != 0 {
		gtk.widgetDestroy(w.nat)
	}
}

func (gtkNen) henGio(w *Widget, id uintptr, ms int) uintptr {
	gtkSoHenGo++
	k := gtkSoHenGo
	gtkHenGio[k] = gtkGio{w, id}
	return uintptr(gtk.timeoutAdd(uint32(ms), gtk.cbGio, k)) | k<<32
}

func (gtkNen) huyHenGio(t *guiTimer) {
	if k := t.nat >> 32; k != 0 {
		if _, ok := gtkHenGio[k]; ok {
			delete(gtkHenGio, k)
			gtk.sourceRemove(uint32(t.nat))
		}
	}
}

func (gtkNen) hopThoai(noiDung, tieuDe string, hoi bool) bool {
	kieu, nut := int32(0), int32(1) // GTK_MESSAGE_INFO, GTK_BUTTONS_OK
	if hoi {
		kieu, nut = 2, 4 // GTK_MESSAGE_QUESTION, GTK_BUTTONS_YES_NO
	}
	d := gtk.msgDialogNew(0, 2, kieu, nut, 0) // GTK_DIALOG_DESTROY_WITH_PARENT
	if d == 0 {
		return false
	}
	p := gtk.markupEscape(xoaNul(noiDung), -1)
	gtk.msgDialogMarkup(d, chuoiC(p))
	gtk.gFree(p)
	gtk.windowSetTitle(d, xoaNul(tieuDe))
	r := gtk.dialogRun(d)
	gtk.widgetDestroy(d)
	return r == -8 // GTK_RESPONSE_YES
}

func (gtkNen) chup(w *Widget, duong string) error {
	if w.closed {
		return fmt.Errorf("cửa sổ đã đóng")
	}
	for gtk.eventsPending() != 0 {
		gtk.mainIteration()
	}
	gw := gtk.widgetGetWindow(w.nat2)
	if gw == 0 {
		return fmt.Errorf("cửa sổ chưa hiện")
	}
	rong, cao := gtk.widgetAllocW(w.nat2), gtk.widgetAllocH(w.nat2)
	if rong <= 0 || cao <= 0 {
		return fmt.Errorf("cửa sổ chưa hiện")
	}
	pb := gtk.pixbufFromWindow(gw, 0, 0, rong, cao)
	if pb == 0 {
		return fmt.Errorf("không đọc được điểm ảnh")
	}
	defer gtk.objectUnref(pb)
	rw, rh := int(gtk.pixbufWidth(pb)), int(gtk.pixbufHeight(pb))
	hang, kenh := int(gtk.pixbufRowstride(pb)), int(gtk.pixbufChannels(pb))
	px := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), gtk.pixbufPixels(pb))), hang*(rh-1)+rw*kenh)
	img := image.NewRGBA(image.Rect(0, 0, rw, rh))
	for y := 0; y < rh; y++ {
		for x := 0; x < rw; x++ {
			o, d := y*hang+x*kenh, (y*rw+x)*4
			img.Pix[d], img.Pix[d+1], img.Pix[d+2], img.Pix[d+3] = px[o], px[o+1], px[o+2], 255
		}
	}
	f, err := os.Create(duong)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func (gtkNen) chayVong() {
	id := gtk.timeoutAdd(200, gtk.cbGio, 0)
	gtk.dangChay = true
	gtk.gtkMain()
	gtk.dangChay = false
	gtk.sourceRemove(id)
}

func (gtkNen) thoatVong() {
	if gtk.dangChay {
		gtk.gtkMainQuit()
	}
}

// goiTren: chạy f trên luồng giao diện (gọi từ luồng khác).
func (gtkNen) goiTren(f func()) {
	gtk.mu.Lock()
	gtk.viec = append(gtk.viec, f)
	gtk.mu.Unlock()
	gtk.idleAdd(gtk.cbIdle, 0)
}
