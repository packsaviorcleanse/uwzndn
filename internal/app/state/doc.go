// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2026 Oliver Sauer
// SPDX-License-Identifier: MIT

// Package state owns the Canary app's private durable state, including paired
// devices, push subscriptions, redacted inbox records, attention cursors, and
// app-local delivery evidence. It serializes mutations to state.json; daemon
// runtime and policy state remain separate authorities.
package state
