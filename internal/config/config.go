package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	Env         string `yaml:"env"`
	StoragePath string `yaml:"storage_path"`
	TokenSecret string `yaml:"token_secret"`
	HTTPServer  `yaml:"http_server"`
}
type HTTPServer struct {
	Address string `yaml:"address"`
}

func MustLoad() Config {
	configPath := "config/local.yaml"

	var config Config
	err := cleanenv.ReadConfig(configPath, &config)
	if err != nil {
		panic(err)
	}
	return config
}
