package utils

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

type EnvVars struct {
	vars map[string]string
}

type Environment interface {
	Get(string) (string, error)
	Load(string) error
}

func NewEnv() Environment {
	return &EnvVars{vars: make(map[string]string)}
}

func (e *EnvVars) Get(key string) (string, error) {
	if v := os.Getenv(key); v != "" {
		return v, nil
	}

	if v, ok := e.vars[key]; ok {
		return v, nil
	}

	return "", errors.New("Not found" + key)
}

func (e *EnvVars) Load(envfile string) error {
	file, err := os.Open(envfile)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		val := strings.TrimSpace(parts[1])
		e.vars[strings.TrimSpace(parts[0])] = strings.Trim(val, `"'`)
	}

	return scanner.Err()
}
