// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MySQL    MySQLConfig
	ShortURL ShortURLConfig
}

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type ShortURLConfig struct {
	Length int    // 短码长度
	Domain string // 短链接域名
}
