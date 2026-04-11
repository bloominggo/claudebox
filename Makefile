.PHONY: build build-all install test clean

build:
	go build -o build/claudebox ./cmd/claudebox

build-all:
	GOOS=linux   GOARCH=amd64 go build -o build/claudebox-linux-amd64   ./cmd/claudebox
	GOOS=linux   GOARCH=arm64 go build -o build/claudebox-linux-arm64   ./cmd/claudebox
	GOOS=darwin  GOARCH=amd64 go build -o build/claudebox-darwin-amd64  ./cmd/claudebox
	GOOS=darwin  GOARCH=arm64 go build -o build/claudebox-darwin-arm64  ./cmd/claudebox
	GOOS=windows GOARCH=amd64 go build -o build/claudebox-windows-amd64.exe ./cmd/claudebox
	GOOS=windows GOARCH=arm64 go build -o build/claudebox-windows-arm64.exe ./cmd/claudebox

install:
	go install ./cmd/claudebox

test:
	go test ./...

clean:
	rm -rf build/
