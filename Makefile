.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1880-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1880 demo
grafico:
	./bin/ara1880 grafico assets/grafico.svg
serve:
	./bin/ara1880 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1880 grafico /tmp/ara1880-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1880-grafico-check.svg
	./bin/ara1880 demo > /dev/null
	./bin/ara1880 audit exemplo/stops.json > /dev/null
clean:
	rm -f bin/.ara1880-bin
