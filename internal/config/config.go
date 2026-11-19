package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Database struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type Config struct {
	DB Database
}

func (d Database) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     d.Host + ":" + d.Port,
		Path:     d.DBName,
		RawQuery: "sslmode=" + d.SSLMode,
	}
	return u.String()
}

func Load(name string) (*Config, string, error) {
	candidates := []string{name}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), name))
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			cfg, err := parseFile(path)
			return cfg, path, err
		}
	}
	return nil, "", fmt.Errorf("файл настроек %s не найден (искали: %s)",
		name, strings.Join(candidates, ", "))
}

func parseFile(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	values := map[string]string{}
	section := ""
	sc := bufio.NewScanner(f)
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\xef\xbb\xbf"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s, строка %d: ожидается «ключ = значение»", path, lineNo)
		}
		values[section+"."+strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(val)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	get := func(key, def string) string {
		if v, ok := values["database."+key]; ok && v != "" {
			return v
		}
		return def
	}

	cfg := &Config{DB: Database{
		Host:     get("host", "localhost"),
		Port:     get("port", "5432"),
		User:     get("user", "postgres"),
		Password: get("password", ""),
		DBName:   get("dbname", "car_service"),
		SSLMode:  get("sslmode", "disable"),
	}}
	return cfg, nil
}
