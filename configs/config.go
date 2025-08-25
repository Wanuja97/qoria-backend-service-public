package configs

import (
	"backend-service/logger"

	"github.com/spf13/viper"
)

type Config struct {
	DBHost         string `mapstructure:"POSTGRES_HOST"`
	DBUserName     string `mapstructure:"POSTGRES_USER"`
	DBUserPassword string `mapstructure:"POSTGRES_PASSWORD"`
	DBName         string `mapstructure:"POSTGRES_DB"`
	DBPort         string `mapstructure:"POSTGRES_PORT"`
	ServerPort     string `mapstructure:"PORT"`
	AppEnv         string `mapstructure:"APP_ENV"`
	DBLogLevel     string `mapstructure:"DB_LOG_LEVEL"`
	ClientOrigin   string `mapstructure:"CLIENT_ORIGIN"`
	JWTSecret      string `mapstructure:"JWTSecret"`
	RedisAddr      string `mapstructure:"REDIS_ADDR"`
}

func LoadConfig(path string) (config Config, err error) {
	logger.Logger.Info("Loading configuration from path: ", path)
	viper.AddConfigPath(path)
	viper.SetConfigType("env")
	viper.SetConfigName("app")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to read configuration")
		return
	}
	err = viper.Unmarshal(&config)
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to unmarshal configuration")
	} else {
		logger.Logger.Info("Configuration loaded successfully")
	}
	return
}
