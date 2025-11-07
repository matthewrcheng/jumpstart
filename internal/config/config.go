package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	// DefaultLang string            `mapstructure:"default_lang"`
	DefaultDir string            `mapstructure:"default_dir"`
	IDEs       map[string]string `mapstructure:"ides"`
}

func LoadConfig() (*Config, error) {
	home, _ := os.UserHomeDir()
	configPath := filepath.Join(home, ".config", "jumpstart.yaml")

	viper.SetConfigFile(configPath)
	if err := viper.ReadInConfig(); err != nil {
		defaultConfig := Config{
			DefaultDir: filepath.Join(home, "Projects"),
			IDEs: map[string]string{
				"python": "code",
				"react":  "code",
				"go":     "code",
			},
		}
		viper.Set("default_dir", defaultConfig.DefaultDir)
		viper.Set("ides", defaultConfig.IDEs)
		if err := viper.WriteConfigAs(configPath); err != nil {
			return nil, err
		}
		return &defaultConfig, nil
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SetConfig(key, value string) (*Config, error) {
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	viper.Set(key, value)
	if err := viper.WriteConfig(); err != nil {
		return nil, err
	}
	config, err = LoadConfig()
	if err != nil {
		return nil, err
	}
	return config, nil
}
