.PHONY: build run clean deps

build:
	GOTOOLCHAIN=auto go build -o bin/stl-dashboard ./cmd/app

run: build
	./bin/stl-dashboard

clean:
	rm -rf bin/

deps:
	sudo apt install -y libgtk-4-dev libadwaita-1-dev pkg-config
