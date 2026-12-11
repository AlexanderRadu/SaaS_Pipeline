JSONSCHEMA_GEN = go run github.com/atombender/go-jsonschema@latest
EVENT_SCHEMAS  = api/events/deploy_task.schema.json api/events/instance_status.schema.json

.PHONY: secrets generate generate-api generate-events


generate: generate-events generate-api


generate-events:
	@mkdir -p internal/deploy/gen/events internal/deploy-worker/gen/events
	$(JSONSCHEMA_GEN) \
		-p events \
		--struct-name-from-title \
		-o internal/deploy/gen/events/events.gen.go \
		$(EVENT_SCHEMAS)
	$(JSONSCHEMA_GEN) \
		-p events \
		--struct-name-from-title \
		-o internal/deploy-worker/gen/events/events.gen.go \
		$(EVENT_SCHEMAS)


generate-api:
	oapi-codegen -config api/gen/auth-cfg.yaml api/openapi.yaml
	oapi-codegen -config api/gen/catalog-cfg.yaml api/openapi.yaml
	oapi-codegen -config api/gen/deploy-cfg.yaml api/openapi.yaml
	oapi-codegen -config api/gen/status-cfg.yaml api/openapi.yaml



secrets:
	@cp .env.example .env
	@auth_pw=$$(openssl rand -hex 32); \
     status_pw=$$(openssl rand -hex 32); \
     catalog_pw=$$(openssl rand -hex 32); \
     rabbit_pw=$$(openssl rand -hex 32); \
     redis_pw=$$(openssl rand -hex 32); \
     jwt_secret=$$(openssl rand -hex 32); \
     internal_api_token=$$(openssl rand -hex 32); \
     sed -i.bak \
     -e "s/<set-me-auth>/$$auth_pw/g" \
     		-e "s/<set-me-status>/$$status_pw/g" \
     		-e "s/<set-me-catalog>/$$catalog_pw/g" \
     		-e "s/<set-me-rabbit>/$$rabbit_pw/g" \
     		-e "s/<set-me-redis>/$$redis_pw/g" \
     		-e "s/<generate-256-bit-secret>/$$jwt_secret/g" \
     		-e "s/<generate-256-bit-token>/$$internal_api_token/g" \
     		.env; \
    rm -f .env.bak