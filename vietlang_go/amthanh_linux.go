//go:build linux

package main

// Phát mẫu âm thanh trên Linux qua ALSA (libasound.so.2, có sẵn trên hầu hết bản Linux có
// âm thanh), nạp lúc chạy nên không cần trình biên dịch C.

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

var amAlsa struct {
	once                                                  sync.Once
	loi                                                   error
	open, setParams, writei, recover, drain, drop, close_ uintptr
	strerror                                              uintptr
}

func amNapAlsa() error {
	amAlsa.once.Do(func() {
		h, err := purego.Dlopen("libasound.so.2", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			amAlsa.loi = errors.New("không tìm thấy thư viện âm thanh ALSA (libasound.so.2); hãy cài gói libasound2")
			return
		}
		lay := func(ten string) uintptr {
			p, err := purego.Dlsym(h, ten)
			if err != nil && amAlsa.loi == nil {
				amAlsa.loi = errors.New("thư viện ALSA thiếu hàm " + ten)
			}
			return p
		}
		amAlsa.open = lay("snd_pcm_open")
		amAlsa.setParams = lay("snd_pcm_set_params")
		amAlsa.writei = lay("snd_pcm_writei")
		amAlsa.recover = lay("snd_pcm_recover")
		amAlsa.drain = lay("snd_pcm_drain")
		amAlsa.drop = lay("snd_pcm_drop")
		amAlsa.close_ = lay("snd_pcm_close")
		amAlsa.strerror = lay("snd_strerror")
		// ALSA mặc định in lỗi thẳng ra màn hình (tiếng Anh); VietLang tự báo lỗi tiếng Việt
		// nên đặt hàm nhận lỗi không làm gì
		if p, err := purego.Dlsym(h, "snd_lib_error_set_handler"); err == nil {
			im := purego.NewCallback(func(file uintptr, line int32, fn uintptr, ma int32, mau uintptr) {})
			purego.SyscallN(p, im)
		}
	})
	return amAlsa.loi
}

func amLoiAlsa(viec string, ma uintptr) error {
	switch int32(ma) {
	case -2, -19: // ENOENT, ENODEV
		return errors.New(viec + ": máy không có thiết bị âm thanh")
	case -16: // EBUSY
		return errors.New(viec + ": thiết bị âm thanh đang được chương trình khác dùng")
	case -22: // EINVAL
		return errors.New(viec + ": thiết bị không hỗ trợ số kênh hoặc tần số mẫu này")
	}
	s := ""
	if p, _, _ := purego.SyscallN(amAlsa.strerror, ma); p != 0 {
		if t, ok := docChuoiC(p, false).(string); ok {
			s = " (" + t + ")"
		}
	}
	return errors.New(viec + s)
}

// amThanhPhat phát mẫu 16 bit xen kẽ các kênh qua thiết bị "default", chờ phát xong.
func amThanhPhat(it *Interp, mau []int16, ch, tanSo int) error {
	if len(mau) == 0 {
		return nil
	}
	if err := amNapAlsa(); err != nil {
		return err
	}
	var loi error
	it.unblocked(func() {
		ten := []byte("default\x00")
		var pcm uintptr
		// snd_pcm_open(&pcm, "default", SND_PCM_STREAM_PLAYBACK, 0)
		if r, _, _ := purego.SyscallN(amAlsa.open, uintptr(unsafe.Pointer(&pcm)), uintptr(unsafe.Pointer(&ten[0])), 0, 0); int32(r) < 0 {
			loi = amLoiAlsa("không mở được thiết bị phát âm thanh", r)
			return
		}
		defer purego.SyscallN(amAlsa.close_, pcm)
		// định dạng S16_LE (2), xen kẽ (3), cho đổi tần số mẫu, độ trễ 0,1 giây
		if r, _, _ := purego.SyscallN(amAlsa.setParams, pcm, 2, 3, uintptr(ch), uintptr(tanSo), 1, 100000); int32(r) < 0 {
			loi = amLoiAlsa("thiết bị không nhận cấu hình âm thanh này", r)
			return
		}
		n := len(mau) / ch
		const lo = 4096 // ghi từng đoạn để Ctrl+C dừng được nhanh
		for i := 0; i < n; {
			if atomic.LoadInt32(&it.stop) != 0 {
				purego.SyscallN(amAlsa.drop, pcm)
				return
			}
			k := min(lo, n-i)
			r, _, _ := purego.SyscallN(amAlsa.writei, pcm, uintptr(unsafe.Pointer(&mau[i*ch])), uintptr(k))
			if int64(r) < 0 {
				if r2, _, _ := purego.SyscallN(amAlsa.recover, pcm, r, 1); int32(r2) < 0 {
					loi = amLoiAlsa("lỗi khi phát âm thanh", r)
					return
				}
				continue
			}
			i += int(r)
		}
		purego.SyscallN(amAlsa.drain, pcm)
		runtime.KeepAlive(ten)
	})
	runtime.KeepAlive(mau)
	return loi
}
