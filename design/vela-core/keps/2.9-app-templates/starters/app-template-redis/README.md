# Redis

A Redis-compatible server for one application. It runs [Valkey](https://valkey.io), the open source fork of Redis, so any
Redis client works with it.

## Connecting

| What | Where |
| --- | --- |
| Host | the application's name, or `<name>.<namespace>.svc` from another namespace |
| Port | `6379` |
| Password | made for you, in the Secret of the same name under the key `password` |

Only applications in the same namespace can connect, and those in the namespaces you share it with.

## A cache or a store

- **A cache** keeps nothing on disk. When it is full it drops the keys used least, and after a restart it is empty.
- **A store** writes every change to disk and also takes snapshots. When it is full it refuses writes. Uninstalling it keeps
  the data unless you choose otherwise.

## Know before you install

- The valkey addon runs servers only in the namespaces it was enabled for, which is `valkey` alone unless your platform team
  listed more. Anywhere else, the install waits at "Waiting for the operator to deploy it".
- It is one server. While that restarts, on an upgrade or when its node goes, it can't be reached.
- It takes no backups. The valkey addon has a `scheduled-backup` definition for that.
