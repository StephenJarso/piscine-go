#!/bin/bash

export INTERVIEW_ID=$(grep -r "Annabel Church" interviews/ | grep -oE '[0-9]{6}')

echo "$INTERVIEW_ID"

cat "interviews/interview-$INTERVIEW_ID.txt"

echo "$MAIN_SUSPECT"
