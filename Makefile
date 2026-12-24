.PHONY: build run test vet

build:
	go build -o bin/seikogw ./cmd/seikogw

run:
	go run ./cmd/seikogw

test:
	go test ./...

vet:
	go vet ./...

.PHONY: desktop desktop-open
desktop:
	npm --prefix frontend ci
	npm --prefix frontend run build
	sh scripts/desktop.sh

desktop-open: desktop
	open bin/SeikoGW.app

.PHONY: package-macos
package-macos:
	sh scripts/package-macos.sh "$(VERSION)"

.PHONY: tools
tools:
	go build -o bin/ ./cmd/seiko-doctor ./cmd/seiko-trace ./cmd/seiko-bench ./cmd/seiko-guard ./cmd/seiko-cost
