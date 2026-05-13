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
	JwtAuth struct {
		Secret string
		Expire int // hours
	}
	WxMini struct {
		AppID     string
		AppSecret string
	}
}
