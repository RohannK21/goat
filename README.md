<<<<<<< HEAD
# GoAT — Go Autonomous Troubleshooter

GoAT is an observability platform built around Go, Prometheus, and Grafana. Phase 1 runs a local host exporter, scrapes it with Prometheus, and provisions a Grafana dashboard for CPU, memory, load, filesystem, and network metrics.

For a plain-language explanation of the files, how Prometheus works, and the roadmap for integrations and troubleshooting, see [ABOUT_PROJECT.txt](ABOUT_PROJECT.txt).

## Phase 1 architecture

```text
Current Linux computer
  └── node_exporter :9100 (host CPU, memory, disk, network, and system metrics)
        └── Prometheus :9090 (15-second scrape interval, 15-day retention)
              └── Grafana :3000 (provisioned Prometheus datasource and host dashboard)
```

The existing Go collector package is the foundation for future Go-based collection workflows. In this phase Prometheus scrapes node_exporter directly, so the exporter’s metric types and labels remain intact.

## Requirements

- Go 1.26 or newer for Go package checks
- Docker Engine and the Docker Compose plugin
- Linux host (node_exporter uses host PID/network namespaces and read-only host filesystem mounts)

## Run locally

```sh
docker compose up -d
```

Open:

- Grafana: <http://localhost:3001> — sign in with `admin` / `admin` unless `GRAFANA_ADMIN_PASSWORD` is set
- Prometheus: <http://localhost:9090>
- node_exporter metrics: <http://localhost:9100/metrics>

Set a non-default Grafana password before starting the stack:

```sh
GRAFANA_ADMIN_PASSWORD='choose-a-password' docker compose up -d
```

In Prometheus, check **Status → Targets** and verify that both `prometheus` and `node-exporter` are `UP`. In Grafana, open **Dashboards → Goat → Local host overview**.

The Grafana and Prometheus web ports are bound to loopback. node_exporter uses host networking so it can observe host network interfaces; its port 9100 listens on host interfaces. Restrict access to that port with the host firewall on machines reachable from an untrusted network.

Stop the stack with `docker compose down`. Prometheus and Grafana data are kept in named volumes; remove them explicitly with `docker compose down -v` only when you want to delete stored metrics and dashboards.

## Development

```sh
make test
make check
```

Prometheus scrape settings are in [`configs/prometheus.yml`](configs/prometheus.yml); Grafana datasource, dashboard provisioning, and dashboard JSON are under [`configs/grafana`](configs/grafana).
=======
# Go.A.T
Go Autonomous Troubleshooter
>>>>>>> origin/main
