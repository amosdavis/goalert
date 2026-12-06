//go:build !unix

package main

import "syscall"

// ptySysProcAttr returns nil on platforms without a controlling terminal.
// pty.Open reports pty.ErrUnsupported there, so the caller never asks for it.
func ptySysProcAttr() *syscall.SysProcAttr {
	return nil
}
