# Check the public audio API

`apigolden` records exported signatures for Windows and Linux on amd64. Run from the repository root to detect changes to either API.

```sh
GOWORK=off go -C tools run ./apigolden -out apigolden/testdata/api_windows.txt
GOWORK=off go -C tools run ./apigolden -goos linux -out apigolden/testdata/api_unix.txt
git diff --exit-code tools/apigolden/testdata/
GOWORK=off go -C tools test ./apigolden
```

Review any diff as a public API change. The loader rejects incomplete results below the minimum counts in `contextFloors`.
