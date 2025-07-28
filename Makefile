all:run
run:
	@go run main.go

build:
	@go build main.go

clean:
	rm -f ./dist
	
test:
	@go test -count=1 ./tests -v -cover -parallel 4 
