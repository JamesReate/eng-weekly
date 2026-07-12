package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Settings struct {
	Trello struct {
		Boards []struct {
			ID        string `yaml:"id"`
			Name      string `yaml:"name"`
			ThemeHint string `yaml:"theme_hint"`
		} `yaml:"boards"`
		// role -> list names on the boards; unmapped lists are ignored.
		Lists              map[string][]string `yaml:"lists"`
		ActivityWindowDays int                 `yaml:"activity_window_days"`
	} `yaml:"trello"`
}

func loadSettings(path string) (*Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Settings
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Trello.ActivityWindowDays == 0 {
		s.Trello.ActivityWindowDays = 14
	}
	return &s, nil
}

// loadEnv reads simple KEY=VALUE lines; no export/quoting/interpolation needed.
func loadEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (copy .env.example to .env and fill it in)", err)
	}
	defer f.Close()

	env := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			env[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return env, sc.Err()
}
