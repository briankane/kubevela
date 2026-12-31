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
| Bucket | `rustfs/rustfs:latest` as of 28 December 2026, a container on the same network. The bucket is `region-loss`: a name needs three characters or more |
| In namespace `db`, on both sides | Secret `pg-user` (the same user and password on both), and Secret `bucket` (`id`, `key`) |

**Setting it up.** Two passwords are made up once: `$PW` for the application's user, the same on both sides, and `$S3` for the bucket.

```sh
docker network create rl
docker run -d --name rl-bucket --network rl -p 127.0.0.1:19000:9000 \
  -e RUSTFS_ACCESS_KEY=region -e RUSTFS_SECRET_KEY="$S3" rustfs/rustfs:latest /data
curl -sf --retry 20 --retry-all-errors --retry-delay 1 -X PUT --user "region:$S3" \
  --aws-sigv4 aws:amz:us-east-1:s3 http://127.0.0.1:19000/region-loss

port=16601
for c in eu us; do
  k3d cluster create rl-$c --image rancher/k3s:v1.35.5-k3s1 --network rl --no-lb --api-port 127.0.0.1:$port \
    --k3s-arg '--disable=traefik,metrics-server,servicelb@server:0' --wait
  k="kubectl --context k3d-rl-$c"
  $k apply --server-side -f https://github.com/cert-manager/cert-manager/releases/download/v1.21.4/cert-manager.yaml
  $k apply --server-side -f https://github.com/cloudnative-pg/cloudnative-pg/releases/download/v1.31.0/cnpg-1.31.0.yaml
  $k -n cert-manager wait --for=condition=Available deploy --all --timeout 300s
  $k -n cnpg-system wait --for=condition=Available deploy --all --timeout 300s
  # again until it takes: cert-manager's webhook is a little later than its Deployment
  until $k apply --server-side -f https://github.com/cloudnative-pg/plugin-barman-cloud/releases/download/v0.16.0/manifest.yaml; do sleep 3; done
  $k create ns db
  $k -n db create secret generic pg-user --type kubernetes.io/basic-auth --from-literal=username=app --from-literal=password="$PW"
  $k -n db create secret generic bucket --from-literal=id=region --from-literal=key="$S3"
  port=$((port + 1))
done
```

(This is bash: `$k` is split into words. The ports are fixed because one that k3d picks changes when the lost cluster's container is started again.)

**On both sides**, a way in from outside. The writer and the direct copy use it:

```yaml
apiVersion: v1
kind: Service
metadata: { name: pg-outside, namespace: db }
spec:
  type: NodePort
  selector: { cnpg.io/cluster: pg, cnpg.io/instanceRole: primary }
  ports: [{ port: 5432, targetPort: 5432, nodePort: 30432 }]
```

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

The table is `w_app(seq bigint primary key, at timestamptz default now())`. The loop, in Go with pgx:

```go
for {
	for { // the same row until it is stored, as an application that retries would
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := error(nil)
		if conn == nil {
			conn, err = pgx.Connect(c, url)
		}
		if err == nil {
			_, err = conn.Exec(c, "insert into w_app(seq) values ($1) on conflict do nothing", seq+1)
		}
		cancel()
		if err == nil {
			break
		}
		if conn != nil {
			_ = conn.Close(ctx)
			conn = nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	seq++ // acknowledged. How long that took is noted, with the first error
	time.Sleep(20 * time.Millisecond)
}
```

Lost is then the last acknowledged number less the rows that are there: `select count(*) from w_app where seq <= <last acknowledged>`. Which ones, and from when:

```sql
with g as (select seq, at, lead(seq) over (order by seq) n, lead(at) over (order by seq) a from w_app)
select seq + 1 as first_lost, n - 1 as last_lost, at as last_kept, a as next from g where n <> seq + 1
```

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

**The return.** `docker start k3d-rl-eu-server-0`, and then once a second a row with a negative number, sent straight to the old side. The hub was held back to 35 seconds on purpose, to see whether the old side stops by itself. Being told that it is a copy is this:

```sh
kubectl --context k3d-rl-eu -n db patch cluster pg --type merge -p '{"spec":{"replica":{"primary":"pg-us"}}}'
```

It doesn't stop by itself:

```
eu back at 22:42:37
old primary takes writes after 20s: two primaries
told it is a copy after 35s
refuses writes after 39s
rows only on the old side: 2
NAME   AGE     INSTANCES   READY   STATUS                     PRIMARY
pg     6m30s   1           1       Cluster in healthy state   pg-1
```

"Healthy" is wrong there: that Postgres follows nothing. Its log has `requested timeline 2 is not a child of this server's history`. It was deleted with its volume and made again as a copy, archiving to `pg-eu-2`, as `pg-eu` was refused with `Expected empty archive`. That took about 20 seconds. The new one differs from the first copy in its names, and needs a base backup of `pg-us` first:

```yaml
  plugins:
    - { name: barman-cloud.cloudnative-pg.io, isWALArchiver: true, parameters: { barmanObjectName: bucket, serverName: pg-eu-2 } }
  bootstrap: { recovery: { source: pg-us, database: app, owner: app, secret: { name: pg-user } } }
  replica: { self: pg-eu, primary: pg-us, source: pg-us }
  externalClusters:
    - { name: pg-eu, plugin: { name: barman-cloud.cloudnative-pg.io, parameters: { barmanObjectName: bucket, serverName: pg-eu-2 } } }
    - { name: pg-us, plugin: { name: barman-cloud.cloudnative-pg.io, parameters: { barmanObjectName: bucket, serverName: pg-us } } }
```

## A Planned Move

From one cluster to a new one with a later Kubernetes, directly. It was run once. Every acknowledged row was there afterwards. The two Kubernetes versions weren't written down.

| | |
| --- | --- |
| Clusters | `pg-a`, with a node for each instance and one for clients, and `pg-b`, both on one Docker network |
| Postgres | The same image and operator as above. Three instances on `pg-a` and one synchronous replica (`postgresql: { synchronous: { method: any, number: 1 } }`), two on `pg-b`, each on a node of its own |
| From outside | Service `pg-outside` as above, on both |
| `pg-b` | `bootstrap: { pg_basebackup: { source: pg-a } }`, `replica: { self: pg-b, primary: pg-a, source: pg-a }`, and an external cluster for each side, with `connectionParameters` and keys as for "directly" above |
| Keys | Secrets `pg-replication` and `pg-ca` of `pg-a`, which `pg-b` had copies of |

**The pgbouncer** is `ghcr.io/cloudnative-pg/pgbouncer:1.26.1`, a container on the same network. The writer connects to it, and it to the primary:

```ini
[databases]
app = host=<node of the primary's cluster> port=30432 dbname=app user=app password=<password>
[pgbouncer]
listen_addr = 0.0.0.0
listen_port = 5432
unix_socket_dir = /tmp
auth_type = any
pool_mode = transaction
max_prepared_statements = 100
admin_users = app
server_tls_sslmode = require
ignore_startup_parameters = extra_float_digits
server_login_retry = 1
```

Queries are held with `psql -h /tmp -p 5432 -U app pgbouncer -c 'PAUSE app'` and let go with `RESUME app`. To point it at the other cluster, change `host` and send `RELOAD` before `RESUME`.

| # | Step | |
| --- | --- | --- |
| 1 | Both sides are given both `externalClusters`, and `replica` | It can be added to a primary that runs |
| 2 | New side: `primaryUpdateStrategy: supervised` | A promoted copy restarts once more, 16 to 73 seconds later. This has it wait |
| 3 | Hold the queries (`PAUSE app`) | |
| 4 | Old side: `replica.primary` = the new one, `promotionToken: null` | A token from an earlier switch has to go first, or CloudNativePG refuses |
| 5 | Wait for `status.demotionToken` on the old side | It has stopped, and this is the handover |
| 6 | New side: `replica: { primary: <new>, source: <old>, promotionToken: <the token> }` | |
| 7 | Wait for `pg_is_in_recovery()` to be `f`, point the pgbouncer there, let the queries go | Held 9 seconds |
| 8 | Wait for the phase `Waiting for user action`, hold again, [switch to a replica](#switching-to-a-replica), let go | Held 15 seconds |
| 9 | `primaryUpdateStrategy: unsupervised` | |

### Switching to a replica

What `kubectl cnpg promote` does, as a patch of the Cluster's status, with a healthy instance that isn't the primary:

```sh
kubectl -n db patch cluster pg --subresource=status --type merge -p '{"status":{
  "targetPrimary":"pg-2","targetPrimaryTimestamp":"2026-12-28T19:13:56.000000Z",
  "phase":"Switchover in progress","phaseReason":"Switching over to pg-2"}}'
```

It is over when `status.currentPrimary` is that instance and `pg_is_in_recovery()` there is `f`.

### The password

CloudNativePG makes a new hash of the owner's password at each promotion (its issue 11676), and a pooler's cached login then fails. The owner's Secret held the hash instead of the password, which kept it the same.

## Still to Try

Before anything is built on them. All need the setup of [losing a region](#losing-a-region). The second needs the pgbouncer of [the planned move](#a-planned-move) as well, and the third what is in its row.

| # | Question | How | If not |
| --- | --- | --- | --- |
| 1 | Can the hub tell that a copy follows through a bucket, and how far behind it is? | Stop the primary's archiving for ten minutes, and look for anything in the copy's Cluster, its Pods or its metrics that changes. `pg_last_xact_replay_timestamp()` is what has to be known | A small checker beside the copy, which writes what it finds to an object |
| 2 | Does a planned switch through a bucket lose nothing? | The nine steps, with the bucket as the only way between them, five times | Planned moves need the direct way |
| 3 | Do the roles in a manifest do all of it? | Apply what the [definition renders](01-building-it.md#rendering-a-role) for each role in turn, with nothing patched by hand. Stop the primary for five minutes, and try a write on the copy every second. Then promote it and demote the other, by applying again only. Look at three things that the definition takes for granted: that CloudNativePG lets `bootstrap` change on a database that is there, and ignores it; that a `promotionToken` may go from the manifest once it was used; and that a copy made with a new `serverName` starts. Stopping the hub needs one, so it is in the [live run](01-building-it.md#tests) | The definition ships the missing steps |
| 4 | Is an old `demotionToken` still in the status after that side was promoted again? | Switch there, back, and there again | Nothing: KubeVela compares it with the one from before, as the rules have it already |
