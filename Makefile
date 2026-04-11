.PHONY: build build-all install test clean

# VERSION defaults to "dev" for local builds.
# Override with: make build VERSION=v1.0.0
# The GitHub Actions release workflow sets this automatically from the git tag.
VERSION ?= dev

LDFLAGS = -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o build/claudebox ./cmd/claudebox

build-all:
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o build/claudebox-linux-amd64       ./cmd/claudebox
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o build/claudebox-linux-arm64       ./cmd/claudebox
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o build/claudebox-windows-amd64.exe ./cmd/claudebox
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o build/claudebox-windows-arm64.exe ./cmd/claudebox

install:
	go install $(LDFLAGS) ./cmd/claudebox

test:
	go test ./...

clean:
	rm -rf build/
