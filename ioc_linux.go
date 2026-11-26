//go:build linux

package gocam

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// Linux's ioctl numbers: the direction in the top two bits, the size in 14
// bits under it, then the type and the number.
const (
	iocNRBits   = 8
	iocTypeBits = 8
	iocSizeBits = 14

	iocNRShift   = 0
	iocTypeShift = iocNRShift + iocNRBits
	iocSizeShift = iocTypeShift + iocTypeBits
	iocDirShift  = iocSizeShift + iocSizeBits
)

const (
	iocNone  = 0
	iocWrite = 1
	iocRead  = 2
)

func ioc(dir, typ, nr, size uintptr) uintptr {
	return (dir << iocDirShift) | (typ << iocTypeShift) | (nr << iocNRShift) | (size << iocSizeShift)
}

// waitReadable waits until fd has a frame or timeout passes.
func waitReadable(fd int, timeout time.Duration) (bool, error) {
	pfd := struct {
		fd      int32
		events  int16
		revents int16
	}{fd: int32(fd), events: 0x1 /* POLLIN */}
	ts := syscall.NsecToTimespec(int64(timeout))
	n, _, errno := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&pfd)), 1, uintptr(unsafe.Pointer(&ts)), 0, 0, 0)
	if errno != 0 {
		if errno == syscall.EINTR {
			return false, nil
		}
		return false, errno
	}
	if pfd.revents&(0x8|0x20) != 0 { // POLLERR, POLLNVAL
		return false, fmt.Errorf("device error (revents 0x%x)", pfd.revents)
	}
	return n > 0, nil
}

// errNoLink: STREAMON on a media pipeline not linked.
var errNoLink error = syscall.ENOLINK
