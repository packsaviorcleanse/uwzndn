// free signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2026 Oliver Sauer
// SPDX-License-Identifier: MIT

package cli

import "golang.org/x/sys/unix"

func isTerminalFD(fd int) bool {
	_, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	return err == nil
}
