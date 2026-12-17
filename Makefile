.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1232-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1232 demo
grafico:
	./bin/ara1232 grafico assets/grafico.svg
serve:
	./bin/ara1232 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1232 grafico /tmp/ara1232-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1232-grafico-check.svg
	./bin/ara1232 demo > /dev/null
	./bin/ara1232 spc exemplo/medicoes.json > /dev/null
clean:
	rm -f bin/.ara1232-bin
