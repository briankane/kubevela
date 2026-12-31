# Cache

A Valkey server that keeps nothing on disk. Applications in the same namespace reach it at `<name>:6379`. It starts empty after a
restart, so keep nothing in it that you can't make again.
