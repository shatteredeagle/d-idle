#!/bin/bash
# The dispatcher of the lab on the owner's Windows PC lives in tools/labwin.sh (the file names of the repo avoid the private host name); this name is kept for the brief of card venuslab.
exec "$(dirname "$0")/labwin.sh" "$@"
