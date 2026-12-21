package config

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/seb-pereira141/birdstation/capture"
)

type Config struct {
	USBCameras []capture.USBConfig `json:"usb_cameras"`
}

func Load(path string) (Config, error) {
	jsonConfig, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{}
	err = json.Unmarshal(jsonConfig, &cfg)
	if err != nil {
		return Config{}, err
	}
	err = cfg.Validate()
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg Config) Validate() error {
	names := make(map[string]bool)
	for _, config := range cfg.USBCameras {
		err := config.Validate()
		if err != nil {
			return err
		}
		_, exists := names[config.Name]
		if exists {
			return errors.New("camera name duplicated")
		}
		names[config.Name] = true
	}
	return nil
}

func (cfg Config) GetUSBCamera(name string) (capture.USBConfig, error) {
	for _, config := range cfg.USBCameras {
		if config.Name == name {
			return config, nil
		}
	}
	return capture.USBConfig{}, errors.New("USB camera configuration not found")
}
