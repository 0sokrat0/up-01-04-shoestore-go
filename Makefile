export CGO_ENABLED = 1
# The macOS 27 SDK breaks linking of Fyne.
export SDKROOT ?= /Library/Developer/CommandLineTools/SDKs/MacOSX15.sdk

WIN_CC = x86_64-w64-mingw32-gcc

.PHONY: run test build build-win generate db-up db-down migrate-up migrate-down release

run:
	go run ./cmd/app

test:
	go test -p 1 ./...

build:
	go build -o bin/ShoeStore ./cmd/app

build-win:
	GOOS=windows GOARCH=amd64 CC=$(WIN_CC) go build -ldflags "-H=windowsgui -s -w" -o bin/ShoeStore.exe ./cmd/app

release: build-win
	mkdir -p release && rm -f release/ShoeStore-win-x64.zip
	cp -r images bin/images && cd bin && zip -qr ../release/ShoeStore-win-x64.zip ShoeStore.exe images; rm -rf bin/images

generate:
	sqlc generate

db-up:
	docker compose up -d --wait db
	docker compose run --rm migrate

db-down:
	docker compose down -v

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker compose run --rm migrate -path /migrations -database postgres://shoe:shoe_dev@db:5432/shoestore?sslmode=disable down -all
