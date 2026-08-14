// Package collector loads targets, scrapes metrics, and stores the latest samples.
package collector

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Collector CollectorConfig `yaml:"collector"`
	Targets   []TargetConfig  `yaml:"targets"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type CollectorConfig struct {
	ScrapeInterval string `yaml:"scrape_interval"`
}

type TargetConfig struct {
	Name    string `yaml:"name"`
	URL     string `yaml:"url"`
	Enabled bool   `yaml:"enabled"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config cannot be nil")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d (must be between 1 and 65535)", c.Server.Port)
	}
	interval, err := time.ParseDuration(c.Collector.ScrapeInterval)
	if err != nil {
		return fmt.Errorf("invalid scrape interval %q: %w", c.Collector.ScrapeInterval, err)
	}
	if interval <= 0 {
		return fmt.Errorf("scrape interval must be positive: %q", c.Collector.ScrapeInterval)
	}
	if len(c.Targets) == 0 {
		return fmt.Errorf("at least one target is required")
	}
	seen := make(map[string]struct{})
	for i, target := range c.Targets {
		if strings.TrimSpace(target.Name) == "" {
			return fmt.Errorf("target name at index %d cannot be empty", i)
		}
		if err := target.Validate(); err != nil {
			return err
		}
		if _, exists := seen[target.Name]; exists {
			return fmt.Errorf("duplicate target name: %q", target.Name)
		}
		seen[target.Name] = struct{}{}
	}
	return nil
}

type Collector struct {
	config  *Config
	scraper *Scraper
	store   *Store
}

func New(config *Config) (*Collector, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &Collector{
		config:  config,
		scraper: NewScraper(10 * time.Second),
		store:   NewStore(),
	}, nil
}

func (c *Collector) Store() *Store {
	return c.store
}

func (c *Collector) Scrape(ctx context.Context) error {
	var scrapeErrors []error
	for _, target := range c.config.Targets {
		if !target.Enabled {
			continue
		}
		body, err := c.scraper.Scrape(ctx, target)
		if err != nil {
			scrapeErrors = append(scrapeErrors, fmt.Errorf("scrape target %q: %w", target.Name, err))
			continue
		}
		samples, err := Parse(body)
		if err != nil {
			scrapeErrors = append(scrapeErrors, fmt.Errorf("parse target %q: %w", target.Name, err))
			continue
		}
		c.store.Update(target.Name, samples)
	}
	return errors.Join(scrapeErrors...)
}

func (c *Collector) Run(ctx context.Context) error {
	interval, _ := time.ParseDuration(c.config.Collector.ScrapeInterval)
	scheduler, err := NewScheduler(interval)
	if err != nil {
		return err
	}
	return scheduler.Run(ctx, func(ctx context.Context) {
		if err := c.Scrape(ctx); err != nil {
			log.Printf("collector scrape failed: %v", err)
		}
	})
}
