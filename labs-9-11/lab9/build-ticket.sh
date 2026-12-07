#!/bin/sh
set -eu
version=${1:-1.0.0}
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
docker build --build-arg "VERSION=$version" \
  -t "q1wf3-ticket-lab9:$version" "$root/../lab10"
