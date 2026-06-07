# Local-dev Makefile for first-party Zadig services.
# Run from the project root.

SERVICES := aslan user hub-server cron
BIN_DIR  := dev

.PHONY: build build-all run-aslan run-user run-hub-server run-cron \
        port-forward port-forward-stop scale-down scale-up status logs

build: build-all

build-all:
	@for s in $(SERVICES); do \
		echo ">>> building $$s"; \
		GOOS=linux GOARCH=arm64 go build -o $(BIN_DIR)/$$s ./cmd/$$s; \
	done
	@echo ">>> building dev-runner"
	@go build -o $(BIN_DIR)/dev-runner ./cmd/dev-runner

run-aslan:
	@./$(BIN_DIR)/dev-runner --service aslan --envfile dev-env/aslan.env

run-user:
	@./$(BIN_DIR)/dev-runner --service user --envfile dev-env/user.env

run-hub-server:
	@./$(BIN_DIR)/dev-runner --service hub-server --envfile dev-env/hub-server.env

run-cron:
	@./$(BIN_DIR)/dev-runner --service cron --envfile dev-env/cron.env

# Forward the in-cluster infra services to localhost so the .env files work as-is.
# Run this once in its own terminal; it stays in the foreground.
port-forward:
	kubectl port-forward -n default svc/kr-mongodb 27017:27017 & \
	kubectl port-forward -n default svc/kr-mysql    3306:3306  & \
	kubectl port-forward -n default svc/kr-redis    6379:6379  & \
	kubectl port-forward -n default svc/kr-minio    9000:9000  & \
	kubectl port-forward -n default svc/zadig-default-dex 5556:5556 & \
	wait

port-forward-stop:
	@pkill -f "kubectl port-forward -n default svc/kr-" 2>/dev/null || true
	@pkill -f "kubectl port-forward -n default svc/zadig-default-dex" 2>/dev/null || true

# Stop the in-cluster Zadig services so the local ones can bind to the ports
# and the DNS names map to our local processes (when you wire /etc/hosts).
scale-down:
	kubectl scale deploy -n default --replicas=0 aslan user hub-server cron plutus-enterprise zadig-portal

scale-up:
	kubectl scale deploy -n default --replicas=1 aslan user hub-server cron

status:
	@kubectl get pods -n default -l 'app in (aslan,user,hub-server,cron)'
	@echo "---"
	@ls -la $(BIN_DIR)

logs:
	@tail -f /tmp/zadig-dev-*.log 2>/dev/null || echo "no logs found"
