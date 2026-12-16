// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2026 Oliver Sauer
// SPDX-License-Identifier: MIT

//go:build !darwin

package procinfo

import "errors"

func inspectNative(int) (Invocation, error) {
	return Invocation{}, errors.New("lossless process arguments are unavailable on this platform")
}
