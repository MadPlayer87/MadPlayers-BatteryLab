//go:build windows

package main

import (
	_ "embed"
	"unsafe"
)

//go:embed branding/header_dark.bgra
var headerDark []byte

//go:embed branding/header_light.bgra
var headerLight []byte

func drawBrand(dc uintptr, x, y int) bool {
	pixels := headerLight
	if dark {
		pixels = headerDark
	}
	if len(pixels) != 360*120*4 {
		return false
	}
	info := bitmapInfo{Size: 40, Width: 360, Height: -120, Planes: 1, BitCount: 32}
	ccall(gp("SetStretchBltMode"), dc, 4)
	result := ccall(gp("StretchDIBits"), dc, uintptr(x), uintptr(y), 264, 88,
		0, 0, 360, 120, uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00cc0020)
	return result != 0 && uint32(result) != 0xffffffff
}
