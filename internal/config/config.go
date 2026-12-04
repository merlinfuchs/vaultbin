package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"log/slog"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

var K = koanf.New(".")

const DefaultConfigName = "vaultbin.toml"
const envVarPrefix = "VAULTBIN__"

var CfgFile string

func fileExists(name string) (bool, error) {
	_, err := os.Stat(name)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func InitConfig() {
	setupDefaults()

	if err := K.Load(file.Provider(DefaultConfigName), toml.Parser()); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Error(fmt.Sprintf("Failed to load config file %s", DefaultConfigName))
			panic(nil)
		}
	}

	// A double underscore separates nesting levels, so keys that contain an
	// underscore can be set too: VAULTBIN__RATELIMIT__REVERSE_PROXY sets
	// ratelimit.reverse_proxy.
	if err := K.Load(env.Provider(envVarPrefix, ".", func(s string) string {
		return strings.ReplaceAll(strings.ToLower(
			strings.TrimPrefix(s, envVarPrefix)), "__", ".")
	}), nil); err != nil {
		slog.Error("Failed to load env vars")
		panic(nil)
	}
}
