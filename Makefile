
build: bin/waabid

install: ~/tools/waabid

bin/waabid: cmd/main.go
	go build -o bin/waabid cmd/main.go

~/tools/waabid: bin/waabid
	cp bin/waabid ~/tools/waabid
