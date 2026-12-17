package main

// Luồng (VietLang 1.2): chạy hàm song song, kênh truyền dữ liệu an toàn, khóa.
//
// Mô hình giống Python: có một khóa toàn cục (gil) bảo vệ bộ thông dịch, nên
// không bao giờ hỏng dữ liệu. Các luồng thay phiên nhau chạy; khi một luồng chờ
// (ngủ, nhận từ kênh, chờ mạng, đọc file...) thì luồng khác chạy thật sự song song.

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var gil sync.Mutex
var threadsOn int32   // > 0 khi đã từng tạo luồng (bật cơ chế nhường lượt)
var liveThreads int32 // số luồng phụ đang chạy
var mainInterp *Interp

// tick: mỗi ~200 bước thì nhường khóa cho luồng khác.
func (it *Interp) tick() {
	it.ticks++
	if it.ticks < 200 {
		return
	}
	it.ticks = 0
	if it != mainInterp && mainInterp != nil && atomic.LoadInt32(&mainInterp.stop) != 0 {
		atomic.StoreInt32(&it.stop, 1)
	}
	k := it.khoa()
	k.Unlock()
	runtime.Gosched()
	k.Lock()
}

// unblocked: chạy f (một việc chờ đợi) khi đã nhả khóa toàn cục.
// f không được đụng tới giá trị của chương trình VietLang.
func (it *Interp) unblocked(f func()) {
	k := it.khoa()
	k.Unlock()
	defer k.Lock()
	f()
}

// nhieuLuong: thế giới của it có nhiều luồng thay phiên (cần nhường lượt định kỳ).
// Luồng riêng (thế giới khác) chạy song song thật nên không tính.
func (it *Interp) nhieuLuong() bool {
	if it.tg == nil {
		return atomic.LoadInt32(&threadsOn) != 0
	}
	return atomic.LoadInt32(&it.tg.coLuong) != 0
}

// khoa: khóa của thế giới chứa bộ thông dịch này (chương trình chính: gil).
func (it *Interp) khoa() *sync.Mutex {
	if it.tg == nil {
		return &gil
	}
	return &it.tg.khoa
}

// ---------------------------------------------------------------- Luồng
type Thread struct {
	id     int64
	done   chan struct{}
	result Value
	err    *VietError
	errMsg string
	rieng  bool // luồng riêng (giai đoạn 6)
}

var threadSeq int64

func (t *Thread) extType() string { return "luồng" }
func (t *Thread) extStr(it *Interp) string {
	if t.rieng {
		return fmt.Sprintf("<luồng riêng %d>", t.id)
	}
	return fmt.Sprintf("<luồng %d>", t.id)
}

func (t *Thread) ten() string {
	if t.rieng {
		return fmt.Sprintf("luồng riêng %d", t.id)
	}
	return fmt.Sprintf("luồng %d", t.id)
}

func (it *Interp) spawn(f Value, args []Value) *Thread {
	switch f.(type) {
	case *Func, *Bound, *Builtin, *Class:
	default:
		it.bfail("'luồng' cần một hàm, nhưng gặp %s", loai(f))
	}
	child := it.newChild()
	t := &Thread{id: atomic.AddInt64(&threadSeq, 1), done: make(chan struct{})}
	if it.tg == nil {
		atomic.StoreInt32(&threadsOn, 1)
	} else {
		atomic.StoreInt32(&it.tg.coLuong, 1)
	}
	atomic.AddInt32(&liveThreads, 1)
	line := it.callLine
	k := it.khoa()
	go func() {
		k.Lock()
		defer func() {
			if r := recover(); r != nil {
				switch x := r.(type) {
				case *VietError:
					t.err = x
				case exitSignal:
					flushOut()
					k.Unlock()
					osExit(x.code)
				default:
					t.errMsg = fmt.Sprint(r)
				}
			}
			atomic.AddInt32(&liveThreads, -1)
			close(t.done)
			k.Unlock()
		}()
		t.result = child.call(f, args, line)
	}()
	return t
}

// newChild: bộ thông dịch con dùng chung biến toàn cục, có ngăn xếp riêng.
func (it *Interp) newChild() *Interp {
	return &Interp{
		root: it.root, globals: it.globals, baseDir: it.baseDir, modules: it.modules, tg: it.tg,
		curMod: it.curMod, argv: it.argv, vfs: it.vfs,
		astack: make([]Value, 1024),
	}
}

// ---------------------------------------------------------------- Kênh
type Channel struct {
	ch     chan Value
	closed int32
	mu     sync.Mutex
	chung  int32 // 1: kênh đã mang sang luồng riêng, giá trị gửi qua được chép
}

func (c *Channel) extType() string { return "kênh" }
func (c *Channel) extStr(it *Interp) string {
	return fmt.Sprintf("<kênh %d/%d>", len(c.ch), cap(c.ch))
}

// ---------------------------------------------------------------- Khóa
type Lock struct{ mu sync.Mutex }

func (l *Lock) extType() string          { return "khóa_luồng" }
func (l *Lock) extStr(it *Interp) string { return "<khóa_luồng>" }

func (it *Interp) needT(x Value, name string) *Thread {
	t, ok := x.(*Thread)
	if !ok {
		it.bfail("'%s' cần luồng, nhưng gặp %s", name, loai(x))
	}
	return t
}

func (it *Interp) needCh(x Value, name string) *Channel {
	c, ok := x.(*Channel)
	if !ok {
		it.bfail("'%s' cần kênh, nhưng gặp %s", name, loai(x))
	}
	return c
}

func (it *Interp) needLock(x Value, name string) *Lock {
	l, ok := x.(*Lock)
	if !ok {
		it.bfail("'%s' cần khóa_luồng, nhưng gặp %s", name, loai(x))
	}
	return l
}

func init() { extInstallers = append(extInstallers, installThreads) }

const deadlockMsg = "Chờ mãi mãi: không còn luồng nào khác có thể %s"

func installThreads(it *Interp, reg regFn) {
	reg("luồng", 1, -1, func(it *Interp, a []Value) Value {
		return it.spawn(a[0], append([]Value(nil), a[1:]...))
	})
	reg("chờ", 1, 2, func(it *Interp, a []Value) Value {
		t := it.needT(a[0], "chờ")
		timeout := -1.0
		if len(a) > 1 && a[1] != nil {
			f, ok := toFloat(a[1])
			if !ok {
				it.badArg("chờ")
			}
			timeout = f
		}
		finished := false
		it.unblocked(func() {
			var tc <-chan time.Time
			if timeout >= 0 {
				tc = time.After(time.Duration(timeout * float64(time.Second)))
			}
			for {
				select {
				case <-t.done:
					finished = true
					return
				case <-tc:
					return
				case <-time.After(50 * time.Millisecond):
					if it.stopped() {
						return
					}
				}
			}
		})
		if !finished {
			if it.stopped() {
				it.bfail("Chương trình bị dừng bởi người dùng")
			}
			return nil
		}
		if t.err != nil {
			it.bfail("Lỗi trong %s: %s", t.ten(), t.err.Error())
		}
		if t.errMsg != "" {
			it.bfail("Lỗi trong %s: %s", t.ten(), t.errMsg)
		}
		return t.result
	})
	reg("xong_chưa", 1, 1, func(it *Interp, a []Value) Value {
		t := it.needT(a[0], "xong_chưa")
		select {
		case <-t.done:
			return true
		default:
			return false
		}
	})
	reg("số_lõi_cpu", 0, 0, func(it *Interp, a []Value) Value {
		return int64(runtime.NumCPU())
	})

	reg("kênh", 0, 1, func(it *Interp, a []Value) Value {
		n := 0
		if len(a) > 0 && a[0] != nil {
			n = it.needInt(a[0], "kênh")
			if n < 0 {
				it.badArg("kênh")
			}
		}
		return &Channel{ch: make(chan Value, n)}
	})
	reg("gửi", 2, 2, func(it *Interp, a []Value) Value {
		c := it.needCh(a[0], "gửi")
		if atomic.LoadInt32(&c.closed) != 0 {
			it.bfail("Không thể gửi vào kênh đã đóng")
		}
		v := a[1]
		if atomic.LoadInt32(&c.chung) != 0 {
			v = it.chepRa(v, nil)
		}
		select {
		case c.ch <- v:
			return nil
		default:
		}
		res := 0 // 0 ok, 1 deadlock, 2 dừng, 3 đã đóng
		it.unblocked(func() {
			defer func() {
				if recover() != nil {
					res = 3
				}
			}()
			for {
				select {
				case c.ch <- v:
					return
				case <-time.After(100 * time.Millisecond):
					if it.stopped() {
						res = 2
						return
					}
					if atomic.LoadInt32(&liveThreads) == 0 && it == mainInterp {
						res = 1
						return
					}
				}
			}
		})
		switch res {
		case 1:
			it.bfail(deadlockMsg, "nhận từ kênh này")
		case 2:
			it.bfail("Chương trình bị dừng bởi người dùng")
		case 3:
			it.bfail("Không thể gửi vào kênh đã đóng")
		}
		return nil
	})
	reg("nhận", 1, 2, func(it *Interp, a []Value) Value {
		c := it.needCh(a[0], "nhận")
		timeout := -1.0
		if len(a) > 1 && a[1] != nil {
			f, ok := toFloat(a[1])
			if !ok {
				it.badArg("nhận")
			}
			timeout = f
		}
		select {
		case v := <-c.ch:
			return v
		default:
		}
		var v Value
		res := 0 // 0 có giá trị/kênh đóng, 1 deadlock, 2 dừng, 4 hết giờ
		it.unblocked(func() {
			var tc <-chan time.Time
			if timeout >= 0 {
				tc = time.After(time.Duration(timeout * float64(time.Second)))
			}
			for {
				select {
				case v = <-c.ch:
					return
				case <-tc:
					res = 4
					return
				case <-time.After(100 * time.Millisecond):
					if it.stopped() {
						res = 2
						return
					}
					if atomic.LoadInt32(&liveThreads) == 0 && it == mainInterp && len(c.ch) == 0 {
						res = 1
						return
					}
				}
			}
		})
		switch res {
		case 1:
			it.bfail(deadlockMsg, "gửi vào kênh này")
		case 2:
			it.bfail("Chương trình bị dừng bởi người dùng")
		}
		return v
	})
	reg("đóng_kênh", 1, 1, func(it *Interp, a []Value) Value {
		c := it.needCh(a[0], "đóng_kênh")
		c.mu.Lock()
		defer c.mu.Unlock()
		if atomic.CompareAndSwapInt32(&c.closed, 0, 1) {
			close(c.ch)
		}
		return nil
	})
	reg("kênh_đã_đóng", 1, 1, func(it *Interp, a []Value) Value {
		c := it.needCh(a[0], "kênh_đã_đóng")
		return atomic.LoadInt32(&c.closed) != 0 && len(c.ch) == 0
	})

	reg("khóa_luồng", 0, 0, func(it *Interp, a []Value) Value { return &Lock{} })
	reg("giữ_khóa", 1, 1, func(it *Interp, a []Value) Value {
		l := it.needLock(a[0], "giữ_khóa")
		if l.mu.TryLock() {
			return nil
		}
		it.unblocked(func() { l.mu.Lock() })
		return nil
	})
	reg("nhả_khóa", 1, 1, func(it *Interp, a []Value) Value {
		l := it.needLock(a[0], "nhả_khóa")
		if l.mu.TryLock() {
			l.mu.Unlock()
			it.bfail("'nhả_khóa': khóa này đang không bị giữ")
		}
		l.mu.Unlock()
		return nil
	})
	// với_khóa(k, hàm): giữ khóa, gọi hàm, luôn nhả khóa kể cả khi lỗi.
	reg("với_khóa", 2, 2, func(it *Interp, a []Value) Value {
		l := it.needLock(a[0], "với_khóa")
		if !l.mu.TryLock() {
			it.unblocked(func() { l.mu.Lock() })
		}
		defer l.mu.Unlock()
		return it.call(a[1], nil, it.callLine)
	})
}
