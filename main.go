package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
	Exporter struct {
		Timeout time.Duration `yaml:"timeout"`
	} `yaml:"exporter"`
}

func loadConfig(path string) (*Config, error) {
	cfg := &Config{}
	cfg.Server.Host = "localhost"
	cfg.Server.Port = 19132
	cfg.Exporter.Timeout = 3 * time.Second

	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if err := yaml.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

var pingPacket = []byte{
	0x01,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0xff, 0xff, 0x00, 0xfe, 0xfe, 0xfe, 0xfe,
	0xfd, 0xfd, 0xfd, 0xfd, 0x12, 0x34, 0x56, 0x78,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
}

type bedrockStatus struct {
	online    int
	max       int
	version   string
	motd      string
	latencyMs float64
}

func queryBedrock(host string, port int, timeout time.Duration) (*bedrockStatus, error) {
	conn, err := net.DialTimeout("udp", fmt.Sprintf("%s:%d", host, port), timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(timeout))

	start := time.Now()
	if _, err := conn.Write(pingPacket); err != nil {
		return nil, err
	}
	buf := make([]byte, 2048)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	latency := time.Since(start).Seconds() * 1000

	data := buf[1:n] // skip packet ID
	if len(data) < 35 {
		return nil, fmt.Errorf("response too short")
	}
	nameLen := binary.BigEndian.Uint16(data[32:34])
	end := 34 + int(nameLen)
	if len(data) < end {
		return nil, fmt.Errorf("response truncated")
	}
	fields := strings.Split(string(data[34:end]), ";")
	if len(fields) < 6 {
		return nil, fmt.Errorf("unexpected field count: %d", len(fields))
	}
	online, err := strconv.Atoi(fields[4])
	if err != nil {
		return nil, err
	}
	max, err := strconv.Atoi(fields[5])
	if err != nil {
		return nil, err
	}
	return &bedrockStatus{
		online:    online,
		max:       max,
		version:   fields[3],
		motd:      fields[1],
		latencyMs: latency,
	}, nil
}

type mcCollector struct {
	cfg      *Config
	up       *prometheus.Desc
	online   *prometheus.Desc
	maxDesc  *prometheus.Desc
	latency  *prometheus.Desc
}

func newCollector(cfg *Config) *mcCollector {
	labels := prometheus.Labels{
		"host": cfg.Server.Host,
		"port": strconv.Itoa(cfg.Server.Port),
	}
	return &mcCollector{
		cfg: cfg,
		up: prometheus.NewDesc(
			"minecraft_up",
			"1 if the Minecraft Bedrock server is reachable, 0 otherwise.",
			nil, labels,
		),
		online: prometheus.NewDesc(
			"minecraft_players_online",
			"Number of players currently online.",
			nil, labels,
		),
		maxDesc: prometheus.NewDesc(
			"minecraft_players_max",
			"Maximum number of players allowed.",
			nil, labels,
		),
		latency: prometheus.NewDesc(
			"minecraft_latency_ms",
			"Round-trip latency to the server in milliseconds.",
			nil, labels,
		),
	}
}

func (c *mcCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.up
	ch <- c.online
	ch <- c.maxDesc
	ch <- c.latency
}

func (c *mcCollector) Collect(ch chan<- prometheus.Metric) {
	status, err := queryBedrock(c.cfg.Server.Host, c.cfg.Server.Port, c.cfg.Exporter.Timeout)
	if err != nil {
		log.Printf("query failed: %v", err)
		ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 0)
		return
	}
	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 1)
	ch <- prometheus.MustNewConstMetric(c.online, prometheus.GaugeValue, float64(status.online))
	ch <- prometheus.MustNewConstMetric(c.maxDesc, prometheus.GaugeValue, float64(status.max))
	ch <- prometheus.MustNewConstMetric(c.latency, prometheus.GaugeValue, status.latencyMs)
}

func main() {
	listenAddr := flag.String("listen-addr", ":9155", "address to listen on")
	server := flag.String("server", "", "Minecraft Bedrock server address (host:port), overrides config file")
	flag.Parse()

	cfgPath := "mc-exporter.yaml"
	if flag.NArg() > 0 {
		cfgPath = flag.Arg(0)
	}

	cfg, err := loadConfig(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if *server != "" {
		host, portStr, err := net.SplitHostPort(*server)
		if err != nil {
			log.Fatalf("invalid --server: %v", err)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			log.Fatalf("invalid --server port: %v", err)
		}
		cfg.Server.Host = host
		cfg.Server.Port = port
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(newCollector(cfg))

	http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `<a href="/metrics">metrics</a>`)
	})

	log.Printf("mc-exporter listening on %s (server: %s:%d)",
		*listenAddr, cfg.Server.Host, cfg.Server.Port)
	log.Fatal(http.ListenAndServe(*listenAddr, nil))
}
