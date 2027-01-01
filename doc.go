// Copyright 2026 The gogpu Authors
// SPDX-License-Identifier: MIT

// Package audio provides a Pure Go audio engine for cross-platform PCM
// audio output, WAV decoding, and multi-channel mixing.
//
// Platform drivers:
//   - Windows: WASAPI (Windows Audio Session API)
//   - Linux amd64 and arm64: PulseAudio or PipeWire via libpulse and Trogon Native
//   - macOS and iOS: Core Audio Queue Services via Trogon Native
//   - Android arm64: AAudio
//   - js/wasm: Web Audio
//   - FreeBSD amd64 and arm64: optional PulseAudio with gogpu_pulse
//   - Plan 9: optional Plan9Driver
//   - Other targets: NullDriver
//
// This package is part of the gogpu ecosystem (https://github.com/gogpu).
// For simple UI feedback sounds (button clicks, notifications), use
// gogpu/sound instead — a thin platform delegation layer.
package audio
