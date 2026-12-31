package config

import (
	"github.com/fsnotify/fsnotify"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// FileSetting sets configurations.
type FileSetting struct {
	ConfigPath            string
	ConfigFileName        string
	SlackOauthAccessToken string
}

// NewConfigFile to read config
func NewConfigFile(setting *FileSetting) *Config {
	// -------------------------------------------------------------
	// get config
	// -------------------------------------------------------------
	viper.AddConfigPath(setting.ConfigPath) // path to look for the config file in
	viper.SetConfigName(setting.ConfigFileName)
	viper.SetConfigType("yaml") // can viper.SetConfigType("YAML")
	viper.AutomaticEnv()
	err := viper.ReadInConfig() // Find and read the config file
	if err != nil {
		panic("viper can't read config.")
	}
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		// use logger instead of fmt.Println
		log := logrus.New()
		log.Infof("ConfigHandler file changed: %s", e.Name)
	})
	return buildConfig(
		viper.GetString("logger.formatter"),
		viper.GetString("logger.out"),
		viper.GetString("logger.level"),
		setting.SlackOauthAccessToken,
	)
}
