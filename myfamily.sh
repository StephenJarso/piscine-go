#!/bin/bash

# URL of the JSON file
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"

# Ensure HERO_ID is set
if [ -z "$HERO_ID" ]; then
    echo "HERO_ID is not set. Please export HERO_ID before running the script."
    exit 1
fi

# Fetch the JSON data
json_data=$(curl -s "$json_url")

# Extract relatives from .connections.relatives for the given HERO_ID
relatives=$(echo "$json_data" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .connections.relatives')

# Print relatives if found
if [ -n "$relatives" ] && [ "$relatives" != "null" ]; then
    echo "$relatives"
else
    echo "No relatives found for HERO_ID $HERO_ID."
fi
