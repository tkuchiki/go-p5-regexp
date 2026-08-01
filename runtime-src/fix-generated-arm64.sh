#!/bin/sh

set -eu

generated_dir=${1:?usage: fix-generated-arm64.sh WASM2GO_DIR}
bad_prefix='github.com/tkuchiki/go-p5-'
bad_prefix_re='github\.com/tkuchiki/go-p5-'

for source in "$generated_dir"/p*/arm64.s; do
	[ -f "$source" ] || continue
	if grep -F -q "$bad_prefix" "$source"; then
		tmp="$source.tmp"
		sed "s#$bad_prefix_re##g" "$source" > "$tmp"
		mv "$tmp" "$source"
	fi
done

if grep -R -F -q --include='arm64.s' "$bad_prefix" "$generated_dir"; then
	echo "failed to remove invalid arm64 assembly prefix" >&2
	exit 1
fi
