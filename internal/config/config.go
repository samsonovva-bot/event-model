package config

import (
	"myapp/pkg/logger"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Isdebug *bool `yaml:"is_debug"`
	Listen  struct {
		Type   string `yaml:"type"`
		BindId string `yaml:"bind_id"`
		Port   string `yaml:"port"`
	} `yaml:"listen"`
}

var instance *Config
var once sync.Once

func GetConfig() *Config {
	once.Do(func() {
		loger := logger.GetLogger()

		loger.Info("read application config")
		instance = &Config{}
		err := cleanenv.ReadConfig("config.yml", instance)
		if err != nil {
			cleanenv.GetDescription(instance, nil)
			loger.Info()
			loger.Fatal(err)
		}
	})
	return instance
}
