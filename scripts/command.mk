.PHONY: generate-api
generate-api:
	bash scripts/generate.sh

.PHONY: up
up:
	docker compose up -d --build

.PHONY: down
down:
	docker compose down
