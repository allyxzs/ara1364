.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1364-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1364 demo
grafico:
	./bin/ara1364 grafico assets/grafico.svg
serve:
	./bin/ara1364 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1364 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	./bin/ara1364 demo > /dev/null
	./bin/ara1364 plan exemplo/projeto.json > /dev/null
clean:
	rm -f bin/.ara1364-bin
