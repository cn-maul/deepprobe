package config

type Config struct {
	Format           string
	Timeout          int
	Quiet            bool
	LogLevel         string
	IncludeSensitive bool
	Output           string
	Modules          []string
	Profile          string
}

func Default() *Config {
	return &Config{
		Format:           "json",
		Timeout:          3,
		Quiet:            false,
		LogLevel:         "info",
		IncludeSensitive: false,
		Output:           "",
		Modules:          []string{},
		Profile:          "",
	}
}
