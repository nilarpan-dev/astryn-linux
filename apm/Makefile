.PHONY: build test sample clean

build:
	mkdir -p dist
	go build -trimpath -ldflags "-s -w" -o dist/apm ./cmd/apm

test:
	go test ./...

sample: build
	./scripts/test-apm.sh

clean:
	rm -rf dist
