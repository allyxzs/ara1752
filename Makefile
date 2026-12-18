.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1752-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1752 demo
grafico:
	./bin/ara1752 grafico assets/grafico.svg
serve:
	./bin/ara1752 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1752 grafico /tmp/ara1752-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1752-grafico-check.svg
	./bin/ara1752 demo > /dev/null
	./bin/ara1752 plan exemplo/line.json > /dev/null
clean:
	rm -f bin/.ara1752-bin
