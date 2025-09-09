#!/bin/bash

# Fetch the JSON data
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"
json_data=$(curl -s "$json_url")

# Extract relatives for the given HERO_ID (convert id to number for matching)
relatives=$(echo "$json_data" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .relatives')

# Print relatives without quotes
if [ -n "$relatives" ]; then
    echo $relatives
else
    echo "No relatives found for HERO_ID $HERO_ID."
fi