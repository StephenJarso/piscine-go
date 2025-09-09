#!/bin/bash




# # Extract relatives for the given HERO_ID
# relatives=curl -s "https://learn.zone01kisumu.ke/assets/superhero/all.json" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .relatives // empty'
# # Remove quotes and print
# if [ -n "$relatives" ]; then
#     echo $relatives
# else
#     echo "No relatives found for HERO_ID $HERO_ID."
# fi#!/bin/bash



# Fetch the JSON data
json_url="https://learn.zone01kisumu.ke/assets/superhero/all.json"
json_data=$(curl -s "$json_url")

# Extract relatives for the given HERO_ID
relatives=$(echo "$json_data" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .relatives // empty')

# Remove quotes and print
if [ -n "$relatives" ]; then
    echo $relatives
else
    echo "No relatives found for HERO_ID $HERO_ID."
fi