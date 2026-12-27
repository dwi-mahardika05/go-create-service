BINARY  := go-create-service
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
TARGETS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: build dist clean

build:
	go build -o $(BINARY) .

dist: clean
	@mkdir -p dist
	@for t in $(TARGETS); do \
		os=$${t%/*}; arch=$${t#*/}; \
		ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		name=$(BINARY)-$(VERSION)-$$os-$$arch; \
		echo "building $$name"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
			go build -trimpath -ldflags="-s -w" -o dist/$(BINARY)$$ext . || exit 1; \
		if [ "$$os" = "windows" ]; then \
			(cd dist && zip -q $$name.zip $(BINARY)$$ext); \
		else \
			tar -C dist -czf dist/$$name.tar.gz $(BINARY); \
		fi; \
		rm -f dist/$(BINARY) dist/$(BINARY).exe; \
	done
	@cd dist && (sha256sum * > checksums.txt 2>/dev/null || shasum -a 256 * > checksums.txt)

clean:
	rm -rf dist

.PHONY: build-all install

# Plain binaries for every OS in dist/ (no zip or tar needed).
build-all:
	bash build.sh

install:
	go install -trimpath .
