.PHONY: test-server vet-server build-server dev-sso-server dev-plan-server dev-portal-server \
	install-web typecheck-web build-web gen-api dev-sso-web dev-plan-web dev-portal-web ci

test-server:
	cd server && go test -v ./...

vet-server:
	cd server && go vet ./...

build-server:
	cd server && go build -o bin/sso ./cmd/sso && go build -o bin/plan ./cmd/plan && go build -o bin/portal ./cmd/portal

dev-sso-server:
	cd server && go run ./cmd/sso -config configs/sso.yaml

dev-plan-server:
	cd server && go run ./cmd/plan -config configs/plan.yaml

dev-portal-server:
	cd server && go run ./cmd/portal -config configs/portal.yaml

install-web:
	cd web && npm install

typecheck-web:
	cd web && npm run typecheck

build-web:
	cd web && npm run build

# 由 server/api/openapi/*.yaml 重新生成各前端应用的 src/api/schema.d.ts
gen-api:
	cd web && npm run gen:api

dev-sso-web:
	cd web && npm run dev:sso

dev-plan-web:
	cd web && npm run dev:plan

dev-portal-web:
	cd web && npm run dev:portal

ci: test-server vet-server build-server typecheck-web build-web
