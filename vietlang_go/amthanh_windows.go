//go:build windows

package main

// Phát mẫu âm thanh trên Windows bằng waveOut (winmm.dll), không cần thư viện ngoài.

import (
	"errors"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	amWinmm             = syscall.NewLazyDLL("winmm.dll")
	amWaveOutOpen       = amWinmm.NewProc("waveOutOpen")
	amWaveOutPrepare    = amWinmm.NewProc("waveOutPrepareHeader")
	amWaveOutUnprepare  = amWinmm.NewProc("waveOutUnprepareHeader")
	amWaveOutWrite      = amWinmm.NewProc("waveOutWrite")
	amWaveOutReset      = amWinmm.NewProc("waveOutReset")
	amWaveOutClose      = amWinmm.NewProc("waveOutClose")
	amWaveOutGetErrText = amWinmm.NewProc("waveOutGetErrorTextW")
)

type amWaveFormat struct {
	formatTag      uint16
	channels       uint16
	samplesPerSec  uint32
	avgBytesPerSec uint32
	blockAlign     uint16
	bitsPerSample  uint16
	cbSize         uint16
}

type amWaveHdr struct {
	data          uintptr
	bufferLength  uint32
	bytesRecorded uint32
	user          uintptr
	flags         uint32
	loops         uint32
	next          uintptr
	reserved      uintptr
}

func amLoiWaveOut(r uintptr) error {
	var b [256]uint16
	amWaveOutGetErrText.Call(r, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	s := syscall.UTF16ToString(b[:])
	if s == "" {
		s = "mã lỗi " + strconv.Itoa(int(r))
	}
	return errors.New("không phát được âm thanh: " + s)
}

// amThanhPhat phát mẫu 16 bit xen kẽ các kênh, chờ phát xong. Ctrl+C dừng được.
func amThanhPhat(it *Interp, mau []int16, ch, tanSo int) error {
	if len(mau) == 0 {
		return nil
	}
	if err := amWinmm.Load(); err != nil {
		return errors.New("không tìm thấy winmm.dll")
	}
	wf := amWaveFormat{
		formatTag: 1, channels: uint16(ch), samplesPerSec: uint32(tanSo),
		avgBytesPerSec: uint32(tanSo * ch * 2), blockAlign: uint16(ch * 2), bitsPerSample: 16,
	}
	var hwo uintptr
	var loi error
	it.unblocked(func() {
		r, _, _ := amWaveOutOpen.Call(uintptr(unsafe.Pointer(&hwo)), 0xFFFFFFFF, uintptr(unsafe.Pointer(&wf)), 0, 0, 0)
		if r != 0 {
			loi = amLoiWaveOut(r)
			return
		}
		hdr := &amWaveHdr{data: uintptr(unsafe.Pointer(&mau[0])), bufferLength: uint32(len(mau) * 2)}
		co := unsafe.Sizeof(*hdr)
		if r, _, _ := amWaveOutPrepare.Call(hwo, uintptr(unsafe.Pointer(hdr)), co); r != 0 {
			loi = amLoiWaveOut(r)
		} else if r, _, _ := amWaveOutWrite.Call(hwo, uintptr(unsafe.Pointer(hdr)), co); r != 0 {
			loi = amLoiWaveOut(r)
		} else {
			// chờ phát xong (cờ WHDR_DONE do winmm đặt từ luồng khác)
			for atomic.LoadUint32(&hdr.flags)&1 == 0 {
				if atomic.LoadInt32(&it.stop) != 0 {
					amWaveOutReset.Call(hwo)
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			amWaveOutUnprepare.Call(hwo, uintptr(unsafe.Pointer(hdr)), co)
		}
		amWaveOutClose.Call(hwo)
	})
	runtime.KeepAlive(mau) // winmm đọc thẳng mảng mẫu cho tới khi phát xong
	return loi
}
