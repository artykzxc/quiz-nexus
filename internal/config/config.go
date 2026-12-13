package config

type Config struct {
	AdminAddr  string
	PlayerAddr string
}

func Default() Config { return Config{AdminAddr: "127.0.0.1:8787", PlayerAddr: "0.0.0.0:8788"} }
