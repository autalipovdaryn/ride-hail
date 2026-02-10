package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Database DatabaseConfig  `yaml:"database"`
	RabbitMQ RabbitMQConfig  `yaml:"rabbitmq"`
	WS       WebSocketConfig `yaml:"websocket"`
	Services ServicesConfig  `yaml:"services"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type RabbitMQConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type WebSocketConfig struct {
	Port int `yaml:"port"`
}

type ServicesConfig struct {
	RideService           int `yaml:"ride_service"`
	DriverLocationService int `yaml:"driver_location_service"`
	AdminService          int `yaml:"admin_service"`
}

func MustLoad(configPath string) *Config {
	file, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config

	if err := UnmarshalYAML(file, &cfg); err != nil {
		log.Fatal(err)
	}

	return &cfg
}

func UnmarshalYAML(data []byte, out interface{}) error {
	lines := strings.Split(string(data), "\n")

	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return errors.New("output must be non-nil pointer")
	}
	v = v.Elem()

	var section string

	for i, raw := range lines {
		line := strings.TrimSpace(raw)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// section:
		if strings.HasSuffix(line, ":") && !strings.Contains(line, " ") {
			section = strings.TrimSuffix(line, ":")
			continue
		}

		// key: value
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid yaml at line %d", i+1)
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"'`)

		// ENV expansion ${VAR} / ${VAR:-default}
		val = expandEnv(val)

		var target reflect.Value

		if section == "" {
			target = findFieldByYAMLTag(v, key)
		} else {
			secField := findFieldByYAMLTag(v, section)
			if !secField.IsValid() {
				return fmt.Errorf("unknown section %s", section)
			}
			target = findFieldByYAMLTag(secField, key)
		}

		if !target.IsValid() || !target.CanSet() {
			continue
		}

		if err := setValue(target, val); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
	}

	return nil
}

func expandEnv(val string) string {
	for {
		start := strings.Index(val, "${")
		if start == -1 {
			break
		}

		end := strings.Index(val[start:], "}")
		if end == -1 {
			break
		}
		end += start

		expr := val[start+2 : end] // внутри ${...}

		var envKey, defVal string

		// поддержка ${VAR:-default}
		if strings.Contains(expr, ":-") {
			parts := strings.SplitN(expr, ":-", 2)
			envKey = parts[0]
			defVal = parts[1]
		} else {
			envKey = expr
		}

		envVal := os.Getenv(envKey)

		var replace string
		if envVal != "" {
			replace = envVal
		} else {
			replace = defVal
		}

		val = val[:start] + replace + val[end+1:]
	}

	return val
}

func setValue(field reflect.Value, val string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(val)

	case reflect.Int, reflect.Int64:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(val)
			if err != nil {
				return err
			}
			field.SetInt(int64(d))
			return nil
		}

		n, err := strconv.Atoi(val)
		if err != nil {
			return err
		}
		field.SetInt(int64(n))

	default:
		return fmt.Errorf("unsupported type %s", field.Kind())
	}
	return nil
}

func findFieldByYAMLTag(v reflect.Value, tag string) reflect.Value {
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)

		yamlTag := field.Tag.Get("yaml")
		yamlTag = strings.Split(yamlTag, ",")[0] // убрать ,omitempty

		if yamlTag == tag {
			return v.Field(i)
		}
	}

	return reflect.Value{}
}
