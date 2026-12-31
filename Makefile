.DEFAULT_GOAL := help

UNIDIC_LITE := unidic-lite-1.0.8
UNIDIC_LITE_SHA256 := db9d4572d9fdd4d00a97949d4b0741ec480ee05a7e7e2e32f547500dae27b245
UNIDIC_LITE_COLUMNS := 0,1,2,4,5,7,10,11

.PHONY: test
test: ## run all tests
	test -z "$$(gofmt -l .)"
	go vet . && go test .
	cd $(UNIDIC_LITE) && go vet . && go test .

.PHONY: unidic-lite
unidic-lite: bin/$(UNIDIC_LITE) ## make the prebuilt dictionary again from its source
	go run . -columns $(UNIDIC_LITE_COLUMNS) bin/$(UNIDIC_LITE)/unidic_lite/dicdir $(UNIDIC_LITE)/dicdir

bin/$(UNIDIC_LITE):
	mkdir -p bin
	curl --proto '=https' -fsSL -o $@.tar.gz https://files.pythonhosted.org/packages/source/u/unidic-lite/$(UNIDIC_LITE).tar.gz
	echo "$(UNIDIC_LITE_SHA256)  $@.tar.gz" | shasum -a 256 -c
	tar -xzf $@.tar.gz -C bin

.PHONY: help
help: ## list commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-12s %s\n", $$1, $$2}'
