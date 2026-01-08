## Setup

Copy `.env.example` to `.env` and fill in the fields.

**Create cockroach local single-node cluster:**

```nu
cockroach cert create-ca --certs-dir=certs --ca-key=cets/stock-app/ca.key

cockroach cert create-node localhost (hostname) --certs-dir=certs --ca-key=certs/stock-app/ca.key

cockroach cert create-client root --certs-dir=certs --ca-key=certs/stock-app/ca.key

cockroach start-single-node --certs-dir=certs --listen-addr=localhost:26257 --http-addr=localhost:8888
```

