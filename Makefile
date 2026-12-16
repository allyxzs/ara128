export PATH := $(HOME)/go-toolchain/bin:$(PATH)
export CGO_ENABLED := 0
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara128-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara128 demo

grafico:
	./bin/ara128 grafico assets/grafico.svg

serve:
	./bin/ara128 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara128 grafico /tmp/ara128-grafico-check.svg
	diff assets/grafico.svg /tmp/ara128-grafico-check.svg
	./bin/ara128 demo > /dev/null
	./bin/ara128 planejar exemplo/baralho.json > /dev/null

clean:
	rm -f bin/.ara128-bin
