//go:build freebsd || openbsd || netbsd

package gocam

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// The BSDs' ioctl numbers (sys/ioccom.h): IOC_OUT (the kernel writes, V4L2's
// read) and IOC_IN (V4L2's write) as the top bits, the size in 13 bits,
// then the group and the number. The V4L2 structures are Linux's
// (FreeBSD's webcamd, OpenBSD's and NetBSD's video(4)); only the numbers
// are made another way.
const (
	iocNone  = 0
	iocWrite = 1 // V4L2's _IOW: the kernel reads, IOC_IN
	iocRead  = 2 // V4L2's _IOR: the kernel writes, IOC_OUT

	bsdIOCParmMask = 0x1fff
	bsdIOCVoid     = 0x20000000
	bsdIOCOut      = 0x40000000
	bsdIOCIn       = 0x80000000
)

func ioc(dir, typ, nr, size uintptr) uintptr {
	var d uintptr
	if dir&iocRead != 0 {
		d |= bsdIOCOut
	}
	if dir&iocWrite != 0 {
		d |= bsdIOCIn
	}
	if d == 0 {
		d = bsdIOCVoid
	}
	return d | (size&bsdIOCParmMask)<<16 | typ<<8 | nr
}

// waitReadable waits until fd has a frame or timeout passes.
func waitReadable(fd int, timeout time.Duration) (bool, error) {
	pfd := struct {
		fd      int32
		events  int16
		revents int16
	}{fd: int32(fd), events: 0x1 /* POLLIN */}
	ms := int(timeout / time.Millisecond)
	n, _, errno := syscall.Syscall(syscall.SYS_POLL, uintptr(unsafe.Pointer(&pfd)), 1, uintptr(ms))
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

// setupMediaPipeline: the BSDs have no media controller (SoC camera
// pipelines are Linux's).
func setupMediaPipeline(int) (int, int, []uint32, error) {
	return 0, 0, nil, fmt.Errorf("no media controller on this system")
}

// errNoLink: no media pipelines here; ENOLINK is not every BSD's.
var errNoLink error = syscall.EPIPE
