#!/usr/bin/bash

# Adjust Bash's behavior -e = fail-fast, -u = error when substituting unset variables,
# -o pipefail = the return value of a pipeline is the status of the last command to exit with a non-zero status,
# or zero if no command exited with a non-zero status
set -e -u -o pipefail

function search() {
    local GO_FILE="$1"

    local OUTPUT
    OUTPUT=$(grep --line-number --with-filename --extended-regexp --regexp="//nolint:.+" "$GO_FILE")

    if [ ${#OUTPUT} -eq 0 ]; then
        return 0
    fi

    local JSON_INFORMATION
    JSON_INFORMATION=$(mktemp --tmpdir XXXXXX.json_information)

    jq --raw-input < <(sed --regexp-extended 's/([^:]+):([0-9]+):(.+)/\1|\2|\3/' < <(echo "$OUTPUT" | cat)) '
          split("|") as [$location, $lineNumber, $code] | { "location": $location, "lineNumber": $lineNumber, "code": $code } | .
          ' > "$JSON_INFORMATION"

    return 0

}



# ===== Start Main Section =====
mapfile -t GO_FILES < <(find . -name '*.go')

echo 'delete old *.json_information'
find /tmp -maxdepth 1 -name '*.json_information' -delete
echo 'delete old *.json_information done'


for GO_FILE in "${GO_FILES[@]}"; do
  search "$GO_FILE" &
done

wait

mapfile -t ERROR_FILES < <(find /tmp -maxdepth 1 -name '*.json_information')

if [ "${#ERROR_FILES[@]}" -eq 0 ]; then
    echo "Not found bypass lint rules." >&1
    exit 0
fi


echo "Found bypass lint rules." 1>&2

for ERROR_FILE in "${ERROR_FILES[@]}"; do
  jq . "$ERROR_FILE" 1>&2
done
# ===== End Main Section =====
