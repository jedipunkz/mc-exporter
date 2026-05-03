# mc-exporter

Prometheus exporter for Minecraft Bedrock (vanilla) servers.

Queries the server via RakNet UDP ping and exposes player count and latency as Prometheus metrics.

## Metrics

| Metric | Type | Description |
|---|---|---|
| `minecraft_up` | gauge | `1` if the server responded, `0` otherwise |
| `minecraft_players_online` | gauge | Number of players currently online |
| `minecraft_players_max` | gauge | Maximum number of players allowed |
| `minecraft_latency_ms` | gauge | Round-trip latency in milliseconds |

All metrics carry `host` and `port` labels.

## Configuration

Copy `mc-exporter.yaml` and edit as needed:

```yaml
server:
  host: localhost
  port: 19132

exporter:
  timeout: 3s
```

The listen address is controlled by the `--listen-addr` flag (default: `:9155`).

## Usage

### Run directly

```sh
go build -o mc-exporter .
./mc-exporter                                        # uses mc-exporter.yaml in current directory
./mc-exporter --listen-addr=:9200 config.yaml        # custom port and config path
```

### Docker Compose

```sh
docker compose up -d
```

Metrics are available at `http://localhost:9155/metrics`.

## Prometheus scrape config

```yaml
scrape_configs:
  - job_name: minecraft
    static_configs:
      - targets: ["localhost:9155"]
```
