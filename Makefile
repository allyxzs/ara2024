.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2024-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2024 demo
grafico:
	./bin/ara2024 grafico assets/grafico.svg
serve:
	./bin/ara2024 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2024 grafico /tmp/ara2024-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2024-grafico-check.svg
	./bin/ara2024 demo > /dev/null
	./bin/ara2024 scan exemplo/runs.json > /dev/null
clean:
	rm -f bin/.ara2024-bin
