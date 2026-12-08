//go:build windows

package main

import (
	"net"
	"syscall"
)

func enableBroadcast(c *net.UDPConn) error {
	r, e := c.SyscallConn()
	if e != nil {
		return e
	}
	var se error
	e = r.Control(func(fd uintptr) {
		se = syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
	})
	if e != nil {
		return e
	}
	return se
}
