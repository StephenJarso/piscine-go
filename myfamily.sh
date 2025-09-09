#!/bin/bash

# URL of the JSON file
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"

# Exit silently if HERO_ID is not set
[ -z "$HERO_ID" ] && exit 1

# Fetch JSON and extract relatives from .connections.relatives
curl -s "$json_url" | jq -r --arg id "$HERO_ID" '
  .[] | select(.id == ($id | tonumber)) | .connections.relatives
' 2>/dev/null
