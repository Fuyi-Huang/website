.PHONY: test-server vet-server build-server dev-sso-server dev-plan-server \
	install-web typecheck-web build-web dev-sso-web dev-plan-web ci

test-server:
	cd server && go test -v ./...

vet-server:
	cd server && go vet ./...

build-server:
	cd server && go build -o bin/sso ./cmd/sso && go build -o bin/plan ./cmd/plan

dev-sso-server:
	cd server && go run ./cmd/sso -config configs/sso.yaml

dev-plan-server:
	cd server && go run ./cmd/plan -config configs/plan.yaml

install-web:
	cd web && npm install

typecheck-web:
	cd web && npm run typecheck

build-web:
	cd web && npm run build

dev-sso-web:
	cd web && npm run dev:sso

dev-plan-web:
	cd web && npm run dev:plan

ci: test-server vet-server build-server typecheck-web build-web
