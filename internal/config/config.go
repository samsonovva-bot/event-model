package config

import (
	"sync"

	"myapp/pkg/logger"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Isdebug bool `yaml:"is_debug"`
	Listen  struct {
		Type   string `yaml:"type"`
		BindId string `yaml:"bindid"`
		Port   string `yaml:"port"`
	} `yaml:"listen"`
	Storge StorageConfig `yaml:"storage"`
	SMTP   SMTPConfig    `yaml:"smtp"`
}

type StorageConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Database string `yaml:"database"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type SMTPConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	From     string `yaml:"from"`
}

var instance Config
var once sync.Once

func GetConfig() Config {
	once.Do(func() {
		loger := logger.GetLogger()
		loger.Info("read application config")

		err := cleanenv.ReadConfig("config.yml", &instance)
		if err != nil {
			help, _ := cleanenv.GetDescription(&instance, nil)
			loger.Info(help)
			loger.Fatal(err)
		}
	})

	return instance
}
