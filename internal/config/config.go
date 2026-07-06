package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	DefaultPollIntervalSeconds = 120
	DefaultCooldownMinutes     = 30
	DefaultCurrencyLabel       = "INR"
	DefaultSoundFile           = "/System/Library/Sounds/Glass.aiff"
)

type Watch struct {
	Symbol    string  `yaml:"symbol"`
	Threshold float64 `yaml:"threshold"`
}

type Config struct {
	PollIntervalSeconds int     `yaml:"poll_interval_seconds"`
	MarketHoursOnly     bool    `yaml:"market_hours_only"`
	AlertCooldownMins   int     `yaml:"alert_cooldown_minutes"`
	CurrencyLabel       string  `yaml:"currency_label"`
	SoundFile           string  `yaml:"sound_file"`
	Watches             []Watch `yaml:"watches"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	cfg := Config{
		PollIntervalSeconds: DefaultPollIntervalSeconds,
		MarketHoursOnly:     true,
		AlertCooldownMins:   DefaultCooldownMinutes,
		CurrencyLabel:       DefaultCurrencyLabel,
		SoundFile:           DefaultSoundFile,
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	cfg.SoundFile = resolveSoundPath(path, cfg.SoundFile)
	return cfg, nil
}

func (c Config) Validate() error {
	if c.PollIntervalSeconds <= 0 {
		return errors.New("poll_interval_seconds must be greater than 0")
	}
	if c.AlertCooldownMins < 0 {
		return errors.New("alert_cooldown_minutes cannot be negative")
	}
	if c.CurrencyLabel == "" {
		return errors.New("currency_label is required")
	}
	if c.SoundFile == "" {
		return errors.New("sound_file is required")
	}
	if len(c.Watches) == 0 {
		return errors.New("at least one watch is required")
	}

	for i, watch := range c.Watches {
		if watch.Symbol == "" {
			return fmt.Errorf("watches[%d].symbol is required", i)
		}
		if watch.Threshold <= 0 {
			return fmt.Errorf("watches[%d].threshold must be greater than 0", i)
		}
	}

	return nil
}

func resolveSoundPath(configPath, soundFile string) string {
	if filepath.IsAbs(soundFile) {
		return soundFile
	}
	return filepath.Join(filepath.Dir(configPath), soundFile)
}
