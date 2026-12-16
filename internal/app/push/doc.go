// free signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2026 Oliver Sauer
// SPDX-License-Identifier: MIT

// Package push validates app-owned subscriptions and sends redacted Web Push
// payloads. It classifies transport outcomes for the app's durable delivery
// ledgers but does not decide alert eligibility or retain delivery state.
package push
