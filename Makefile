.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara780-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara780 demo

grafico:
	./bin/ara780 grafico assets/grafico.svg

serve:
	./bin/ara780 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara780 grafico /tmp/ara780-grafico-check.svg
	diff assets/grafico.svg /tmp/ara780-grafico-check.svg
	./bin/ara780 demo > /dev/null
	./bin/ara780 verificar exemplo/backup.json > /dev/null || test $$? -eq 2

clean:
	rm -f bin/.ara780-bin
