.PHONY: lint test coverage e2e build dev clean

# Linters, all strict: any warning is an error.
lint:
	cd backend && golangci-lint run ./...
	cd frontend && npx tsc -b && npx oxlint --deny-warnings src
	actionlint

test:
	cd backend && go test -race ./...
	cd frontend && npm test

# Real-browser test of the draw and redraw with five simulated users.
e2e:
	cd frontend && npm run build
	cd e2e && npm install && npx playwright install chromium && npm test

coverage:
	cd backend && go test ./... -coverprofile=coverage.out && go tool cover -func=coverage.out | tail -1
	cd frontend && npm run coverage

# Production build: Google sign-in only, no test doubles.
build:
	cd frontend && npm ci && npm run build
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../bin/secret-santa ./cmd/server

# Local development with the simulated Google account chooser.
dev:
	cd frontend && npm run build
	cd backend && STATIC_DIR=../frontend/dist go run ./cmd/devserver

clean:
	rm -rf bin frontend/dist frontend/coverage backend/coverage.out
