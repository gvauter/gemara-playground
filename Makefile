.PHONY: build frontend backend test clean dev-frontend dev-backend fmt vet

build: frontend backend

frontend:
	cd frontend && npm install && npm run build

backend:
	go build -o gemara-playground .

dev-frontend:
	cd frontend && npm run dev

dev-backend:
	go run .

test:
	go test ./...

clean:
	rm -f gemara-playground
	rm -rf frontend/dist frontend/node_modules

fmt:
	go fmt ./...

vet:
	go vet ./...
