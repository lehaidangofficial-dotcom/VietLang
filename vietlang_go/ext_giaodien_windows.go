//go:build windows

package main

// Giao diện cửa sổ Windows (VietLang 1.2), viết thẳng bằng Win32 — không cần thư viện ngoài,
// vietlang.exe vẫn là một file duy nhất.

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"
)

func init() {
	// Cửa sổ Windows phải chạy trên một luồng hệ điều hành cố định.
	runtime.LockOSThread()
	extInstallers = append(extInstallers, installGUI)
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pGetWindowTextLenW  = user32.NewProc("GetWindowTextLengthW")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pSetTimer           = user32.NewProc("SetTimer")
	pKillTimer          = user32.NewProc("KillTimer")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pFillRect           = user32.NewProc("FillRect")
	pFrameRect          = user32.NewProc("FrameRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pPrintWindow        = user32.NewProc("PrintWindow")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pSetForegroundWin   = user32.NewProc("SetForegroundWindow")
	pPostMessageW       = user32.NewProc("PostMessageW")

	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pSetBkColor       = gdi32.NewProc("SetBkColor")
	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pGetDeviceCaps    = gdi32.NewProc("GetDeviceCaps")
	pCreateCompatDC   = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp  = gdi32.NewProc("CreateCompatibleBitmap")
	pGetDIBits        = gdi32.NewProc("GetDIBits")
	pDeleteDC         = gdi32.NewProc("DeleteDC")
	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pPlaySoundW       = winmm.NewProc("PlaySoundW")
)

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmDrawItem      = 0x002B
	wmSetFont       = 0x0030
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmCtlColorEdit  = 0x0133
	wsOverlappedWin = 0x00CF0000
	wsChild         = 0x40000000
	wsVisible       = 0x10000000
	wsBorder        = 0x00800000
	wsTabStop       = 0x00010000
	wsVScroll       = 0x00200000
	wsExClientEdge  = 0x00000200
	bsOwnerDraw     = 0x0B
	ssOwnerDraw     = 0x0D
	ssNotify        = 0x0100
	esAutoHScroll   = 0x0080
	esMultiline     = 0x0004
	esAutoVScroll   = 0x0040
	esWantReturn    = 0x1000
	odsSelected     = 0x0001
	dtCenter        = 0x01
	dtVCenter       = 0x04
	dtWordBreak     = 0x10
	dtSingleLine    = 0x20
	dtNoPrefix      = 0x800
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	private uint32
}

type winRect struct{ left, top, right, bottom int32 }

type drawItemStruct struct {
	ctlType    uint32
	ctlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   uintptr
	hDC        uintptr
	rcItem     winRect
	itemData   uintptr
}

// ---------------------------------------------------------------- Đối tượng giao diện
const (
	gdWindow = iota
	gdButton
	gdLabel
	gdEdit
)

var gdKindNames = []string{"cửa_sổ", "nút", "nhãn", "ô_nhập"}

type Widget struct {
	kind             int
	hwnd             uintptr
	id               int
	win              *Widget // cửa sổ chứa (nil nếu là cửa sổ)
	text             string
	x, y, w, h       int // đơn vị logic (chưa nhân DPI)
	bg, fg, border   int32
	hasBg, hasBorder bool
	borderW          int
	fontSize         int
	onClick          Value
	brush            uintptr
	closed           bool
	nextY            int  // cửa sổ: vị trí đặt phần tử kế tiếp (tự xếp)
	autoH            bool // cửa sổ: tự tăng chiều cao theo nội dung
	maxBottom        int
	children         []*Widget
	timers           map[uintptr]*guiTimer
}

type guiTimer struct {
	fn     Value
	repeat bool
}

func (w *Widget) extType() string { return gdKindNames[w.kind] }
func (w *Widget) extStr(it *Interp) string {
	return fmt.Sprintf("<%s %q>", gdKindNames[w.kind], w.text)
}

var gui struct {
	ready     bool
	dpi       int
	class     *uint16
	hinst     uintptr
	byHwnd    map[uintptr]*Widget
	byID      map[int]*Widget
	windows   []*Widget
	current   *Widget
	nextID    int
	openCount int
	fonts     map[int]uintptr
	holds     bool // luồng giao diện (chương trình chính) đang giữ khóa toàn cục; chỉ sai khi đang chờ trong vòng sự kiện
	running   bool
	err       interface{}
	timerSeq  uintptr
}

func sc(v int) int { return v * gui.dpi / 96 }

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}

func (it *Interp) guiInit() {
	if gui.ready {
		return
	}
	if it != mainInterp {
		it.bfail("Giao diện chỉ tạo được trong chương trình chính, không tạo trong luồng phụ")
	}
	pSetProcessDPIAware.Call()
	hdc, _, _ := pGetDC.Call(0)
	d, _, _ := pGetDeviceCaps.Call(hdc, 88) // LOGPIXELSX
	pReleaseDC.Call(0, hdc)
	gui.dpi = int(d)
	if gui.dpi <= 0 {
		gui.dpi = 96
	}
	gui.hinst, _, _ = pGetModuleHandleW.Call(0)
	gui.class = u16("VietLangCuaSo")
	cur, _, _ := pLoadCursorW.Call(0, 32512)
	wc := wndClassEx{style: 3, lpfnWndProc: syscall.NewCallback(guiWndProc), hInstance: gui.hinst,
		hCursor: cur, lpszClassName: gui.class}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		it.bfail("Không tạo được lớp cửa sổ: %v", err)
	}
	gui.byHwnd = map[uintptr]*Widget{}
	gui.byID = map[int]*Widget{}
	gui.fonts = map[int]uintptr{}
	gui.nextID = 100
	gui.holds = true // chương trình chính đang giữ khóa toàn cục
	gui.ready = true
}

func guiFont(size int) uintptr {
	if size <= 0 {
		size = 15
	}
	if f, ok := gui.fonts[size]; ok {
		return f
	}
	f, _, _ := pCreateFontW.Call(uintptr(uint32(int32(-sc(size)))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16("Segoe UI"))))
	gui.fonts[size] = f
	return f
}

// ---------------------------------------------------------------- màu
func (it *Interp) toColor(v Value, name string) int32 {
	switch x := v.(type) {
	case string:
		if c, ok := colorNames[normColorName(x)]; ok {
			return c
		}
		h := strings.TrimPrefix(strings.TrimSpace(x), "#")
		if len(h) == 6 {
			var r, g, b int
			if _, err := fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b); err == nil {
				return rgb(r, g, b)
			}
		}
	case *List:
		if len(x.items) == 3 {
			c := [3]int{}
			for i, e := range x.items {
				c[i] = it.needInt(e, name)
			}
			return rgb(c[0], c[1], c[2])
		}
	}
	it.bfail("'%s': màu không hợp lệ (dùng tên như \"đỏ\", \"xanh lá\", mã \"#ff8800\" hoặc [r, g, b])", name)
	return 0
}

func darker(c int32, pct int) int32 {
	r, g, b := int(c&255), int((c>>8)&255), int((c>>16)&255)
	f := func(v int) int { return v * (100 - pct) / 100 }
	return rgb(f(r), f(g), f(b))
}

// ---------------------------------------------------------------- tạo
func (it *Interp) newWindow(title string, w, h int) *Widget {
	it.guiInit()
	autoH := h <= 0
	if w <= 0 {
		w = 420
	}
	if h <= 0 {
		h = 120
	}
	win := &Widget{kind: gdWindow, text: title, w: w, h: h, bg: rgb(243, 244, 246), hasBg: true,
		nextY: 14, autoH: autoH, fontSize: 15, timers: map[uintptr]*guiTimer{}}
	rc := winRect{0, 0, int32(sc(w)), int32(sc(h))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), wsOverlappedWin, 0, 0)
	ww, wh := int(rc.right-rc.left), int(rc.bottom-rc.top)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int(sw)-ww)/2+len(gui.windows)*30, (int(sh)-wh)/2+len(gui.windows)*30
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(gui.class)), uintptr(unsafe.Pointer(u16(title))),
		wsOverlappedWin, uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), 0, 0, gui.hinst, 0)
	if hwnd == 0 {
		it.bfail("Không tạo được cửa sổ: %v", err)
	}
	win.hwnd = hwnd
	gui.byHwnd[hwnd] = win
	gui.windows = append(gui.windows, win)
	gui.openCount++
	gui.current = win
	return win
}

func (it *Interp) curWindow() *Widget {
	if gui.current == nil || gui.current.closed {
		it.newWindow("VietLang", 0, 0)
	}
	return gui.current
}

func (it *Interp) newControl(kind int, win *Widget, text string, x, y, w, h int) *Widget {
	it.guiInit()
	if win == nil {
		win = it.curWindow()
	}
	if win.closed {
		it.bfail("Cửa sổ đã đóng")
	}
	c := &Widget{kind: kind, win: win, text: text, borderW: 1, fontSize: win.fontSize}
	cw := win.w - 28
	switch kind {
	case gdButton:
		c.bg, c.fg, c.border, c.hasBg, c.hasBorder = rgb(229, 231, 235), rgb(17, 24, 39), rgb(156, 163, 175), true, true
		if w <= 0 {
			w = 140
		}
		if h <= 0 {
			h = 38
		}
	case gdLabel:
		c.fg = rgb(17, 24, 39)
		if w <= 0 {
			w = cw
		}
		if h <= 0 {
			lines := strings.Count(text, "\n") + 1
			h = 26 * lines
		}
	case gdEdit:
		c.bg, c.fg, c.hasBg = rgb(255, 255, 255), rgb(17, 24, 39), true
		if w <= 0 {
			w = cw
		}
		if h <= 0 {
			h = 30
		}
	}
	if x < 0 {
		x = 14
	}
	if y < 0 {
		y = win.nextY
		win.nextY += h + 10
	}
	c.x, c.y, c.w, c.h = x, y, w, h
	if b := y + h; b > win.maxBottom {
		win.maxBottom = b
	}
	gui.nextID++
	c.id = gui.nextID
	var cls string
	style := uintptr(wsChild | wsVisible)
	ex := uintptr(0)
	switch kind {
	case gdButton:
		cls, style = "BUTTON", style|bsOwnerDraw|wsTabStop
	case gdLabel:
		cls, style = "STATIC", style|ssOwnerDraw|ssNotify
	case gdEdit:
		cls, style, ex = "EDIT", style|wsTabStop|esAutoHScroll, wsExClientEdge
		if h >= 60 {
			style = uintptr(wsChild|wsVisible|wsTabStop|wsVScroll) | esMultiline | esAutoVScroll | esWantReturn
		}
	}
	hwnd, _, err := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16(cls))), uintptr(unsafe.Pointer(u16(text))),
		style, uintptr(sc(x)), uintptr(sc(y)), uintptr(sc(w)), uintptr(sc(h)), win.hwnd, uintptr(c.id), gui.hinst, 0)
	if hwnd == 0 {
		it.bfail("Không tạo được %s: %v", gdKindNames[kind], err)
	}
	c.hwnd = hwnd
	pSendMessageW.Call(hwnd, wmSetFont, guiFont(c.fontSize), 1)
	gui.byHwnd[hwnd] = c
	gui.byID[c.id] = c
	win.children = append(win.children, c)
	return c
}

func (c *Widget) refresh() {
	if c.hwnd != 0 && !c.closed {
		pInvalidateRect.Call(c.hwnd, 0, 1)
	}
}

// ---------------------------------------------------------------- vẽ
func fillRect(hdc uintptr, rc *winRect, color int32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(uint32(color)))
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(rc)), br)
	pDeleteObject.Call(br)
}

func drawWidget(d *drawItemStruct) {
	c := gui.byHwnd[d.hwndItem]
	if c == nil {
		return
	}
	rc := d.rcItem
	bg := c.win.bg
	if c.hasBg {
		bg = c.bg
	}
	if c.kind == gdButton && d.itemState&odsSelected != 0 {
		bg = darker(bg, 15)
	}
	fillRect(d.hDC, &rc, bg)
	if c.hasBorder && c.borderW > 0 {
		br, _, _ := pCreateSolidBrush.Call(uintptr(uint32(c.border)))
		r := rc
		for i := 0; i < sc(c.borderW); i++ {
			pFrameRect.Call(d.hDC, uintptr(unsafe.Pointer(&r)), br)
			r.left++
			r.top++
			r.right--
			r.bottom--
		}
		pDeleteObject.Call(br)
	}
	pSetBkMode.Call(d.hDC, 1)
	pSetTextColor.Call(d.hDC, uintptr(uint32(c.fg)))
	old, _, _ := pSelectObject.Call(d.hDC, guiFont(c.fontSize))
	tr := rc
	flags := uintptr(dtNoPrefix)
	if c.kind == gdButton {
		flags |= dtCenter | dtVCenter | dtSingleLine
	} else {
		pad := int32(sc(4))
		if c.hasBorder || c.hasBg {
			pad = int32(sc(8))
		}
		tr.left += pad
		tr.right -= pad
		if strings.Contains(c.text, "\n") {
			tr.top += int32(sc(3))
			flags |= dtWordBreak
		} else {
			flags |= dtVCenter | dtSingleLine
		}
	}
	t := utf16FromString(c.text)
	pDrawTextW.Call(d.hDC, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1), uintptr(unsafe.Pointer(&tr)), flags)
	pSelectObject.Call(d.hDC, old)
}

func utf16FromString(s string) []uint16 {
	u, _ := syscall.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
	return u
}

// ---------------------------------------------------------------- vòng sự kiện
func guiCall(fn Value, args []Value) {
	if fn == nil || gui.err != nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			gui.err = r
			pPostQuitMessage.Call(0)
		}
	}()
	mainInterp.call(fn, args, mainInterp.callLine)
}

func guiWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand, wmTimer, wmDrawItem, wmEraseBkgnd, wmCtlColorEdit, wmDestroy:
		if !gui.holds {
			gil.Lock()
			gui.holds = true
			defer func() {
				gui.holds = false
				gil.Unlock()
			}()
		}
		switch msg {
		case wmCommand:
			code := (wp >> 16) & 0xFFFF
			if c := gui.byID[int(wp&0xFFFF)]; c != nil && code == 0 && c.kind != gdEdit && c.onClick != nil {
				guiCall(c.onClick, handlerArgs(c.onClick, c))
				return 0
			}
		case wmTimer:
			if w := gui.byHwnd[hwnd]; w != nil {
				if t := w.timers[wp]; t != nil {
					if !t.repeat {
						pKillTimer.Call(hwnd, wp)
						delete(w.timers, wp)
					}
					guiCall(t.fn, nil)
					return 0
				}
			}
		case wmDrawItem:
			drawWidget((*drawItemStruct)(unsafe.Pointer(lp)))
			return 1
		case wmEraseBkgnd:
			if w := gui.byHwnd[hwnd]; w != nil && w.kind == gdWindow {
				var rc winRect
				pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
				fillRect(wp, &rc, w.bg)
				return 1
			}
		case wmCtlColorEdit:
			if c := gui.byHwnd[lp]; c != nil {
				pSetTextColor.Call(wp, uintptr(uint32(c.fg)))
				pSetBkColor.Call(wp, uintptr(uint32(c.bg)))
				if c.brush == 0 {
					c.brush, _, _ = pCreateSolidBrush.Call(uintptr(uint32(c.bg)))
				}
				return c.brush
			}
		case wmDestroy:
			if w := gui.byHwnd[hwnd]; w != nil && w.kind == gdWindow && !w.closed {
				w.closed = true
				for _, c := range w.children {
					c.closed = true
					delete(gui.byHwnd, c.hwnd)
					delete(gui.byID, c.id)
					if c.brush != 0 {
						pDeleteObject.Call(c.brush)
					}
				}
				delete(gui.byHwnd, hwnd)
				gui.openCount--
				if gui.openCount <= 0 && gui.running {
					pPostQuitMessage.Call(0)
				}
			}
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

func (it *Interp) showWindow(w *Widget) {
	if w.closed {
		return
	}
	if w.autoH {
		need := w.maxBottom + 14
		if need < 120 {
			need = 120
		}
		w.h = need
		rc := winRect{0, 0, int32(sc(w.w)), int32(sc(w.h))}
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), wsOverlappedWin, 0, 0)
		pSetWindowPos.Call(w.hwnd, 0, 0, 0, uintptr(rc.right-rc.left), uintptr(rc.bottom-rc.top), 0x0002|0x0004) // NOMOVE|NOZORDER
	}
	pShowWindow.Call(w.hwnd, 5)
	pUpdateWindow.Call(w.hwnd)
}

// runGUI: hiện mọi cửa sổ và chạy vòng sự kiện tới khi đóng hết cửa sổ.
func (it *Interp) runGUI() {
	if !gui.ready || gui.openCount <= 0 {
		return
	}
	if it != mainInterp {
		it.bfail("'chạy_giao_diện' chỉ gọi được trong chương trình chính")
	}
	if gui.running {
		return
	}
	for _, w := range gui.windows {
		it.showWindow(w)
	}
	if n := len(gui.windows); n > 0 {
		pSetForegroundWin.Call(gui.windows[n-1].hwnd)
	}
	flushOut()
	gui.running = true
	gui.err = nil
	stopTimer, _, _ := pSetTimer.Call(0, 0, 200, 0)
	var m winMsg
	gui.holds = false
	gil.Unlock()
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if m.hwnd == 0 && m.message == wmTimer && atomic.LoadInt32(&it.stop) != 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	gil.Lock()
	gui.holds = true
	pKillTimer.Call(0, stopTimer)
	gui.running = false
	for _, w := range gui.windows {
		if !w.closed {
			pDestroyWindow.Call(w.hwnd)
		}
	}
	gui.windows = nil
	gui.current = nil
	gui.openCount = 0
	if e := gui.err; e != nil {
		gui.err = nil
		panic(e)
	}
	if it.stopped() {
		it.bfail("Chương trình bị dừng bởi người dùng")
	}
}

// guiPending: còn cửa sổ chưa chạy (chương trình chính kết thúc thì tự hiện ra).
func guiPending() bool { return gui.ready && gui.openCount > 0 && !gui.running }

// ---------------------------------------------------------------- đăng ký hàm
func (it *Interp) needWidget(v Value, name string) *Widget {
	w, ok := v.(*Widget)
	if !ok {
		it.bfail("'%s' cần cửa sổ, nút, nhãn hoặc ô nhập, nhưng gặp %s", name, loai(v))
	}
	return w
}

func (it *Interp) optWindow(v Value, name string) *Widget {
	if v == nil {
		return nil
	}
	w := it.needWidget(v, name)
	if w.kind != gdWindow {
		it.bfail("'%s' cần cửa sổ ở tham số đầu", name)
	}
	return w
}

func optIntArg(it *Interp, a []Value, i int, name string, def int) int {
	if i < len(a) && a[i] != nil {
		return it.needInt(a[i], name)
	}
	return def
}

// gọi hàm Win32 có thể gửi thông điệp sang luồng giao diện: luồng phụ phải nhả khóa toàn cục.
func (it *Interp) guiSend(f func()) {
	if it != mainInterp {
		it.unblocked(f)
		return
	}
	f()
}

func (it *Interp) applyOptions(w *Widget, d *Dict) {
	if d == nil {
		return
	}
	for i, k := range d.keys {
		v := d.vals[i]
		if v == nil {
			continue
		}
		switch normColorName(it.toStr(k)) {
		case "mau", "nen":
			if w.kind == gdWindow {
				w.bg = it.toColor(v, "màu")
			} else {
				w.bg, w.hasBg = it.toColor(v, "màu"), true
			}
		case "mau_chu", "chu":
			w.fg = it.toColor(v, "màu chữ")
		case "vien":
			w.border, w.hasBorder = it.toColor(v, "viền"), true
		case "day", "day_vien":
			w.borderW = it.needInt(v, "dày")
		case "co_chu", "co":
			w.fontSize = it.needInt(v, "cỡ chữ")
			if w.hwnd != 0 {
				f := guiFont(w.fontSize)
				it.guiSend(func() { pSendMessageW.Call(w.hwnd, wmSetFont, f, 1) })
			}
		}
	}
	if w.brush != 0 {
		pDeleteObject.Call(w.brush)
		w.brush = 0
	}
	w.refresh()
}

func installGUI(it *Interp, reg regFn) {
	reg("cửa_sổ", 0, 3, func(it *Interp, a []Value) Value {
		title := "VietLang"
		if len(a) > 0 && a[0] != nil {
			title = it.toStr(a[0])
		}
		return it.newWindow(title, optIntArg(it, a, 1, "cửa_sổ", 0), optIntArg(it, a, 2, "cửa_sổ", 0))
	})
	mk := func(name string, kind int) {
		// nút(cửa_sổ, chữ, x, y, rộng, cao) — cửa_sổ có thể là rỗng (dùng cửa sổ vừa tạo)
		reg(name, 1, 6, func(it *Interp, a []Value) Value {
			win := it.optWindow(a[0], name)
			text := ""
			if len(a) > 1 && a[1] != nil {
				text = it.toStr(a[1])
			}
			return it.newControl(kind, win, text, optIntArg(it, a, 2, name, -1), optIntArg(it, a, 3, name, -1),
				optIntArg(it, a, 4, name, 0), optIntArg(it, a, 5, name, 0))
		})
	}
	mk("nút", gdButton)
	mk("nhãn_chữ", gdLabel)
	mk("ô_nhập", gdEdit)

	// _gd_tạo(loại, chữ, tùy_chọn): dùng cho câu "tạo nút ..."
	reg("_gd_tạo", 3, 3, func(it *Interp, a []Value) Value {
		kind := it.needStr(a[0], "tạo")
		text := ""
		if a[1] != nil {
			text = it.toStr(a[1])
		}
		opts, _ := a[2].(*Dict)
		get := func(k string, def int) int {
			if opts != nil {
				if v, ok, _ := opts.get(k); ok && v != nil {
					return it.needInt(v, k)
				}
			}
			return def
		}
		var w *Widget
		switch kind {
		case "cửa_sổ":
			w = it.newWindow(text, get("rộng", 0), get("cao", 0))
		case "nút", "nhãn", "ô_nhập":
			k := map[string]int{"nút": gdButton, "nhãn": gdLabel, "ô_nhập": gdEdit}[kind]
			x, y := get("x", -1), get("y", -1)
			if opts != nil {
				if v, ok, _ := opts.get("cạnh"); ok && truthy(v) && x < 0 {
					// đặt bên cạnh phần tử vừa tạo, cùng hàng
					if win := it.curWindow(); len(win.children) > 0 {
						p := win.children[len(win.children)-1]
						x, y = p.x+p.w+10, p.y
					}
				}
			}
			w = it.newControl(k, nil, text, x, y, get("rộng", 0), get("cao", 0))
		default:
			it.bfail("Không biết tạo '%s'", kind)
		}
		it.applyOptions(w, opts)
		return w
	})
	// _gd_tìm(loại, chữ): tìm phần tử theo chữ hiển thị (cửa sổ mới nhất trước)
	reg("_gd_tìm", 2, 2, func(it *Interp, a []Value) Value {
		kind, text := it.needStr(a[0], "tìm"), it.toStr(a[1])
		for i := len(gui.windows) - 1; i >= 0; i-- {
			w := gui.windows[i]
			if kind == "cửa_sổ" && w.text == text {
				return w
			}
			for j := len(w.children) - 1; j >= 0; j-- {
				c := w.children[j]
				if gdKindNames[c.kind] == kind && c.text == text {
					return c
				}
			}
		}
		it.bfail("Không tìm thấy %s \"%s\" (hãy tạo trước, hoặc đặt tên bằng 'là tên')", strings.ReplaceAll(kind, "_", " "), text)
		return nil
	})
	reg("khi_bấm", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "khi_bấm")
		switch a[1].(type) {
		case *Func, *Bound, *Builtin:
		default:
			it.bfail("'khi_bấm' cần một hàm")
		}
		w.onClick = a[1]
		return nil
	})
	reg("bấm", 1, 1, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "bấm")
		if w.onClick != nil {
			it.call(w.onClick, handlerArgs(w.onClick, w), it.callLine)
		}
		return nil
	})
	reg("chạy_giao_diện", 0, 0, func(it *Interp, a []Value) Value {
		it.runGUI()
		return nil
	})
	reg("đóng_cửa_sổ", 0, 1, func(it *Interp, a []Value) Value {
		var w *Widget
		if len(a) > 0 && a[0] != nil {
			w = it.needWidget(a[0], "đóng_cửa_sổ")
			if w.kind != gdWindow {
				w = w.win
			}
		} else {
			w = gui.current
		}
		if w != nil && !w.closed {
			if it != mainInterp {
				pPostMessageW.Call(w.hwnd, wmClose, 0, 0) // chỉ luồng giao diện được hủy cửa sổ
			} else {
				pDestroyWindow.Call(w.hwnd)
			}
		}
		return nil
	})
	reg("đặt_chữ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_chữ")
		w.text = it.toStr(a[1])
		if w.closed {
			return nil
		}
		if w.kind == gdWindow || w.kind == gdEdit {
			p := u16(w.text)
			it.guiSend(func() { pSetWindowTextW.Call(w.hwnd, uintptr(unsafe.Pointer(p))) })
		} else {
			w.refresh()
		}
		return nil
	})
	reg("lấy_chữ", 1, 1, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "lấy_chữ")
		if w.kind == gdEdit && !w.closed {
			var s string
			it.guiSend(func() {
				n, _, _ := pGetWindowTextLenW.Call(w.hwnd)
				buf := make([]uint16, n+1)
				pGetWindowTextW.Call(w.hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
				s = syscall.UTF16ToString(buf)
			})
			w.text = strings.ReplaceAll(s, "\r\n", "\n")
		}
		return w.text
	})
	reg("đặt_màu", 2, 2, func(it *Interp, a []Value) Value {
		it.applyOptions(it.needWidget(a[0], "đặt_màu"), mkDict("màu", a[1]))
		return nil
	})
	reg("đặt_màu_chữ", 2, 2, func(it *Interp, a []Value) Value {
		it.applyOptions(it.needWidget(a[0], "đặt_màu_chữ"), mkDict("màu_chữ", a[1]))
		return nil
	})
	reg("đặt_viền", 2, 3, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_viền")
		d := mkDict("viền", a[1])
		if len(a) > 2 {
			d.set("dày", a[2])
		}
		it.applyOptions(w, d)
		return nil
	})
	reg("đặt_cỡ_chữ", 2, 2, func(it *Interp, a []Value) Value {
		it.applyOptions(it.needWidget(a[0], "đặt_cỡ_chữ"), mkDict("cỡ_chữ", a[1]))
		return nil
	})
	move := func(w *Widget) {
		if w.closed || w.kind == gdWindow {
			return
		}
		it2 := w
		pMoveWindow.Call(it2.hwnd, uintptr(sc(w.x)), uintptr(sc(w.y)), uintptr(sc(w.w)), uintptr(sc(w.h)), 1)
	}
	reg("đặt_vị_trí", 3, 3, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_vị_trí")
		w.x, w.y = it.needInt(a[1], "đặt_vị_trí"), it.needInt(a[2], "đặt_vị_trí")
		it.guiSend(func() { move(w) })
		return nil
	})
	reg("đặt_cỡ", 3, 3, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_cỡ")
		w.w, w.h = it.needInt(a[1], "đặt_cỡ"), it.needInt(a[2], "đặt_cỡ")
		if w.kind == gdWindow {
			w.autoH = false
			rc := winRect{0, 0, int32(sc(w.w)), int32(sc(w.h))}
			pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), wsOverlappedWin, 0, 0)
			it.guiSend(func() {
				pSetWindowPos.Call(w.hwnd, 0, 0, 0, uintptr(rc.right-rc.left), uintptr(rc.bottom-rc.top), 0x0002|0x0004)
			})
			return nil
		}
		it.guiSend(func() { move(w) })
		return nil
	})
	vis := func(name string, show uintptr) {
		reg(name, 1, 1, func(it *Interp, a []Value) Value {
			w := it.needWidget(a[0], name)
			if !w.closed {
				it.guiSend(func() { pShowWindow.Call(w.hwnd, show) })
			}
			return nil
		})
	}
	vis("hiện", 5)
	vis("ẩn", 0)
	reg("hẹn_giờ", 3, 4, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "hẹn_giờ")
		if w.kind != gdWindow {
			w = w.win
		}
		if it != mainInterp {
			it.bfail("'hẹn_giờ' chỉ gọi được trong chương trình chính hoặc trong hàm xử lý sự kiện")
		}
		ms := it.needInt(a[1], "hẹn_giờ")
		repeat := len(a) > 3 && truthy(a[3])
		gui.timerSeq++
		id := gui.timerSeq
		w.timers[id] = &guiTimer{fn: a[2], repeat: repeat}
		pSetTimer.Call(w.hwnd, id, uintptr(ms), 0)
		return int64(id)
	})
	reg("hủy_hẹn_giờ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "hủy_hẹn_giờ")
		if w.kind != gdWindow {
			w = w.win
		}
		id := uintptr(it.needInt(a[1], "hủy_hẹn_giờ"))
		pKillTimer.Call(w.hwnd, id)
		delete(w.timers, id)
		return nil
	})
	reg("hộp_thoại", 1, 2, func(it *Interp, a []Value) Value {
		title := "VietLang"
		if len(a) > 1 && a[1] != nil {
			title = it.toStr(a[1])
		}
		pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(it.toStr(a[0])))), uintptr(unsafe.Pointer(u16(title))), 0x40)
		return nil
	})
	reg("hỏi_có_không", 1, 2, func(it *Interp, a []Value) Value {
		title := "VietLang"
		if len(a) > 1 && a[1] != nil {
			title = it.toStr(a[1])
		}
		r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(it.toStr(a[0])))), uintptr(unsafe.Pointer(u16(title))), 0x24)
		return r == 6
	})
	reg("chụp_cửa_sổ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "chụp_cửa_sổ")
		if w.kind != gdWindow {
			w = w.win
		}
		p := it.needStr(a[1], "chụp_cửa_sổ")
		if err := captureWindow(w.hwnd, p); err != nil {
			it.bfail("Không chụp được cửa sổ: %v", err)
		}
		return nil
	})
	reg("phát_âm_thanh", 1, 2, func(it *Interp, a []Value) Value {
		p := it.needStr(a[0], "phát_âm_thanh")
		flags := uintptr(0x20000 | 0x1 | 0x2) // FILENAME | ASYNC | NODEFAULT
		if len(a) > 1 && truthy(a[1]) {
			flags |= 0x8 // LOOP
		}
		r, _, _ := pPlaySoundW.Call(uintptr(unsafe.Pointer(u16(p))), 0, flags)
		if r == 0 {
			it.bfail("Không phát được '%s' (chỉ hỗ trợ file .wav)", p)
		}
		return nil
	})
	reg("dừng_âm_thanh", 0, 0, func(it *Interp, a []Value) Value {
		pPlaySoundW.Call(0, 0, 0)
		return nil
	})
}

func captureWindow(hwnd uintptr, path string) error {
	var rc winRect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.right), int(rc.bottom)
	if w <= 0 || h <= 0 {
		return fmt.Errorf("cửa sổ chưa hiện")
	}
	hdc, _, _ := pGetDC.Call(hwnd)
	defer pReleaseDC.Call(hwnd, hdc)
	mem, _, _ := pCreateCompatDC.Call(hdc)
	defer pDeleteDC.Call(mem)
	bmp, _, _ := pCreateCompatBmp.Call(hdc, uintptr(w), uintptr(h))
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(mem, bmp)
	pPrintWindow.Call(hwnd, mem, 1|2)
	pSelectObject.Call(mem, old)
	type bih struct {
		size          uint32
		width, height int32
		planes, bits  uint16
		compression   uint32
		sizeImage     uint32
		xppm, yppm    int32
		clrUsed       uint32
		clrImportant  uint32
	}
	hdr := bih{size: 40, width: int32(w), height: int32(-h), planes: 1, bits: 32}
	buf := make([]byte, w*h*4)
	pGetDIBits.Call(mem, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&hdr)), 0)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = buf[i*4+2], buf[i*4+1], buf[i*4], 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// handlerArgs: hàm xử lý có thể nhận phần tử được bấm (hàm(nút) ...) hoặc không (hàm() ...).
func handlerArgs(fn Value, w *Widget) []Value {
	switch f := fn.(type) {
	case *Func:
		if len(f.params) == 0 {
			return nil
		}
	case *Bound:
		if len(f.fn.params) == 0 {
			return nil
		}
	}
	return []Value{w}
}
