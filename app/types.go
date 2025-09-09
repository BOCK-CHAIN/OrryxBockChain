package main

// AppConfig holds the application configuration
type AppConfig struct {
	LogLevel string `mapstructure:"log_level"`
	DataDir  string `mapstructure:"data_dir"`
	ABCIPort int    `mapstructure:"abci_port"`
	HTTPPort int    `mapstructure:"http_port"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *AppConfig {
	return &AppConfig{
		LogLevel: "info",
		DataDir:  "data",
		ABCIPort: 26658,
		HTTPPort: 8080,
	}
}
