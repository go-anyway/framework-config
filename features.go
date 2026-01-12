// Copyright 2025 zampo.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// @contact  zampo3380@gmail.com

package config

// MetricsConfig Metrics 监控配置
type MetricsConfig struct {
	Enabled bool `yaml:"enabled" env:"METRICS_ENABLED" default:"true"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Enabled bool    `yaml:"enabled" env:"RATE_LIMIT_ENABLED" default:"true"`
	Rate    float64 `yaml:"rate" env:"RATE_LIMIT_RATE" default:"10"`          // 每秒请求数
	Burst   int     `yaml:"burst" env:"RATE_LIMIT_BURST" default:"20"`        // 突发请求数
	Storage string  `yaml:"storage" env:"RATE_LIMIT_STORAGE" default:"local"` // 存储类型：local（本地）或 redis（分布式）
}

// TracingConfig 追踪配置
type TracingConfig struct {
	Enabled        bool    `yaml:"enabled" env:"TRACING_ENABLED" default:"false"`
	ServiceName    string  `yaml:"service_name" env:"TRACING_SERVICE_NAME" default:"ai-api-market"`
	ServiceVersion string  `yaml:"service_version" env:"TRACING_SERVICE_VERSION" default:"1.0.0"`
	Environment    string  `yaml:"environment" env:"TRACING_ENVIRONMENT" default:"development"`
	OTLEndpoint    string  `yaml:"otlp_endpoint" env:"OTLP_ENDPOINT" default:"http://localhost:4318/v1/traces"` // OTLP HTTP endpoint (Jaeger 从 v1.35.0 开始支持)
	SampleRate     float64 `yaml:"sample_rate" env:"TRACING_SAMPLE_RATE" default:"1.0"`                         // 采样率 0.0-1.0
}

// CORSConfig CORS 配置
type CORSConfig struct {
	Enabled        bool        `yaml:"enabled" env:"CORS_ENABLED" default:"true"`
	AllowedOrigins StringSlice `yaml:"allowed_origins" env:"CORS_ORIGINS"` // 空表示允许所有，支持数组或逗号分隔字符串
	AllowedMethods StringSlice `yaml:"allowed_methods" env:"CORS_METHODS" default:"GET,POST,PUT,DELETE,PATCH,OPTIONS"`
	AllowedHeaders StringSlice `yaml:"allowed_headers" env:"CORS_HEADERS" default:"Origin,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization,X-Request-ID,X-Trace-ID"`
	MaxAge         Duration    `yaml:"max_age" env:"CORS_MAX_AGE" default:"12h"`
}

// TimeoutConfig 超时配置
type TimeoutConfig struct {
	Enabled bool     `yaml:"enabled" env:"TIMEOUT_ENABLED" default:"true"`
	Timeout Duration `yaml:"timeout" env:"REQUEST_TIMEOUT" default:"30s"`
}

// SizeLimitConfig 请求体大小限制配置
type SizeLimitConfig struct {
	Enabled    bool   `yaml:"enabled" env:"SIZE_LIMIT_ENABLED" default:"true"`
	MaxSize    int64  `yaml:"max_size" env:"REQUEST_MAX_SIZE" default:"10485760"`     // 默认 10MB (10 * 1024 * 1024)
	MaxSizeStr string `yaml:"max_size_str" env:"REQUEST_MAX_SIZE_STR" default:"10MB"` // 人类可读格式，如 "10MB", "1GB"
}

// JWTConfig JWT 认证配置
type JWTConfig struct {
	Enabled    bool     `yaml:"enabled" env:"JWT_ENABLED" default:"false"`
	SecretKey  string   `yaml:"secret_key" env:"JWT_SECRET_KEY"` // 当 enabled=true 时必填
	Expiration Duration `yaml:"expiration" env:"JWT_EXPIRATION" default:"24h"`
	Issuer     string   `yaml:"issuer" env:"JWT_ISSUER" default:"ai-api-market"`
}

// CircuitBreakerConfig 熔断器配置
type CircuitBreakerConfig struct {
	Enabled     bool     `yaml:"enabled" env:"CIRCUIT_BREAKER_ENABLED" default:"false"`
	MaxRequests uint32   `yaml:"max_requests" env:"CIRCUIT_BREAKER_MAX_REQUESTS" default:"3"`
	Interval    Duration `yaml:"interval" env:"CIRCUIT_BREAKER_INTERVAL" default:"60s"`
	Timeout     Duration `yaml:"timeout" env:"CIRCUIT_BREAKER_TIMEOUT" default:"30s"`
}

// FeaturesConfig 功能特性配置（用于 Gateway）
type FeaturesConfig struct {
	Metrics        MetricsConfig        `yaml:"metrics"`
	RateLimit      RateLimitConfig      `yaml:"rate_limit"`
	Tracing        TracingConfig        `yaml:"tracing"`
	CORS           CORSConfig           `yaml:"cors"`
	Timeout        TimeoutConfig        `yaml:"timeout"`
	SizeLimit      SizeLimitConfig      `yaml:"size_limit"`
	JWT            JWTConfig            `yaml:"jwt"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}

// ServerFeaturesConfig 服务端功能特性配置（用于 RPC 服务）
type ServerFeaturesConfig struct {
	Metrics        MetricsConfig        `yaml:"metrics"`
	Tracing        TracingConfig        `yaml:"tracing"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}
