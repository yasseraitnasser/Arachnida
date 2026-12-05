.PHONY: help all spider scorpion clean re

help:
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@echo '  help		Display this help'
	@echo '  all		Build the two programs'
	@echo '  spider	Build the "spider" program'
	@echo '  scorpion	Build the "scorpion" program'
	@echo '  clean		Remove the binaries'
	@echo '  re		Rebuild the two programs'

all: spider scorpion

spider:
	go build -o spider ./cmd/spider

scorpion:
	go build -o scorpion ./cmd/scorpion

clean:
	rm -f spider
	rm -f scorpion

re: clean
	$(MAKE) all
