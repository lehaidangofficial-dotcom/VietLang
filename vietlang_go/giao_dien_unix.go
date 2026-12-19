//go:build linux || darwin

package main

// Giai đoạn 16: giao diện cửa sổ trên Linux (GTK 3) và macOS (Cocoa).
//
// Cùng các hàm, cùng cú pháp câu ("tạo nút ... màu đỏ") như bản Windows, cùng cách xếp
// phần tử và cùng màu mặc định. Phần dùng chung (đối tượng giao diện, xếp chỗ, màu, các
// hàm có sẵn) nằm ở file này; phần vẽ thật nằm ở giao_dien_gtk_linux.go và
// giao_dien_cocoa_darwin.go (gọi thẳng thư viện của hệ điều hành, không cần cài gì thêm
// ngoài thư viện giao diện có sẵn trên máy, vietlang vẫn là một file duy nhất).

import (
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
)

func init() {
	// GTK và Cocoa chỉ cho dùng giao diện trên luồng hệ điều hành đầu tiên.
	runtime.LockOSThread()
	extInstallers = append(extInstallers, installGUI)
}

const (
	gdWindow = iota
	gdButton
	gdLabel
	gdEdit
)

var gdKindNames = []string{"cửa_sổ", "nút", "nhãn", "ô_nhập"}

type Widget struct {
	kind             int
	id               int
	win              *Widget // cửa sổ chứa (nil nếu là cửa sổ)
	text             string
	x, y, w, h       int
	bg, fg, border   int32
	hasBg, hasBorder bool
	borderW          int
	fontSize         int
	onClick          Value
	closed           bool
	nextY            int  // cửa sổ: vị trí đặt phần tử kế tiếp (tự xếp)
	autoH            bool // cửa sổ: tự tăng chiều cao theo nội dung
	maxBottom        int
	children         []*Widget
	timers           map[uintptr]*guiTimer

	nat  uintptr // đối tượng của hệ điều hành (GtkWidget*, NSView*...)
	nat2 uintptr // đối tượng phụ (khung chứa, vùng chữ...)
	nat3 uintptr
}

type guiTimer struct {
	fn     Value
	repeat bool
	nat    uintptr
}

func (w *Widget) extType() string { return gdKindNames[w.kind] }
func (w *Widget) extStr(it *Interp) string {
	return fmt.Sprintf("<%s %q>", gdKindNames[w.kind], w.text)
}

// guiNen: phần vẽ thật của mỗi hệ điều hành. Mọi hàm chạy trên luồng giao diện.
type guiNen interface {
	khoiTao() error
	taoCuaSo(w *Widget) error
	taoPhanTu(c *Widget) error
	kieu(w *Widget) // áp màu, viền, cỡ chữ
	datChu(w *Widget)
	layChu(w *Widget) string
	datCho(w *Widget) // vị trí, cỡ (cửa sổ: cỡ)
	hien(w *Widget, co bool)
	hienCuaSo(w *Widget)
	dongCuaSo(w *Widget)
	henGio(w *Widget, id uintptr, ms int) uintptr
	huyHenGio(t *guiTimer)
	hopThoai(noiDung, tieuDe string, hoi bool) bool
	chup(w *Widget, duong string) error
	chayVong()  // vòng sự kiện, tới khi thoatVong
	thoatVong() // gọi trên luồng giao diện
	goiTren(f func())
}

var gui struct {
	ready     bool
	nen       guiNen
	windows   []*Widget
	byID      map[int]*Widget
	current   *Widget
	nextID    int
	openCount int
	holds     bool // luồng giao diện (chương trình chính) đang giữ khóa toàn cục
	running   bool
	err       interface{}
	timerSeq  uintptr
}

func (it *Interp) guiInit() {
	if gui.ready {
		return
	}
	if it != mainInterp {
		it.bfail("Giao diện chỉ tạo được trong chương trình chính, không tạo trong luồng phụ")
	}
	nen := taoGuiNen()
	if err := nen.khoiTao(); err != nil {
		it.bfail("Không mở được giao diện cửa sổ: %v", err)
	}
	gui.nen = nen
	gui.byID = map[int]*Widget{}
	gui.nextID = 100
	gui.holds = true
	gui.ready = true
}

// guiSend: luồng phụ gọi hàm giao diện: chạy hàm trên luồng giao diện và chờ (nhả khóa
// toàn cục trong lúc chờ, như bản Windows).
func (it *Interp) guiSend(f func()) {
	if it == mainInterp {
		f()
		return
	}
	it.unblocked(func() {
		xong := make(chan struct{})
		gui.nen.goiTren(func() {
			defer close(xong)
			f()
		})
		<-xong
	})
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
		if x.dai() == 3 {
			c := [3]int{}
			for i := range c {
				c[i] = it.needInt(x.lay(i, nil), name)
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

// mauCSS: màu dạng #rrggbb.
func mauCSS(c int32) string {
	return fmt.Sprintf("#%02x%02x%02x", c&255, (c>>8)&255, (c>>16)&255)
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
	if err := gui.nen.taoCuaSo(win); err != nil {
		it.bfail("Không tạo được cửa sổ: %v", err)
	}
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
	if err := gui.nen.taoPhanTu(c); err != nil {
		it.bfail("Không tạo được %s: %v", gdKindNames[kind], err)
	}
	gui.byID[c.id] = c
	win.children = append(win.children, c)
	return c
}

func (c *Widget) refresh() {
	if !c.closed && gui.nen != nil {
		gui.nen.kieu(c)
	}
}

// ---------------------------------------------------------------- sự kiện (phần vẽ gọi vào)
func guiCall(fn Value, args []Value) {
	if fn == nil || gui.err != nil {
		return
	}
	if !gui.holds {
		gil.Lock()
		gui.holds = true
		defer func() {
			gui.holds = false
			gil.Unlock()
		}()
	}
	defer func() {
		if r := recover(); r != nil {
			gui.err = r
			gui.nen.thoatVong()
		}
	}()
	mainInterp.call(fn, args, mainInterp.callLine)
}

// guiBam: phần tử c được bấm.
func guiBam(c *Widget) {
	if c != nil && !c.closed && c.kind != gdEdit && c.onClick != nil {
		guiCall(c.onClick, handlerArgs(c.onClick, c))
	}
}

// guiHetGio: hẹn giờ id của cửa sổ w tới lúc. Trả về true nếu còn lặp lại.
func guiHetGio(w *Widget, id uintptr) bool {
	t := w.timers[id]
	if t == nil {
		return false
	}
	if !t.repeat {
		delete(w.timers, id)
	}
	guiCall(t.fn, nil)
	return t.repeat && w.timers[id] == t && !w.closed
}

// guiDaDong: cửa sổ w đã bị đóng (người dùng bấm nút đóng hoặc đóng_cửa_sổ).
func guiDaDong(w *Widget) {
	if w == nil || w.closed {
		return
	}
	w.closed = true
	for _, c := range w.children {
		c.closed = true
		delete(gui.byID, c.id)
	}
	for id, t := range w.timers {
		gui.nen.huyHenGio(t)
		delete(w.timers, id)
	}
	gui.openCount--
	if gui.openCount <= 0 && gui.running {
		gui.nen.thoatVong()
	}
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
		gui.nen.datCho(w)
	}
	gui.nen.hienCuaSo(w)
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
	flushOut()
	gui.running = true
	gui.err = nil
	gui.holds = false
	gil.Unlock()
	gui.nen.chayVong()
	gil.Lock()
	gui.holds = true
	gui.running = false
	for _, w := range gui.windows {
		if !w.closed {
			gui.nen.dongCuaSo(w)
			guiDaDong(w)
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

// guiDung: vòng sự kiện hỏi định kỳ: người dùng bấm Ctrl+C thì thoát.
func guiDung() bool { return mainInterp != nil && atomic.LoadInt32(&mainInterp.stop) != 0 }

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
		}
	}
	if !w.closed {
		it.guiSend(func() { gui.nen.kieu(w) })
	}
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
			it.guiSend(func() {
				gui.nen.dongCuaSo(w)
				guiDaDong(w)
			})
		}
		return nil
	})
	reg("đặt_chữ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_chữ")
		w.text = it.toStr(a[1])
		if !w.closed {
			it.guiSend(func() { gui.nen.datChu(w) })
		}
		return nil
	})
	reg("lấy_chữ", 1, 1, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "lấy_chữ")
		if w.kind == gdEdit && !w.closed {
			var s string
			it.guiSend(func() { s = gui.nen.layChu(w) })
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
	reg("đặt_vị_trí", 3, 3, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_vị_trí")
		w.x, w.y = it.needInt(a[1], "đặt_vị_trí"), it.needInt(a[2], "đặt_vị_trí")
		if !w.closed && w.kind != gdWindow {
			it.guiSend(func() { gui.nen.datCho(w) })
		}
		return nil
	})
	reg("đặt_cỡ", 3, 3, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "đặt_cỡ")
		w.w, w.h = it.needInt(a[1], "đặt_cỡ"), it.needInt(a[2], "đặt_cỡ")
		if w.kind == gdWindow {
			w.autoH = false
		}
		if !w.closed {
			it.guiSend(func() { gui.nen.datCho(w) })
		}
		return nil
	})
	vis := func(name string, co bool) {
		reg(name, 1, 1, func(it *Interp, a []Value) Value {
			w := it.needWidget(a[0], name)
			if !w.closed {
				it.guiSend(func() { gui.nen.hien(w, co) })
			}
			return nil
		})
	}
	vis("hiện", true)
	vis("ẩn", false)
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
		t := &guiTimer{fn: a[2], repeat: repeat}
		w.timers[id] = t
		t.nat = gui.nen.henGio(w, id, max(ms, 1))
		return int64(id)
	})
	reg("hủy_hẹn_giờ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "hủy_hẹn_giờ")
		if w.kind != gdWindow {
			w = w.win
		}
		id := uintptr(it.needInt(a[1], "hủy_hẹn_giờ"))
		if t := w.timers[id]; t != nil {
			gui.nen.huyHenGio(t)
			delete(w.timers, id)
		}
		return nil
	})
	hop := func(name string, hoi bool) {
		reg(name, 1, 2, func(it *Interp, a []Value) Value {
			title := "VietLang"
			if len(a) > 1 && a[1] != nil {
				title = it.toStr(a[1])
			}
			if it != mainInterp {
				it.bfail("'%s' chỉ gọi được trong chương trình chính hoặc trong hàm xử lý sự kiện", name)
			}
			it.guiInit()
			r := gui.nen.hopThoai(it.toStr(a[0]), title, hoi)
			if hoi {
				return r
			}
			return nil
		})
	}
	hop("hộp_thoại", false)
	hop("hỏi_có_không", true)
	reg("chụp_cửa_sổ", 2, 2, func(it *Interp, a []Value) Value {
		w := it.needWidget(a[0], "chụp_cửa_sổ")
		if w.kind != gdWindow {
			w = w.win
		}
		p := it.needStr(a[1], "chụp_cửa_sổ")
		var err error
		it.guiSend(func() { err = gui.nen.chup(w, p) })
		if err != nil {
			it.bfail("Không chụp được cửa sổ: %v", err)
		}
		return nil
	})
	khongAm := func(it *Interp, a []Value) Value {
		it.bfail("'phát_âm_thanh' hiện chỉ có trên Windows; trên máy này dùng phát_mẫu(đọc_wav(\"tệp.wav\"))")
		return nil
	}
	reg("phát_âm_thanh", 1, 2, khongAm)
	reg("dừng_âm_thanh", 0, 0, func(it *Interp, a []Value) Value { return nil })
}
