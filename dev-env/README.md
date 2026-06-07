# Zadig Local Dev

This directory contains everything needed to run the first-party Zadig services
(`aslan`, `user`, `hub-server`, `cron`) for local development.

## TL;DR

```bash
# 1. Build the Go binaries (cross-compiled for the K8s node arch)
export PATH=/usr/local/go/bin:$PATH
export GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct
export HTTPS_PROXY=http://127.0.0.1:7897
for svc in aslan user hub-server cron; do
  CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -o dev/$svc-linux-arm64 ./cmd/$svc
done
# also build the dev-runner wrapper
go build -o dev/dev-runner ./cmd/dev-runner

# 2. Build Docker images (Docker Desktop shares its daemon with the local K8s cluster,
#    so no registry push is required)
for svc in aslan user hub-server cron; do
  docker build -f dev/Dockerfile.$svc -t $svc:dev dev/
done

# 3. Install the chart into the `zadig-oss` namespace
kubectl create namespace zadig-oss
helm install zadig-oss ./zadig \
  --namespace zadig-oss \
  -f dev-env/values-override.yaml
```

> **Note:** `GOARCH=arm64` matches the K8s node architecture on Apple-Silicon
> Docker Desktop. If you're on `linux/amd64`, change it to `amd64`. To detect:
> `kubectl get nodes -o jsonpath='{.items[0].status.nodeInfo.architecture}'`

## Layout

| File / Dir | Purpose |
|---|---|
| `values-override.yaml` | Helm values to install Zadig in `zadig-oss` with local images and `frontend.replicas: 0` (skip zadig-portal) |
| `aslan.env` / `user.env` / `hub-server.env` / `cron.env` | Env-var dumps from the live cluster's ConfigMaps, with K8s service hostnames replaced by `localhost` (port-forward targets) |
| `Makefile` | Convenience targets: `make build`, `make port-forward`, `make scale-down`, `make status` |
| `../dev/Dockerfile.<svc>` | Minimal Dockerfiles that copy the prebuilt `*-linux-arm64` binaries onto `alpine:3.18` |
| `../dev/<svc>-linux-arm64` | Cross-compiled Go binaries (built above) |
| `../dev/dev-runner` | Dev-mode wrapper that loads a `.env`, then execs the real binary |
| `../etc/encryption/aes` | The 32-byte AES key (extracted from the cluster's `zadig-aes-key` secret), used by the dev-runner chroot trick so `fsutil.Root()` resolves `/etc/encryption/aes` here |
| `../cmd/dev-runner/main.go` | The wrapper source |

## Why each of these exists

### Cross-compile with `GOOS=linux GOARCH=arm64`

The K8s node is `linux/arm64` (Apple-Silicon Docker Desktop). Plain `go build`
produces a Mach-O binary that won't run in a Linux container — you must set
`GOOS=linux` and the matching `GOARCH`.

### Local proxy (`127.0.0.1:7897`)

The Zadig repo pulls dependencies from `proxy.golang.org` / `goproxy.cn`. On
some networks, IPv6 routing to those hosts is unreliable. Setting
`HTTPS_PROXY=http://127.0.0.1:7897` (a local HTTP proxy like Clash Verge)
forces Go module downloads over the local proxy and works around the IPv6
timeouts.

### `frontend.replicas: 0`

The chart doesn't have a `tags.frontend` toggle, but it does respect
`frontend.replicas`. Setting it to 0 leaves the `zadig-portal` Deployment
defined (so subsequent `helm upgrade` calls are happy) but doesn't run any
pods — perfect for backend-only dev.

### `dev-runner` chroot

In-cluster, the aslan/hub-server services read `/etc/encryption/aes` via
`fsutil.Root()`. To replicate this locally without `sudo`, the dev-runner calls
`fsutil.Chroot(<project-root>)` and we've created
`<project>/etc/encryption/aes` with the same key value as the cluster's
`zadig-aes-key` secret.

> ⚠️  The chroot is in-process, so it **does not** carry over to the exec'd
> binary — only the AES key, K8s namespace, etc. are preserved. We keep the
> in-cluster dev-runner path around for future use; the recommended path now
> is to deploy via helm into the `zadig-oss` namespace (see above).

### Helm chart dependency subcharts

`Chart.yaml` lists three subchart dependencies:
- `minio` (https://charts.min.io/)
- `dex` (https://charts.dexidp.io)
- `gloo` (https://storage.googleapis.com/solo-public-helm)

The first two are pulled by `helm dependency update`. `gloo` is installed
in-cluster already; you can disable it via `proxy.enable: false` (and the
chart will use the simpler nginx-based gateway).

## Endpoints after install

| Service | Port | Notes |
|---|---|---|
| `aslan` (K8s svc) | 25000 | Core Zadig API |
| `user` (K8s svc) | 80, 8080 | User & RBAC + gRPC for gloo ext-authz |
| `hub-server` (K8s svc) | 26000 | Cluster/agent coordination |
| `cron` (K8s svc) | n/a | In-cluster scheduler, no HTTP server |
| `kr-mongodb` | 27017 | Bitnami-style Mongo sub-install |
| `kr-mysql` | 3306 | Bitnami-style MySQL sub-install |
| `kr-redis` | 6379 | Bitnami-style Redis sub-install |
| `kr-minio` | 9000 (+9001 console) | MinIO object storage |
| `zadig-default-dex` | 5556 (OIDC), 5558 (gRPC) | OIDC provider |
| `gateway` | 443 | API gateway (skipped if `proxy.enable: false`) |

Port-forward any of these to your laptop with:

```bash
kubectl port-forward -n zadig-oss svc/<name> <local-port>:<service-port>
```

## Tear-down

```bash
helm uninstall zadig-oss --namespace zadig-oss
kubectl delete namespace zadig-oss
```
