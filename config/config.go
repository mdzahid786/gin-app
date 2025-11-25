package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	DbHost   string `yaml:"db_host"`
	DbUser   string `yaml:"db_user"`
	DbPass   string `yaml:"db_pass"`
	DbName   string `yaml:"db_name"`
	HTTPHost string `yaml:"http_host"`
}

func MustLoad() *Config {
	var configPath = os.Getenv("CONFIG_PATH")
	if configPath == "" {
		flagConfig := flag.String("config", "", "Config Path not found")
		flag.Parse()
		if *flagConfig == "" {
			log.Fatal("CONFIG_PATH or --config must be set")
		}
		configPath = *flagConfig
	}

	_, err := os.Stat(configPath)
	if err != nil && os.IsNotExist(err) {
		log.Fatalf("Config file path does not exist %s", err.Error())
	}

	var cfg Config
	err = cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Failed to set the configuration %s", err.Error())
	}
	return &cfg
}
