package config

import (
	"io"
	"os"
	"path"

	"github.com/sblinch/kdl-go"
	"github.com/yuioto/pm"
)

const filename = "config.kdl"

var dir, _ = os.UserConfigDir()
var configDir = path.Join(dir, pm.Name)
var configPath = path.Join(configDir, filename)

type Config struct {
	Storage string
}

func NewDefault() *Config {
	return &Config{
		Storage: "rm",
	}
}

func Load() (*Config, error) {
	f, err := os.Open(configPath)
	if err != nil {
		return &Config{}, err
	}
	defer f.Close()

	if os.IsNotExist(err) {
		defaultConfig := NewDefault()
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return nil, err
		}

		f, err := os.Create(configPath)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		if err := Encode(f, defaultConfig); err != nil {
			return nil, err
		}

		return defaultConfig, nil
	}

	return Decode(f)
}

func Encode(writer io.Writer, config *Config) error {
	encoder := kdl.NewEncoder(writer)
	if err := encoder.Encode(config); err != nil {
		return err
	}

	return nil
}

func Decode(reader io.Reader) (*Config, error) {
	decoder := kdl.NewDecoder(reader)
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
