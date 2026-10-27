.PHONY: build

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o scriptman .

run: build
	./scriptman