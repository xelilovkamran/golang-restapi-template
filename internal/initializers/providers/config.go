package providers

import (
	"fmt"
	"reflect"

	"github.com/spf13/viper"
	"github.com/xelilovkamran/golang-restapi-template/internal/config"
)

// bindEnvs walks the mapstructure tags of a struct and binds each one to
// viper explicitly, since Unmarshal only picks up keys viper already knows
// about (from a config file, a default, or an explicit BindEnv).
func bindEnvs(v *viper.Viper, iface any) error {
	t := reflect.TypeOf(iface)
	for i := range t.NumField() {
		tag := t.Field(i).Tag.Get("mapstructure")
		if tag == "" || tag == "-" {
			continue
		}
		if err := v.BindEnv(tag); err != nil {
			return fmt.Errorf("failed to bind env var %q, %w", tag, err)
		}
	}
	return nil
}

func NewConfig() (*config.Config, error) {
	env := config.Identify()

	v := viper.New()
	v.AddConfigPath("./configs")
	v.SetConfigName(env)

	// Read the config file (this may fail in production where env vars are used)
	if err := v.ReadInConfig(); err != nil {
		// in production/k8s, a config file might not exist
		// we will use env vars instead (variables come from AWS Secrets Manager)
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file, %w", err)
		}
	}

	// Bind each Config field to its env var so Unmarshal picks it up
	if err := bindEnvs(v, config.Config{}); err != nil {
		return nil, err
	}

	// Normalize the port (e.g. ":8080" -> 8080) before Unmarshal
	v.Set("PORT", config.ParsePort(v.GetString("PORT")))

	cfg := &config.Config{}

	// Unmarshal the config file into the struct
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config, %w", err)
	}

	// Set the environment if not set
	if cfg.Environment == "" {
		cfg.Environment = env
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}
