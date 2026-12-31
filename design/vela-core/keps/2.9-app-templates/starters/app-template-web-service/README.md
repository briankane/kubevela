# Web Service

Runs your own image as a web service. You give it the image and the port it listens on; everything else has a default.

## What you get

- The number of copies you ask for, or autoscaling between that and a most.
- An address inside the cluster: `http://<application>.<namespace>:<port>`.
- A public address, if you give a host. It needs an ingress controller, and the host must already point at it.
- A readiness check on the health path, or on the port where there is none.

## Connecting it to a database

Read the address and password from the Secret the database makes, under **Environment From Secrets**. For an application named
`shop-db` made from the PostgreSQL template:

| Name | Secret | Key |
| --- | --- | --- |
| `DATABASE_URL` | `shop-db-app` | `uri` |

For one named `shop-cache` made from the Redis template, set `REDIS_HOST` to `shop-cache` under **Environment**, and:

| Name | Secret | Key |
| --- | --- | --- |
| `REDIS_PASSWORD` | `shop-cache` | `password` |

Both must be in the same namespace as the service.
