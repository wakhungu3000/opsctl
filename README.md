# opsctl

A small, extensible DevOps CLI written in Go (standard library only).

## Run
    go run . version
    go run . health https://example.com
    go run . health -timeout 2s https://example.com

## Build
    go build -o opsctl .
    GOOS=linux GOARCH=amd64 go build -o opsctl-linux .

## Add a command
Create `internal/command/yourcmd.go` with a struct implementing
Name(), Description(), Run(args), and an init() that calls Register(...).
No other file needs to change.
