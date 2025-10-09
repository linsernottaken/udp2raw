package config

import (
	"fmt"
	"net"
	"strconv"

	"udp2raw/internal/utils"

	"github.com/BurntSushi/toml"
)

// Config holds client or server configuration
type Config struct {
	Mode          string `toml:"mode"`            // "icmp" or "tcp"
	UDPListenAddr string `toml:"udp_listen_addr"` // e.g., "0.0.0.0:12345"
	UDPListenIP   string // "0.0.0.0"
	UDPListenPort int    // 12345
	ICMPListenIP  string `toml:"icmp_listen_ip"`
	RemoteIP      string `toml:"remote_ip"`   // e.g., "192.168.1.100"
	PacketSize    int    `toml:"packet_size"` // UDP buffer size
	BufferSize    int    `toml:"buffer_size"` // pipe buffer sizes
	LogLevel      string `toml:"log_level"`   // "debug", "info", "warn", "error"
	LogFile       string `toml:"log_file"`    // Path to log file, empty for console only
	Password      string `toml:"password"`
}

// Validate checks if the config is valid
func (c *Config) Validate() error {
	if c.Mode != "icmp" && c.Mode != "tcp" {
		return fmt.Errorf("invalid mode: %s (must be icmp or tcp)", c.Mode)
	}
	if c.BufferSize <= 0 {
		return fmt.Errorf("invalid buffer size: %d", c.BufferSize)
	}
	if c.PacketSize <= 0 {
		return fmt.Errorf("invalid packet size: %d", c.PacketSize)
	}
	if c.LogLevel != "debug" && c.LogLevel != "info" && c.LogLevel != "warn" && c.LogLevel != "error" {
		return fmt.Errorf("invalid log level: %s", c.LogLevel)
	}

	ip, port, err := net.SplitHostPort(c.UDPListenAddr)
	if err != nil {
		return fmt.Errorf("invalid client listen address: %s", c.UDPListenAddr)
	}

	c.UDPListenIP = ip
	c.UDPListenPort, err = strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("invalid udp listen port: %s", port)
	}

	if c.LogFile == "" {
		return fmt.Errorf("invalid log file name: %s", c.LogFile)
	}

	if _, ok := utils.LogLevels[c.LogLevel]; !ok {
		return fmt.Errorf("invalid log level: %s", c.LogLevel)
	}

	if c.Password == "" {
		return fmt.Errorf("invalid password: %s", c.Password)
	}

	return nil
}

func LoadFromFile(filename string) (*Config, error) {
	var cnf Config
	_, err := toml.DecodeFile(filename, &cnf)
	if err != nil {
		return nil, fmt.Errorf("failed to load TOML config: %w", err)
	}
	if err := cnf.Validate(); err != nil {
		return nil, err
	}

	if err := utils.SetupLogger(utils.LoggerConfig{Level: cnf.LogLevel, FilePath: cnf.LogFile}); err != nil {
		return nil, fmt.Errorf("failed to setup logger: %w", err)
	}
	return &cnf, nil
}
