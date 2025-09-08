build:
	cd web && npm ci && npm run build
	go build -o calendarsync ./cmd/calendarsync
