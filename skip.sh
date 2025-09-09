#!/bin/bash
#file that prints the result of ls -l skipping 1 line out of 2 starting with first one
ls -l | sed -n 'p;n'