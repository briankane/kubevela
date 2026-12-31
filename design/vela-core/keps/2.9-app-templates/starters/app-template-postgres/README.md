# PostgreSQL

A PostgreSQL database for one application, run by [CloudNativePG](https://cloudnative-pg.io).

**Uninstalling it deletes the database and everything in it.** It takes no backups: for those, use the cloudnative-pg addon's
`object-store` and `scheduled-backup` definitions, or dump the database first.

## Connecting

Everything an application needs is in the Secret `<name>-app`, made for you:

| Key | Holds |
| --- | --- |
| `uri` | the whole address, user and password included |
| `host`, `port`, `dbname` | where it is |
| `username`, `password` | the user that owns the database |

`<name>-rw` is always the server that takes writes, so a failover needs no change to the application. With three servers,
`<name>-ro` reads from the standbys.

## Know before you install

- With one server, the database can't be reached while it restarts.
- The database, its user and the version are chosen now. Moving to a newer major version later stops the database while it
  is upgraded.
