package config

import (
	"fmt"
	"os"
	"reflect"
	"time"

	yaml "gopkg.in/yaml.v2"
)

type Config struct {
	Migrations         string       `yaml:"migrations"`
	Exchanges          []*Exchange  `yaml:"exchanges"`
	MasterDB           DBConfig     `yaml:"master_db"`
	SlaveDB            DBConfig     `yaml:"slave_db"`
	SlaveDbEnable      bool         `yaml:"slave_db_enable"`
	ApiCacheEnable     bool         `yaml:"api_cache_enable"`
	RedisConfig        RedisConfig  `yaml:"redis_config"`
	CacheConfig        CacheConfig  `yaml:"cache_config"`
	RpcServer          ServerConfig `yaml:"rpc_server"`
	MetricsServer      ServerConfig `yaml:"metrics_server"`
	HttpServer         ServerConfig `yaml:"http_server"`
	WebsocketServer    ServerConfig `yaml:"websocket_server"`
	MinioConfig        MinioConfig  `yaml:"minio_config"`
	KodoConfig         KodoConfig   `yaml:"kodo_config"`
	S3Config           S3Config     `yaml:"s3_config"`
	EmailConfig        EmailConfig  `yaml:"email_config"`
	CORSAllowedOrigins string       `yaml:"cors_allowed_origins"`
	JWTSecret          string       `yaml:"jwt_secret"`
	Domain             string       `yaml:"domain"`
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

type DBConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type EmailConfig struct {
	SMTPHost     string `yaml:"smtp_host"`     // SMTP服务器地址
	SMTPPort     int    `yaml:"smtp_port"`     // SMTP端口
	SMTPUser     string `yaml:"smtp_user"`     // SMTP用户名
	SMTPPassword string `yaml:"smtp_password"` // SMTP密码
	FromName     string `yaml:"from_name"`     // 发件人名称
	FromEmail    string `yaml:"from_email"`    // 发件人邮箱
	UseSSL       bool   `yaml:"use_ssl"`       // 是否使用SSL/TLS
}

type MinioConfig struct {
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	UseSSL          bool   `yaml:"use_ssl"`
	BucketName      string `yaml:"bucket_name"`
	BaseURL         string `yaml:"base_url"`
}

type CacheConfig struct {
	ListSize         int           `yaml:"list_size"`
	DetailSize       int           `yaml:"detail_size"`
	ListExpireTime   time.Duration `yaml:"list_expire_time"`
	DetailExpireTime time.Duration `yaml:"detail_expire_time"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KodoConfig struct {
	AccessKey     string `yaml:"access_key"`
	SecretKey     string `yaml:"secret_key"`
	Bucket        string `yaml:"bucket"`
	Domain        string `yaml:"domain"`
	Zone          string `yaml:"zone"`
	UseHTTPS      bool   `yaml:"use_https"`
	UseCdnDomains bool   `yaml:"use_cdn_domains"`
}

type S3Config struct {
	AccessKey    string `yaml:"access_key"`
	SecretKey    string `yaml:"secret_key"`
	Bucket       string `yaml:"bucket"`
	Region       string `yaml:"region"`
	Endpoint     string `yaml:"endpoint"`
	CDNDomain    string `yaml:"cdn_domain"`
	UsePathStyle bool   `yaml:"use_path_style"`
}

type Exchange struct {
	ApiUrl string `yaml:"api_url"`
	ApiKey string `yaml:"api_key"`
}

func New(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
	}

	if reflect.DeepEqual(cfg, &Config{}) {
		return nil, fmt.Errorf("config file %s is empty or invalid", path)
	}

	return cfg, nil
}
