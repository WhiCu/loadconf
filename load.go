package loadconf

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	ConfigPath = "PATH_CONFIG"
)

func Load[T any]() (*T, error) {
	const op = "config.Load"

	path := os.Getenv(ConfigPath)

	if err := check(path); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	var cfg T
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	return &cfg, nil
}

func MustLoad[T any]() *T {
	cfg, err := Load[T]()
	if err != nil {
		panic(err)
	}
	return cfg
}

func check(path string) error {
	if path == "" {
		return fmt.Errorf("%s is not set", ConfigPath)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("%s does not exist", path)
	}

	return nil
}

func MustLoadWithDefault[T any](def string) *T {
	cfg, err := LoadWithDefault[T](def)
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadWithDefault[T any](def string) (*T, error) {
	const op = "config.Load"

	path := os.Getenv(ConfigPath)

	if path == "" {
		path = def
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s does not exist", path)
	}

	var cfg T

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	return &cfg, nil
}

func MustLoadWithEnv[T any]() *T {
	cfg, err := LoadWithEnv[T]()
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadWithEnv[T any]() (*T, error) {
	const op = "config.LoadWithEnv"

	path := os.Getenv(ConfigPath)
	if err := check(path); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	var cfg T

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	return &cfg, nil
}

func MustLoadWithOnlyEnv[T any]() *T {
	cfg, err := LoadWithOnlyEnv[T]()
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadWithOnlyEnv[T any]() (*T, error) {
	const op = "config.LoadWithOnlyEnv"

	var cfg T

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	return &cfg, nil
}
