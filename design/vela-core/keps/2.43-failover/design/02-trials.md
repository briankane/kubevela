# KEP-2.43: The Trials

What was done by hand, so that it can be done again. Nothing of KubeVela took part. The results are in the [KEP](../README.md#what-was-tried), and this page has the setup, the manifests and the commands.

- [Losing a region](#losing-a-region)
- [A planned move](#a-planned-move)
- [Still to try](#still-to-try)

## Losing a Region

```mermaid
flowchart LR
    W["Writer<br/>one row about every 25 ms"] -->|finds the primary itself| E & U
    subgraph E["k3d cluster rl-eu"]
        PE["Postgres pg-eu"]
    end
    subgraph U["k3d cluster rl-us"]
        PU["Postgres pg-us"]
    end
    PE -->|writes its log| B[("Bucket, outside both")]
    B -->|the copy reads it| PU
    PE -.->|second trial: directly| PU
```

| | |
| --- | --- |
| Clusters | 2 × k3d, one node each, `rancher/k3s:v1.35.5-k3s1`, on one Docker network `rl`, without traefik, metrics-server and servicelb |
| In each | cert-manager 1.21.4, CloudNativePG 1.31.0, its barman-cloud plugin 0.16.0 |
| Postgres | `ghcr.io/cloudnative-pg/postgresql:18.7-system-trixie`, one instance on each side |
| Bucket | `rustfs/rustfs`, a container on the same network. Its name needs three characters or more |
| In namespace `db`, on both sides | Secret `pg-user` (the same user and password on both), and Secret `bucket` (`id`, `key`) |

**The primary.** `archive_timeout` is what was varied: `5min`, then `30s`. It is the most that is lost.

```yaml
apiVersion: barmancloud.cnpg.io/v1
kind: ObjectStore
metadata: { name: bucket, namespace: db }
spec:
  configuration:
    destinationPath: s3://region-loss/
    endpointURL: http://rl-bucket:9000
    s3Credentials: { accessKeyId: { name: bucket, key: id }, secretAccessKey: { name: bucket, key: key } }
    wal: { compression: gzip }
---
apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata: { name: pg, namespace: db }
spec:
  instances: 1
  imageName: ghcr.io/cloudnative-pg/postgresql:18.7-system-trixie
  storage: { size: 2Gi }
  postgresql: { parameters: { archive_timeout: "30s" } }
  plugins:
    - { name: barman-cloud.cloudnative-pg.io, isWALArchiver: true, parameters: { barmanObjectName: bucket, serverName: pg-eu } }
  bootstrap: { initdb: { database: app, owner: app, secret: { name: pg-user } } }
  replica: { self: pg-eu, primary: pg-eu, source: pg-us }
  externalClusters:
    - { name: pg-eu, plugin: { name: barman-cloud.cloudnative-pg.io, parameters: { barmanObjectName: bucket, serverName: pg-eu } } }
    - { name: pg-us, plugin: { name: barman-cloud.cloudnative-pg.io, parameters: { barmanObjectName: bucket, serverName: pg-us } } }
```

**A base backup**, which a copy is made from. It has to be complete before the copy is applied:

```yaml
apiVersion: postgresql.cnpg.io/v1
kind: Backup
metadata: { name: first, namespace: db }
spec: { cluster: { name: pg }, method: plugin, pluginConfiguration: { name: barman-cloud.cloudnative-pg.io } }
```

**The copy** is the same but for:

```yaml
  plugins:
    - { name: barman-cloud.cloudnative-pg.io, isWALArchiver: true, parameters: { barmanObjectName: bucket, serverName: pg-us } }
  bootstrap: { recovery: { source: pg-eu, database: app, owner: app, secret: { name: pg-user } } }
  replica: { self: pg-us, primary: pg-eu, source: pg-eu }
```

**Directly** instead of through the bucket: the copy has `bootstrap: { pg_basebackup: { source: pg-eu, database: app, owner: app, secret: { name: pg-user } } }`, and its external cluster has a connection as well. The keys in Secret `from-eu` are `tls.key` and `tls.crt` of the primary's Secret `pg-replication`, and `ca.crt` of its `pg-ca`. They have to be copied again each time that side is made anew.

```yaml
      connectionParameters: { host: k3d-rl-eu-server-0, port: "30432", user: streaming_replica, sslmode: verify-ca, dbname: postgres }
      sslKey: { name: from-eu, key: tls.key }
      sslCert: { name: from-eu, key: tls.crt }
      sslRootCert: { name: from-eu, key: ca.crt }
```

**The writer** is what makes the count worth something. It writes row `n + 1` only once row `n` was acknowledged, and tries the same row again until it is. It connects with both hosts and `target_session_attrs=read-write`, so it finds the primary itself:

```
postgres://app:<password>@k3d-rl-eu-server-0:30432,k3d-rl-us-server-0:30432/app?sslmode=require&target_session_attrs=read-write&connect_timeout=2
```

Lost is then the last acknowledged number less the rows that are there: `select count(*) from w_app where seq <= <last acknowledged>`.

**The loss.** Killed, not stopped, just before the next log was due to be sent:

```sh
docker kill k3d-rl-eu-server-0
kubectl --context k3d-rl-us -n db patch cluster pg --type merge \
  -p '{"spec":{"replica":{"primary":"pg-us","promotionToken":null}}}'
# promoted when this says f
kubectl --context k3d-rl-us -n db exec pg-1 -c postgres -- psql -U postgres -d app -tAc 'select pg_is_in_recovery()'
```

As it was printed, at 30 seconds:

```
last archived 000000030000000000000011, 27s before
the copy is 1244 rows behind
killed eu at 22:42:32
us promoted after 2s
rows 35678 to 36930 are gone, last kept 22:42:05, next 22:42:35
```

**The return.** The hub was held back to 35 seconds on purpose, to see whether the old side stops by itself. It doesn't:

```
eu back at 22:42:37
old primary takes writes after 20s: two primaries
told it is a copy after 35s
refuses writes after 39s
rows only on the old side: 2
NAME   AGE     INSTANCES   READY   STATUS                     PRIMARY
pg     6m30s   1           1       Cluster in healthy state   pg-1
```

"Healthy" is wrong there: that Postgres follows nothing. Its log has `requested timeline 2 is not a child of this server's history`. It was deleted with its volume and made again as a copy, archiving to `pg-eu-2`, as `pg-eu` was refused with `Expected empty archive`. That took about 20 seconds.

## A Planned Move

From one cluster to a new one with a later Kubernetes, directly, with two or three instances and one synchronous replica. A pgbouncer outside both held the queries. Every acknowledged row was there afterwards.

| # | Step | |
| --- | --- | --- |
| 1 | Both sides are given both `externalClusters`, and `replica` | It can be added to a primary that runs |
| 2 | New side: `primaryUpdateStrategy: supervised` | A promoted copy restarts once more, 16 to 73 seconds later. This has it wait |
| 3 | Hold the queries (`PAUSE app`) | |
| 4 | Old side: `replica.primary` = the new one, `promotionToken: null` | A token from an earlier switch has to go first, or CloudNativePG refuses |
| 5 | Wait for `status.demotionToken` on the old side | It has stopped, and this is the handover |
| 6 | New side: `replica: { primary: <new>, source: <old>, promotionToken: <the token> }` | |
| 7 | Wait for `pg_is_in_recovery()` to be `f`, point the pgbouncer there, let the queries go | Held 9 seconds |
| 8 | Wait for the phase `Waiting for user action`, hold again, switch to a replica, let go | Held 15 seconds |
| 9 | `primaryUpdateStrategy: unsupervised` | |

CloudNativePG makes a new hash of the owner's password at each promotion (its issue 11676), and a pooler's cached login then fails. The owner's Secret held the hash instead of the password, which kept it the same.

## Still to Try

Before anything is built on them. Each needs the setup above and nothing else.

| # | Question | How | If not |
| --- | --- | --- | --- |
| 1 | Can the hub tell that a copy follows through a bucket, and how far behind it is? | Stop the primary's archiving for ten minutes, and look for anything in the copy's Cluster, its Pods or its metrics that changes. `pg_last_xact_replay_timestamp()` is what has to be known | A small checker beside the copy, which writes what it finds to an object |
| 2 | Does a planned switch through a bucket lose nothing? | The nine steps, with the bucket as the only way between them, five times | Planned moves need the direct way |
| 3 | Do the roles in a manifest do all of it? | Apply what the [definition renders](01-building-it.md#rendering-a-role) for each role in turn, with nothing patched by hand. Stop the primary, then the hub, for five minutes each, and try a write on the copy every second | The definition ships the missing steps |
| 4 | Is an old `demotionToken` still in the status after that side was promoted again? | Switch there, back, and there again | Nothing: KubeVela compares it with the one from before, as the rules have it already |
