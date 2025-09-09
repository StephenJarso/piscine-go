#!/bin/bash

INTERVIEW_NUMBER=$(head -n 179 streets/Buckingham_Place | tail -n 1 | grep -o '[0-9]\+')

echo "$INTERVIEW_NUMBER"

cat "interviews/interview-${INTERVIEW_NUMBER}"

echo "$MAIN_SUSPECT"
