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
	return cfg, nil
}

func (cfg Config) GetUSBCamera(name string) (capture.USBConfig, error) {
	for _, config := range cfg.USBCameras {
		if config.Name == name {
			return config, nil
		}
	}
	return capture.USBConfig{}, errors.New("USB camera configuration not found")
}
