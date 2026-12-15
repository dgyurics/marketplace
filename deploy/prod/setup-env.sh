#!/bin/sh
set -eu
umask 077

config=deploy/prod/.env
trap 'rm -f "$config.tmp"' EXIT

while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
        POSTGRES_PASSWORD=*|HMAC_SECRET=*|IMGPROXY_KEY=*|IMGPROXY_SALT=*|INITIAL_ADMIN_PASSWORD=*)
            line="${line%%=*}=$(openssl rand -hex 32)"
            ;;
    esac
    printf '%s\n' "$line"
done < deploy/prod/example.env > "$config.tmp"

mv "$config.tmp" "$config"
