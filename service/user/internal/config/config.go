package config

type Config struct {
	Host string
	Port int
	DB   struct {
		DataSource string
	}
	JwtAuth struct {
		Secret string
		Expire int
	}
	CacheRedis struct {
		Host string
		Type string
	}
}
