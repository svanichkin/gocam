//go:build (freebsd || openbsd || netbsd) && (amd64 || arm64 || riscv64)

package gocam

import "unsafe"

// Compile-time checks that the V4L2 structures have Linux's 64-bit layout,
// which the BSDs' V4L2 headers copy: the size is part of each ioctl
// number, so a mismatch would make every call fail with ENOTTY.
var (
	_ = [1]struct{}{}[unsafe.Sizeof(v4l2Capability{})-104]
	_ = [1]struct{}{}[unsafe.Sizeof(v4l2Format{})-208]
	_ = [1]struct{}{}[unsafe.Sizeof(v4l2FmtDesc{})-64]
	_ = [1]struct{}{}[unsafe.Sizeof(v4l2RequestBuffers{})-20]
	_ = [1]struct{}{}[unsafe.Sizeof(v4l2Buffer{})-88]
	_ = [1]struct{}{}[unsafe.Offsetof(v4l2Buffer{}.M)-64]
)
