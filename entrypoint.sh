#!/bin/sh

if [ "${1#-}" != "$1" ]; then
    set -- manager "$@"
fi

# The API server is a command of the manager binary.
if [ "$1" = "apiserver" ]; then
    set -- manager "$@"
fi

exec "$@"
