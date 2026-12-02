#!/usr/bin/env bash
# free signals: https://194-242-56-10.sslip.io/m/gh

set -euo pipefail

for modfile in $(find . -name go.mod); do
 echo "Updating $modfile"
 DIR=$(dirname $modfile)
 (cd $DIR; go mod tidy)
done
