package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Postgres   PostgresConfig   `yaml:"postgres"`
	ClickHouse ClickHouseConfig `yaml:"clickhouse"`
	Kafka      KafkaConfig      `yaml:"kafka"`
	Redis      RedisConfig      `yaml:"redis"`
	MinIO      MinIOConfig      `yaml:"minio"`
	Monitor    MonitorConfig    `yaml:"monitor"`
	Chains     []ChainConfig    `yaml:"chains"`
}

type ServerConfig struct {
	HTTPAddr string `yaml:"http_addr"`
	LogLevel string `yaml:"log_level"`
}

type PostgresConfig struct {
	DSN      string `yaml:"dsn"`
	MaxConns int32  `yaml:"max_conns"`
}

type ClickHouseConfig struct {
	Addr            string `yaml:"addr"`
	Database        string `yaml:"database"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	BatchSize       int    `yaml:"batch_size"`
	FlushIntervalMs int    `yaml:"flush_interval_ms"`
}

type KafkaConfig struct {
	Brokers       []string `yaml:"brokers"`
	TopicPrefix   string   `yaml:"topic_prefix"`
	ConsumerGroup string   `yaml:"consumer_group"`
}

type RedisConfig struct {
	Addr         string `yaml:"addr"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	WatchChannel string `yaml:"watch_channel"`
}

type MinIOConfig struct {
	Enabled            bool   `yaml:"enabled"`
	Endpoint           string `yaml:"endpoint"`
	AccessKey          string `yaml:"access_key"`
	SecretKey          string `yaml:"secret_key"`
	Bucket             string `yaml:"bucket"`
	UseSSL             bool   `yaml:"use_ssl"`
	ArchiveBlockWindow uint64 `yaml:"archive_block_window"`
}

type MonitorConfig struct {
	DefaultWebhookURL         string `yaml:"default_webhook_url"`
	LargeTransferETHThreshold string `yaml:"large_transfer_eth_threshold"`
}

type ChainConfig struct {
	ChainID        uint64         `yaml:"chain_id"`
	Name           string         `yaml:"name"`
	Layer          string         `yaml:"layer"`
	Dialect        string         `yaml:"dialect"`
	NativeSymbol   string         `yaml:"native_symbol"`
	L1ChainID      uint64         `yaml:"l1_chain_id"`
	Enabled        bool           `yaml:"enabled"`
	StartBlock     uint64         `yaml:"start_block"`
	LookbackBlocks uint64         `yaml:"lookback_blocks"`
	Sync           SyncConfig     `yaml:"sync"`
	Finality       FinalityConfig `yaml:"finality"`
	RPCEndpoints   []RPCConfig    `yaml:"rpc_endpoints"`
}

type SyncConfig struct {
	PollIntervalMs int    `yaml:"poll_interval_ms"`
	MaxBatchBlocks uint64 `yaml:"max_batch_blocks"`
	MaxLogRange    uint64 `yaml:"max_log_range"`
	MinLogRange    uint64 `yaml:"min_log_range"`
	FetchNativeTxs bool   `yaml:"fetch_native_txs"`
}

type FinalityConfig struct {
	Mode          string `yaml:"mode"`
	Confirmations uint64 `yaml:"confirmations"`
	MaxReorgDepth uint64 `yaml:"max_reorg_depth"`
}

type RPCConfig struct {
	URL    string  `yaml:"url"`
	QPS    float64 `yaml:"qps"`
	Weight int     `yaml:"weight"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.Server.HTTPAddr == "" {
		cfg.Server.HTTPAddr = ":8080"
	}
	if cfg.ClickHouse.BatchSize <= 0 {
		cfg.ClickHouse.BatchSize = 2000
	}
	if cfg.ClickHouse.FlushIntervalMs <= 0 {
		cfg.ClickHouse.FlushIntervalMs = 2000
	}
	if cfg.MinIO.ArchiveBlockWindow == 0 {
		cfg.MinIO.ArchiveBlockWindow = 100
	}
	return &cfg, nil
}
