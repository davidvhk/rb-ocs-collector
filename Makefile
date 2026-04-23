BINARY_NAME=rb-ocs-collector
TOOL_NAME=ocs-paths
VERSION=1.0.0
RELEASE=1

build:
	go build -o $(BINARY_NAME) ./cmd/rb-ocs-collector
	go build -o $(TOOL_NAME) ./cmd/ocs-paths

clean:
	rm -f $(BINARY_NAME) $(TOOL_NAME)
	rm -rf rpmbuild

rpm:
	mkdir -p rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}
	cp cmd/rb-ocs-collector/main.go cmd/ocs-paths/ocs-paths.go config.yaml rb-ocs-collector.service go.mod go.sum rpmbuild/SOURCES/
	cp rb-ocs-collector.spec rpmbuild/SPECS/
	rpmbuild -bb rb-ocs-collector.spec --define "_topdir $(shell pwd)/rpmbuild"

.PHONY: build clean rpm
