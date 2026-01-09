RRM_ABI_ARTIFACT := ./abis/ReferralRewardManager.sol/ReferralRewardManager.json

market-maker:
	env GO111MODULE=on go build -v $(LDFLAGS) ./cmd/market-maker

clean:
	rm market-maker

test:
	go test -v ./...

lint:
	golangci-lint run ./...

bindings: binding-rrm

binding-rrm:
	$(eval temp := $(shell mktemp))

	cat $(RRM_ABI_ARTIFACT) \
		| jq -r .bytecode.object > $(temp)

	cat $(RRM_ABI_ARTIFACT) \
		| jq .abi \
		| abigen --pkg bindings \
		--abi - \
		--out bindings/rrm_manager.go \
		--type ReferralRewardManager \
		--bin $(temp)

		rm $(temp)

.PHONY: \
	market-maker \
	bindings \
	binding-rrm \
	clean \
	test \
	lint
