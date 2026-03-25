FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/frontend/dist ./frontend/dist
RUN go build -o gemara-playground .

FROM ghcr.io/gemaraproj/gemara-mcp:latest AS gemara-mcp

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=gemara-mcp /bin/gemara-mcp /usr/local/bin/gemara-mcp
COPY --from=backend /app/gemara-playground /usr/local/bin/gemara-playground
COPY --from=backend /app/frontend/dist /app/frontend/dist
WORKDIR /app
EXPOSE 3001
ENV PLAYGROUND_GEMARA_MCP_BINARY=gemara-mcp
ENV PLAYGROUND_GEMARA_MCP_IMAGE=
ENTRYPOINT ["gemara-playground"]
