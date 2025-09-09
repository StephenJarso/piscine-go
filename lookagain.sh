#!/bin/bash

# Find all files ending with .sh, remove the .sh extension, sort in reverse order, and print only the filename
find . -type f -name "*.sh" -printf "%f\n" | sed 's/\.sh$//' | sort -r