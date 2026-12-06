//go:build unix

package main

import "syscall"

// ptySysProcAttr returns the attributes that make the child its own session
// leader and attach the pty slave as its controlling terminal.
func ptySysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Setctty: true,
		Setsid:  true,
		Ctty:    3,
	}
}
