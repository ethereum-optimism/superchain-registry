set positional-arguments := true
set dotenv-load := true

alias t := test-all
alias l := lint-all

_lint DIRECTORY FLAGS='':
		cd {{ DIRECTORY }} && golangci-lint run {{FLAGS}}

# Lint all Go code
lint-all: (_lint 'ops' '--fix') (_lint 'validation' '--fix')

_go-test DIRECTORY:
    cd {{ DIRECTORY }} && go run gotest.tools/gotestsum@v1.12.0 --format testname ./...

_go-tidy DIRECTORY:
    cd {{ DIRECTORY }} && go mod tidy

# Test all Go code in the ops module
test-ops: (_go-test 'ops')

# Unit test all Go code in the validation module, and do not run validation checks themselves
test-validation: (_go-test 'validation')

# Test all Go code
test-all: test-ops test-validation

# Tidying all go.mod files
tidy-all: tidy-ops tidy-validation

# Tidy the ops go.mod file
tidy-ops: (_go-tidy 'ops')

# Tidy the validation go.mod file
tidy-validation: (_go-tidy 'validation')

_run_ops_bin bin flags='':
	cd ./ops && go run ./cmd/{{ bin }}/main.go {{ flags }}

apply-hardforks: (_run_ops_bin 'apply_hardforks')

sync-staging flags='': (_run_ops_bin 'sync_staging' flags)

check-staging: (_run_ops_bin 'sync_staging' '--check')

print-staging-report: (_run_ops_bin 'print_staging_report')

check-genesis-integrity: (_run_ops_bin 'check_genesis_integrity')

codegen L1_RPC_URLS SUPERCHAINS="":
  @just _run_ops_bin "codegen" "--l1-rpc-urls {{L1_RPC_URLS}} --superchains={{SUPERCHAINS}}"

check-onchain-configs L1_RPC_URLS:
  @just _run_ops_bin "check_onchain_configs" "--l1-rpc-urls {{L1_RPC_URLS}}"

create-config SHORTNAME STATEFILE OPDEPLOYERVERSION="": build-deployer-binaries
	@just _run_ops_bin "create_config" "--shortname {{SHORTNAME}} --state-filename $(realpath {{STATEFILE}}) --op-deployer-version={{OPDEPLOYERVERSION}}"

import-devnet STATEFILE MANIFESTFILE OPDEPLOYERVERSION="":  build-deployer-binaries
	@just _run_ops_bin "import_devnet" "--state-filename $(realpath {{STATEFILE}}) --manifest-path $(realpath {{MANIFESTFILE}}) --op-deployer-version={{OPDEPLOYERVERSION}}"

build-deployer-binaries:
  @bash ops/internal/deployer/scripts/build-binaries.sh

check-chainlist: (_run_ops_bin 'check_chainlist')

check-review-period-delays L1_RPC_URLS="$SEPOLIA_RPC_URL,$MAINNET_RPC_URL":
	@just _run_ops_bin "check_review_period_delays" "--l1-rpc-urls {{L1_RPC_URLS}}"

remove-chain CHAIN_ID L1_RPC_URLS="$SEPOLIA_RPC_URL,$MAINNET_RPC_URL" SUPERCHAINS="":
	@just _run_ops_bin "remove_chain" "--chain-id {{CHAIN_ID}}"
	@just codegen {{L1_RPC_URLS}} {{SUPERCHAINS}}
