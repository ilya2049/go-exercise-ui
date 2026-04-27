.PHONY: server
server:
	@go run cmd/server/main.go

.PHONY: static
static:
	@go run cmd/static/main.go

