#!/usr/bin/env bash
set -eu

# Check go.mod/go.sum tidiness for every Go module in the repository
# (currently just the root module; the loop supports nested modules).

MODULE_DIRS=$(dirname $(find . -name go.mod -not -path './.tmp/*' -not -path './vendor/*') | sort -u)

trap 'rm -rf ./TEMP-original-state-* ./TEMP-tidy-state-*' EXIT

FAILED=0

for dir in ${MODULE_DIRS}; do
    ORIGINAL_STATE_DIR=$(mktemp -d "TEMP-original-state-XXXXXXXXX")
    TIDY_STATE_DIR=$(mktemp -d "TEMP-tidy-state-XXXXXXXXX")

    # capturing original state of files...
    (cd "${dir}" && cp go.mod go.sum "${ORIGINAL_STATE_DIR}/")

    # capturing state of go.mod and go.sum after running go mod tidy...
    (cd "${dir}" && go mod tidy)
    (cd "${dir}" && cp go.mod go.sum "${TIDY_STATE_DIR}/")

    # detect difference between the go mod tidy state and the original state
    DIFF_MOD=$(diff -u "${ORIGINAL_STATE_DIR}/go.mod" "${TIDY_STATE_DIR}/go.mod" || true)
    DIFF_SUM=$(diff -u "${ORIGINAL_STATE_DIR}/go.sum" "${TIDY_STATE_DIR}/go.sum" || true)

    # restore original files
    (cd "${dir}" && cp -p "${ORIGINAL_STATE_DIR}/"* ./)
    rm -rf "${ORIGINAL_STATE_DIR}" "${TIDY_STATE_DIR}"

    if [[ -n "${DIFF_MOD}" || -n "${DIFF_SUM}" ]]; then
        echo "Module ${dir}: go.mod diff:"
        echo "${DIFF_MOD}"
        echo "Module ${dir}: go.sum diff:"
        echo "${DIFF_SUM}"
        echo ""
        printf "FAILED! ${dir}/go.mod and/or go.sum are NOT tidy; please run 'go mod tidy' in ${dir}.\n\n"
        FAILED=1
    fi
done

exit ${FAILED}
