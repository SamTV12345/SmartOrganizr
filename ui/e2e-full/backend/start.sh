#!/bin/sh
# Builds the backend and runs it with the config.env in this directory.
set -e
cd "$(dirname "$0")"
api=../../../api_go
# The binary embeds the built UI; the tests use the dev server, so a stub will do.
mkdir -p "$api/ui/dist"
[ -e "$api/ui/dist/index.html" ] || echo "<!doctype html>" > "$api/ui/dist/index.html"
# The real recognition runs in the tests; its networks are downloaded once.
go -C "$api" run ./omr/getmodels omr/models
go -C "$api" build -o "$PWD/api" .
exec ./api
