package config

type Config struct {
	Host string
	Port int
	DB   struct {
		DataSource string
	}
	CacheRedis struct {
		Host string
		Type string
	}
}
