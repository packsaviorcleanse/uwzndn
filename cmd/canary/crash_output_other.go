// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2026 Oliver Sauer
// SPDX-License-Identifier: MIT

//go:build !darwin && !linux

package main

import "os"

// Without a dup2 the runtime's fatal output stays on the inherited stderr;
// Go-level writes through os.Stderr still reach the crash log.
func redirectStderr(*os.File) error { return nil }
