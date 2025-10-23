GITCOMMIT := $(shell git rev-parse HEAD)
GITDATE := $(shell git show -s --format='%ct')

LDFLAGSSTRING +=-X main.GitCommit=$(GITCOMMIT)
LDFLAGSSTRING +=-X main.GitDate=$(GITDATE)
LDFLAGS := -ldflags "$(LDFLAGSSTRING)"

BLSApkRegistryAbiPath := ./abis/BLSApkRegistry.sol/BLSApkRegistry.json
OracleManagerAbiPath := ./abis/OracleManager.sol/OracleManager.json
OraclePodAbiPath := ./abis/OraclePod.sol/OraclePod.json
VrfManagerAbiPath := ./abis/VrfManager.sol/VrfManager.json
VrfPodAbiPath := ./abis/VrfPod.sol/VrfPod.json
EventManagerAbiPath := ./abis/EventManager.sol/EventManager.json
EventPodAbiPath := ./abis/EventPod.sol/EventPod.json

build:
	env GO111MODULE=on go build -o oracle-node ./cmd

clean:
	rm oracle-node

test:
	go test -v ./...

lint:
	golangci-lint run ./...

compile:
	cd ./l2fp-contracts && forge install && forge build && cd ../

bindings: binding-bls binding-oracle binding-oracle-manager binding-vrf-manager binding-vrf-pod binding-event-manager binding-event-pod


binding-bls:
	$(eval temp := $(shell mktemp))

	cat $(BLSApkRegistryAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(BLSApkRegistryAbiPath) \
		| jq .abi \
		| abigen --pkg bls \
		--abi - \
		--out bindings/bls/bls_apk_registry.go \
		--type BLSApkRegistry \
		--bin $(temp)

		rm $(temp)


binding-oracle:
	$(eval temp := $(shell mktemp))

	cat $(OraclePodAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(OraclePodAbiPath) \
		| jq .abi \
		| abigen --pkg oracle \
		--abi - \
		--out bindings/oracle/oracle_pod.go \
		--type OraclePod \
		--bin $(temp)

		rm $(temp)


binding-oracle-manager:
	$(eval temp := $(shell mktemp))

	cat $(OracleManagerAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(OracleManagerAbiPath) \
		| jq .abi \
		| abigen --pkg oracle \
		--abi - \
		--out bindings/oracle/oracle_manager.go \
		--type OracleManager \
		--bin $(temp)

		rm $(temp)

binding-vrf-manager:
	$(eval temp := $(shell mktemp))

	cat $(VrfManagerAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(VrfManagerAbiPath) \
		| jq .abi \
		| abigen --pkg vrf \
		--abi - \
		--out bindings/vrf/vrf_manager.go \
		--type VrfManager \
		--bin $(temp)

		rm $(temp)


binding-vrf-pod:
	$(eval temp := $(shell mktemp))

	cat $(VrfPodAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(VrfPodAbiPath) \
		| jq .abi \
		| abigen --pkg vrf \
		--abi - \
		--out bindings/vrf/vrf_pod.go \
		--type VrfPod \
		--bin $(temp)

		rm $(temp)

binding-event-manager:
	$(eval temp := $(shell mktemp))

	cat $(EventManagerAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(EventManagerAbiPath) \
		| jq .abi \
		| abigen --pkg event \
		--abi - \
		--out bindings/event/event_manager.go \
		--type EventManager \
		--bin $(temp)

		rm $(temp)


binding-event-pod:
	$(eval temp := $(shell mktemp))

	cat $(EventPodAbiPath) \
    	| jq -r .bytecode.object > $(temp)

	cat $(EventPodAbiPath) \
		| jq .abi \
		| abigen --pkg event \
		--abi - \
		--out bindings/event/event_pod.go \
		--type EventPod \
		--bin $(temp)

		rm $(temp)

.PHONY: \
	 build \
	 compile \
	 bindings \
	 binding-bls \
	 binding-oracle \
	 binding-oracle-manage \
	 binding-vrf-manager \
	 binding-vrf-pod \
	 binding-event-manager \
	 binding-event-manager \
	 clean \
	 test \
	 lint \