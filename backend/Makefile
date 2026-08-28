.PHONY: run build swagger clean

run:
	go run ./cmd/api

build:
	go build -o /tmp/ai-api ./cmd/api

# Regenerate Swagger docs dari komentar handler.
swagger:
	swag init -g cmd/api/main.go --output docs

clean:
	rm -rf docs/swagger.json docs/swagger.yaml
