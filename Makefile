PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

.PHONY: dist test
dist:
	@mkdir -p dist
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "-s -w" -o dist/zoem-$$os-$$arch ./cmd/zoem || exit 1; \
		echo "dist/zoem-$$os-$$arch"; \
	done

test:
	go test -race ./...
