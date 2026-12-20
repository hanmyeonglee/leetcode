GO_FILES := $(filter-out sample.go,$(wildcard *.go problems/*/*.go))

.PHONY: prepare run git $(GO_FILES)

URL ?= $(or $(url),$(word 2,$(MAKECMDGOALS)))
FILE ?= $(or $(file),$(word 2,$(MAKECMDGOALS)))

prepare:
	@url="$(URL)"; \
	if [ -z "$$url" ]; then \
		echo "Usage: make prepare <leetcode-url>"; \
		exit 1; \
	fi; \
	name=$$(printf '%s\n' "$$url" | sed -nE 's|^https://leetcode\.com/problems/([a-zA-Z0-9-]+)([/?#].*)?$$|\1|p'); \
	if [ -z "$$name" ]; then \
		echo "Error: Invalid LeetCode URL '$$url' (expected https://leetcode.com/problems/<problem-name>/...)"; \
		exit 1; \
	fi; \
	file="$${name}.go"; \
	first=$$(printf '%s' "$$name" | cut -c1 | tr '[:upper:]' '[:lower:]'); \
	case "$$first" in [0-9]) prefix="0-9";; *) prefix="$$first";; esac; \
	archived="problems/$$prefix/$$file"; \
	if [ -e "$$file" ]; then \
		echo "Error: $$file already exists."; \
		exit 1; \
	fi; \
	if [ -e "$$archived" ]; then \
		echo "Error: $$archived already exists."; \
		exit 1; \
	fi; \
	cp sample.go "$$file"; \
	echo "Created $$file from sample.go"

run:
	@file="$(FILE)"; \
	if [ -z "$$file" ]; then \
		untracked=$$(git ls-files --others --exclude-standard); \
		count=$$(printf '%s\n' "$$untracked" | grep -c . || true); \
		if [ "$$count" -eq 1 ] && case "$$untracked" in *.go) true;; *) false;; esac; then \
			file="$$untracked"; \
		else \
			echo "Usage: make run <filename>"; \
			exit 1; \
		fi; \
	fi; \
	if [ ! -f "$$file" ]; then \
		echo "Error: File '$$file' does not exist."; \
		exit 1; \
	fi; \
	gofmt -s -w "$$file" && \
	go vet "$$file" && \
	go run "$$file"

git:
	@file="$(FILE)"; \
	if [ -z "$$file" ]; then \
		untracked=$$(git ls-files --others --exclude-standard); \
		count=$$(printf '%s\n' "$$untracked" | grep -c . || true); \
		if [ "$$count" -eq 1 ] && case "$$untracked" in *.go) true;; *) false;; esac; then \
			file="$$untracked"; \
		else \
			echo "Usage: make git <filename>"; \
			exit 1; \
		fi; \
	fi; \
	if [ ! -f "$$file" ]; then \
		echo "Error: File '$$file' does not exist."; \
		exit 1; \
	fi; \
	gofmt -s -w "$$file" || exit 1; \
	go vet "$$file" || exit 1; \
	name=$$(basename "$$file" .go); \
	first=$$(printf '%s' "$$name" | cut -c1 | tr '[:upper:]' '[:lower:]'); \
	case "$$first" in [0-9]) prefix="0-9";; *) prefix="$$first";; esac; \
	target="problems/$$prefix/$${name}.go"; \
	if [ "$$file" != "$$target" ]; then \
		if [ -e "$$target" ]; then \
			echo "Error: $$target already exists."; \
			exit 1; \
		fi; \
		mkdir -p "problems/$$prefix" || exit 1; \
		mv "$$file" "$$target" || exit 1; \
		file="$$target"; \
	fi; \
	msg="solve https://leetcode.com/problems/$$name"; \
	git add "$$file" && \
	git commit -m "$$msg" && \
	git push

ifneq ($(GO_FILES),)
$(GO_FILES):
	@:
endif

%:
	@:
