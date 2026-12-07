#!/bin/sh
set -eu
umask 077
key_file=$1

# Gunakan hard link agar dua startup bersamaan membaca kunci yang sama.
if [ ! -s "$key_file" ]; then
    temp=$(mktemp "${key_file}.XXXXXX")
    trap 'rm -f "$temp"' EXIT
    openssl rand -hex 32 > "$temp"
    ln "$temp" "$key_file" 2>/dev/null || test -s "$key_file"
fi
cat "$key_file"
