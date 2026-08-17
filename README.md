# ptree-go

Render a process tree filtered by process name and depth. Reads `/proc` on Linux, matches names case-insensitively, and emits JSON with `--json`.

```
go run . --name node --depth 3
```

Build a binary with `go build -o ptree .`.
Run `go test ./...` before sending changes.
