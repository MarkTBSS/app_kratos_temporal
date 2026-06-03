package conf

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	HTTP HTTPConfig
}

type HTTPConfig struct {
	Addr string
}
