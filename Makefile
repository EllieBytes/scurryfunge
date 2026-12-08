DISTDIR ?= ./dist
OS      ?= linux
ARCH    ?= amd64

build:
	@mkdir -p "./dist/$(ARCH)-$(OS)"
	GOOS=$(OS) GOARCH=$(ARCH) go build -o "./dist/$(ARCH)-$(OS)" ./cmd/scurryfunge

clean:
	@rm -fr ./dist
