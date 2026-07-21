package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 全局配置
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	MySQL    MySQLConfig    `mapstructure:"mysql"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Kafka    KafkaConfig    `mapstructure:"kafka"`
	Milvus   MilvusConfig   `mapstructure:"milvus"`
	MinIO    MinIOConfig    `mapstructure:"minio"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	LLM      LLMConfig      `mapstructure:"llm"`
	Services ServicesConfig `mapstructure:"services"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"`
	Port int    `mapstructure:"port"`
}

type MySQLConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	MaxConn  int    `mapstructure:"max_conn"`
}

func (c MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Database)
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	GroupID string   `mapstructure:"group_id"`
}

type MilvusConfig struct {
	Addr string `mapstructure:"addr"`
}

type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	ExpireHour int    `mapstructure:"expire_hour"`
}

type LLMConfig struct {
	Provider    string  `mapstructure:"provider"`
	APIKey      string  `mapstructure:"api_key"`
	BaseURL     string  `mapstructure:"base_url"`
	Model       string  `mapstructure:"model"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
	LocalModel  string  `mapstructure:"local_model"` // 降级本地模型路径
}

type ServiceAddr struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type ServicesConfig struct {
	User      ServiceAddr `mapstructure:"user"`
	Order     ServiceAddr `mapstructure:"order"`
	Logistics ServiceAddr `mapstructure:"logistics"`
	Warehouse ServiceAddr `mapstructure:"warehouse"`
	Shipment  ServiceAddr `mapstructure:"shipment"`
	Return    ServiceAddr `mapstructure:"return"`
	Notify    ServiceAddr `mapstructure:"notify"`
	Analytics ServiceAddr `mapstructure:"analytics"`
	AIAgent   ServiceAddr `mapstructure:"ai_agent"`
}

// Load 加载配置
func Load(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "config.yaml"
	}

	// 默认值
	viper.SetDefault("app.name", "ecommerce-ai-agent")
	viper.SetDefault("app.env", "dev")
	viper.SetDefault("app.port", 8080)

	viper.SetDefault("mysql.host", "localhost")
	viper.SetDefault("mysql.port", 3306)
	viper.SetDefault("mysql.max_conn", 100)

	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.pool_size", 20)

	viper.SetDefault("jwt.expire_hour", 24)
	viper.SetDefault("llm.temperature", 0.1)
	viper.SetDefault("llm.max_tokens", 4096)

	// 环境变量覆盖
	viper.AutomaticEnv()

	viper.SetConfigFile(configPath)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
		// 配置文件不存在时使用默认值 + 环境变量
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// 环境变量覆盖关键配置
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		// 可通过 DSN 直接覆盖
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		cfg.LLM.APIKey = v
	}

	return &cfg, nil
}
