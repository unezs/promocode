.PHONY: generate-api
generate-api:
	bash scripts/generate.sh

.PHONY: up
up:
	docker compose up --build

.PHONY: down
down:
	docker compose down
