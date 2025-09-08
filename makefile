
build:
	cd web && npm ci && npm run build
	go build -o calendarsync ./cmd/calendarsync

web:
	cd web && npm ci && npm run dev

# Build only the Go binary (skip web build)
go:
	go build -o calendarsync ./cmd/calendarsync
