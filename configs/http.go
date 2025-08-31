package configs

type HttpConfig struct {
	Host           string   `env:"APP_HOST" envDefault:"localhost"`
	Port           string   `env:"APP_PORT" envDefault:"8080"`
	TrustedProxies []string `env:"TRUSTED_PROXIES" envDefault:"" envSeparator:","`
}

func (c *HttpConfig) GetTrustedProxies() []string {
	if len(c.TrustedProxies) == 0 {
		return nil
	}

	for _, p := range c.TrustedProxies {
		if p == "*" {
			return nil
		}
	}

	return c.TrustedProxies
}
