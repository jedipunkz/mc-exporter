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

### Flags (recommended for Docker)

| Flag | Default | Description |
|---|---|---|
| `--server` | — | Bedrock server address (`host:port`), overrides config file |
| `--listen-addr` | `:9155` | Address to expose metrics on |

### Config file (optional)

If `mc-exporter.yaml` exists in the current directory (or a path is given as an argument), it is loaded. Flags take precedence over the file.

```yaml
server:
  host: localhost
  port: 19132

exporter:
  timeout: 3s
```

## Usage

### Run directly

```sh
go build -o mc-exporter .
./mc-exporter --server=localhost:19132            # flags only, no config file needed
./mc-exporter --listen-addr=:9200 config.yaml    # with config file
```

### Docker Compose

Edit `--server` in `docker-compose.yaml` to point to your Bedrock server, then:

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
