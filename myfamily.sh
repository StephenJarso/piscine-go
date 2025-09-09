#!/bin/bash

# JSON URL
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"

# Exit if HERO_ID is not set
[ -z "$HERO_ID" ] && exit 1

# Fetch and extract the relatives, keeping literal \n in one line
curl -s "$json_url" | jq -r --arg id "$HERO_ID" '
  .[] | select(.id == ($id | tonumber)) | .connections.relatives | @json
' | sed -E 's/^"(.*)"$/\1/'