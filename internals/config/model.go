package config

const configFileName = "conf.toml"

type Config struct {
	App struct {
		Port int `toml:"port"`
	} `toml:"app"`

	Database struct {
		Host     string `toml:"host"`
		Port     int    `toml:"port"`
		Username string `toml:"username"`
		Password string `toml:"password"`
		Database string `toml:"database"`
	} `toml:"database"`
}
