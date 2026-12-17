package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// readConfigFile decodes the file at path over the defaults, without the
// environment. A missing file is the defaults.
func readConfigFile(path string) (Config, error) {
	c := Default()
	if strings.TrimSpace(path) == "" {
		return c, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, fmt.Errorf("read config: %w", err)
	}
	if _, err := toml.Decode(string(body), &c); err != nil {
		return Default(), safeConfigParseError("the configuration file does not parse", err)
	}
	return c, nil
}
