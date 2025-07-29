all:run
GO = /usr/local/go/bin/go
run:
	@sudo $(GO) run main.go

build:
	@sudo $(GO) build main.go

clean:
	rm -f ./dist
	
test:
	@sudo $(GO) test -count=1 ./tests -v -cover -parallel 4 


deploy:
	@chmod +x scripts/deploy.sh
	@./scripts/deploy.sh