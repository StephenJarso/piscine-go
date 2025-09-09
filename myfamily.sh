#!/bin/bash

# JSON URL
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"

# Exit silently if HERO_ID is not set
[ -z "$HERO_ID" ] && exit 1

# Fetch relatives and decode escaped sequences (like \n)
curl -s "$json_url" | jq -r --arg id "$HERO_ID" '
  .[] | select(.id == ($id | tonumber)) | .connections.relatives
' 2>/dev/null | sed 's/\\n/\n/g'
