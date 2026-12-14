.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara419 demo

grafico:
	./bin/ara419 grafico

serve:
	./bin/ara419 serve
