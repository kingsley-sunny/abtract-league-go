# Makefile
.PHONY: watch
watch: 
# watch the files and reload the server
	~/go/bin/air 

.PHONY: dev
dev: 
	go run cmd/server/main.go