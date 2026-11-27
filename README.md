# kea-operator

A Kubernetes operator that runs [ISC Kea](https://www.isc.org/kea/) DHCPv4
servers, e.g. for PXE-booting physical hosts, with hot-standby HA and a REST
API for managing subnets and client classes.

API group: `kea.unkin.net/v1alpha1`.

## Custom resources

| Kind | Purpose |
|------|---------|
| **KeaCluster** | Spawns a StatefulSet of `kea-dhcp4` + `kea-ctrl-agent` pods, an HA control channel, and an anycast DHCP `Service`. Holds global config (domain, lease times, NTP, PXE option-defs). |
| **KeaSubnet** | One DHCPv4 subnet referenced to a KeaCluster (`clusterRef`). CIDR, optional pools, routers, DNS, domain, next-server. Pool-less subnets are declared so relayed requests are still serviced. |
| **KeaClientClass** | PXE boot class matched on client architecture (option 93), e.g. `legacy` → `/undionly.kpxe`, `uefi-64` → `/ipxe.efi`. |
| **KeaAPI** | Spawns the Terraform-friendly REST API service (see below). |

The **KeaCluster** controller lists the matching subnets and client classes,
renders a deterministic `kea-dhcp4.conf` (+ `kea-ctrl-agent.conf`) into a
ConfigMap, and rolls the StatefulSet via a config-hash annotation stamped on the
pod template. Ready pods are additionally
hot-reloaded best-effort via the kea-ctrl-agent REST control channel
(`config-reload`), analogous to `rndc reconfig`.

## HA design

**Mode: hot-standby, memfile lease DB (non-persistent).** PXE leases are
ephemeral, low-volume, and drawn from tiny pools (`.200–.220`). Hot-standby
keeps a single active primary answering all DHCP with a warm secondary that
syncs leases over the HA control channel and auto-promotes on primary failure —
avoiding the split-pool double-allocation two uncoordinated servers would cause.
Load-balancing mode is also selectable via `spec.ha.mode`.

Kea HA needs a **stable per-peer identity** (each server must know which peer it
is, and peers reference each other by stable URL). That is exactly why this
operator uses a **StatefulSet** rather than a bare
Deployment: pods get stable ordinals (`<cluster>-0`, `<cluster>-1`) and headless
DNS, an initContainer derives `this-server-name` from the ordinal, and the peer
URLs are DNS names (never pod IPs, so the config hash never loops).

Startup preconditions live in a `kea-init` initContainer (a committed,
shellcheck-clean `internal/kea/scripts/init.sh` embedded via `go:embed` and
parameterised by env vars — no shell is interpolated in Go). It hardens the
shared run dir to `0750`, substitutes `this-server-name` from the pod ordinal,
stages both configs into the shared `emptyDir`, and bounded-waits for the HA
peer DNS to resolve (`kea-dhcp4 -t`, failing loud after the cap so the kubelet
restarts it). The main `kea-dhcp4` and `kea-ctrl-agent` containers then exec kea
directly with no wrapper shell.

### Anycast routing caveat

The DHCP `Service` is a `LoadBalancer` intended to receive an anycast IP;
routers relay unicast to it. Under hot-standby the standby does not answer while
the primary is up, so the anycast VIP should be pinned to the active peer
(local traffic policy / active-peer endpoint selection).

## REST API (KeaAPI)

A separate binary (`cmd/api`) spawned by the `KeaAPI` CRD. It is a Terraform-
friendly CRUD facade over the `KeaSubnet` / `KeaClientClass` CRs — an
alternative to managing the CRs directly:

- `PUT/GET/DELETE /api/v1/subnets/{name}` and `.../clientclasses/{name}`, plus
  list endpoints. Stable client-supplied IDs (the CR name, from the URL path).
- `PUT` is an idempotent upsert returning the canonical object (200); `DELETE`
  returns 204; `GET` on a missing resource returns 404 (drives provider drift
  handling). Error bodies are `{"error": "..."}`.
- Auth: bearer token (constant-time compare, fail-closed) from `KEA_API_TOKEN`,
  sourced from a k8s Secret the operator generates if absent (or pre-seeds).

The API is designed so a Terraform provider can wrap it trivially (full-object
PUT, canonical GET, 404 semantics).

## Build & release

- `make test` — `go test -race` over `./api/... ./internal/...`.
- `make generate` — regenerates deepcopy, CRDs, RBAC, and the `install.yaml`
  bundle (all committed).
- `make patch|minor|major` — publishes a GitHub release `vX.Y.Z` with generated
  notes and pushes the tag, which builds and pushes the images.

Images (all on `linux/amd64`, tagged with the release and `latest`):

- `ghcr.io/iuclabs/kea-operator` — the operator (distroless, built with ko).
- `ghcr.io/iuclabs/kea-api` — the REST API (distroless, built with ko).
- `ghcr.io/iuclabs/kea` — the Kea workload image (`Dockerfile.kea`), AlmaLinux 9
  with the EPEL kea packages.

Source: https://github.com/IUCLabs/kea-operator
