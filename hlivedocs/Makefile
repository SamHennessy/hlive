# Where to deploy to is in .env, which git ignores. Copy .env.example to make one.
-include .env

ifneq ($(filter deploy revert deploy-caddy logs,$(MAKECMDGOALS)),)
ifeq ($(and $(SERVER),$(DEPLOY_DIR)),)
$(error SERVER and DEPLOY_DIR must be set, copy .env.example to .env and fill it in)
endif
endif

# The service runs as the user we SSH in as
DEPLOY_USER=$(firstword $(subst @, ,$(SERVER)))

.PHONY: run build-go-arm deploy revert deploy-caddy logs

# Assets are read from ./assets, so the server has to start inside deploy/.
# Set PORT to serve somewhere other than :3000.
run:
	go build -o ./deploy/server .
	cd deploy && ./server

build-go-arm:
	GOARCH=arm64 GOOS=linux CGO_ENABLED=0 go build -ldflags="-w -s" -tags timetzdata -o ./bin/server .

# Linux won't write over a running binary, so deploy and revert put the new
# file beside it and rename it into place.
deploy: build-go-arm
	ssh $(SERVER) "mkdir -p $(DEPLOY_DIR)/backup"
	ssh $(SERVER) "cp -f $(DEPLOY_DIR)/server $(DEPLOY_DIR)/backup/server 2>/dev/null || true"
	scp ./bin/server $(SERVER):$(DEPLOY_DIR)/server.new
	ssh $(SERVER) "mv -f $(DEPLOY_DIR)/server.new $(DEPLOY_DIR)/server"
	scp -r ./deploy/assets $(SERVER):$(DEPLOY_DIR)/
	sed -e 's#@DEPLOY_USER@#$(DEPLOY_USER)#g' -e 's#@DEPLOY_DIR@#$(DEPLOY_DIR)#g' ./deploy/hlive-docs.service | \
		ssh $(SERVER) "cat > /tmp/hlive-docs.service"
	ssh $(SERVER) "sudo cp /tmp/hlive-docs.service /etc/systemd/system/hlive-docs.service && \
		sudo systemctl daemon-reload && \
		sudo chcon -t bin_t $(DEPLOY_DIR)/server && \
		sudo systemctl enable --now hlive-docs && \
		sudo systemctl restart hlive-docs"

revert:
	ssh $(SERVER) "cp -f $(DEPLOY_DIR)/backup/server $(DEPLOY_DIR)/server.new && \
		sudo chcon -t bin_t $(DEPLOY_DIR)/server.new && \
		mv -f $(DEPLOY_DIR)/server.new $(DEPLOY_DIR)/server && \
		sudo systemctl restart hlive-docs"

deploy-caddy:
	scp ./deploy/Caddyfile.snippet $(SERVER):/tmp/hlive-docs.caddy
	@echo "Snippet uploaded. SSH in, append to /etc/caddy/Caddyfile, then: sudo systemctl reload caddy"

logs:
	ssh $(SERVER) "sudo journalctl -u hlive-docs -f"

# The copy of the docs that ships with the Claude plugin, see site/markdown.go
.PHONY: docs
docs:
	go test ./site -run TestReference -update
