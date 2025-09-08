#! /bin/bash
curl -s  https://learn.zone01kisumu.ke/assets/superhero/all.json  | jq '.[] | select(.id == 170) |{name,power,gender }'
