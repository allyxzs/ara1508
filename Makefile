.PHONY: build test demo grafico serve assets check clean
export PATH := $(HOME)/go-toolchain/bin:$(HOME)/.cargo/bin:$(PATH)
build:
	./bin/ara1508 --version
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1508 demo
grafico:
	./bin/ara1508 grafico assets/grafico.svg
serve:
	./bin/ara1508 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1508 grafico /tmp/ara1508-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1508-grafico-check.svg
	./bin/ara1508 demo > /dev/null
	./bin/ara1508 plan exemplo/vacation.json > /dev/null
clean:
	rm -f bin/.ara1508-bin
