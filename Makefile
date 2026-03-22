.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo 'Usage: make [target] ...'
	@echo ''
	@echo 'Targets:'
	@fgrep -h '#!' $(MAKEFILE_LIST) | fgrep -v fgrep | sed -e "s/:.*#!/:/" | column -t -s":"
	@grep '^.PHONY: .* #' Makefile | sed 's/\.PHONY: \(.*\) # \(.*\)/\1:\t\2/' | column -t -s":"

.PHONY: sqlc # run sqlc generate
sqlc:
	go tool sqlc generate
