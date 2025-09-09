#!/bin/bash
#file that prints the result of ls -l skipping 1 line out of 2 starting with first one
#awk or sed can do the job
#sed -n 'p;n'
#awk 'NR % 2 == 1'
ls -l | sed -n 'p;n'

