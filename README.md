# Trogon Audio

Play WAV files and stream PCM audio from Go without cgo.

**Requirements:** Go 1.25.5 or newer

Native builds require [Trogon Go](https://github.com/TrogonEngine/trogon-go/tree/236ccc7ed9e2e141f4d59c4b33043469541f84d8/trogon) for `runtime/native`. Run `./trogon/build.bash` in the fork, then use its `trogon/go` launcher with `GOWORK=off` in this module. The launcher disables cgo.

[Get started](GETTING_STARTED.md)
