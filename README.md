# audio

TrogonEngine’s fork of [gogpu/audio](https://github.com/gogpu/audio) plays WAV files and mixes PCM streams in Go without cgo. For spatial audio, see [audio3d](https://github.com/TrogonEngine/audio3d).

## Use in Go

Use Go 1.25.5 or later.

```sh
go get github.com/trogonengine/audio@main
```

Import `github.com/trogonengine/audio` and open `audio.NewContext()`. Keep the context open while playing and close it when done.

- `ctx.PlayWAV(data)` converts mono or stereo WAV to the output rate and layout.
- `ctx.NewPlayer(reader).Play()` expects PCM that already matches both.

Run `go run ./examples/play_wav` from this checkout to play a [440 Hz tone](examples/play_wav/main.go).

## Output drivers

| Platform | Driver |
| --- | --- |
| [Windows](docs/wasapi.md) | WASAPI |
| macOS and [iOS](docs/ios.md) | Core Audio Queue Services |
| Linux amd64 and arm64 | `libpulse.so.0` with PulseAudio or PipeWire-Pulse |
| [Android](docs/android.md) | AAudio preview on arm64, API 29+ |
| [Browser](docs/webaudio.md) | Web Audio after user activation |
| [FreeBSD](docs/freebsd.md) and [Plan 9](docs/plan9.md) | Opt in to PulseAudio or `/dev/audio` respectively |

Other targets default to silence. Use [host callbacks](host/README.md) when your application owns the device, or `audio.WithDriver(&audio.NullDriver{})` for headless tests.

[Examples](examples) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)
