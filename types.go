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

import (
	"reflect"
	"strings"
	"time"
)

// Duration 是 time.Duration 的别名，用于 YAML 解析
type Duration time.Duration

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	dur, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(dur)
	return nil
}

// Duration 返回 time.Duration
func (d *Duration) Duration() time.Duration {
	return time.Duration(*d)
}

// ============================================================================
// 消息队列类型定义
// ============================================================================

// MessageQueueType 消息队列类型
type MessageQueueType string

const (
	// MessageQueueTypeNone 不使用消息队列
	MessageQueueTypeNone MessageQueueType = "none"
	// MessageQueueTypeKafka Kafka 消息队列
	MessageQueueTypeKafka MessageQueueType = "kafka"
	// MessageQueueTypeRabbitMQ RabbitMQ 消息队列
	MessageQueueTypeRabbitMQ MessageQueueType = "rabbitmq"
)

// MessageQueueConfig 统一的消息队列配置
// 用于统一管理不同消息队列的配置
// 注意：为了避免循环依赖，使用 interface{} 类型
// 实际类型为：
//   - Kafka: *messagequeue.KafkaConfig
//   - RabbitMQ: *messagequeue.RabbitMQConfig
type MessageQueueConfig struct {
	// Type 消息队列类型
	Type MessageQueueType `yaml:"type" env:"MESSAGE_QUEUE_TYPE" default:"none"`
	// Kafka Kafka 配置（当 type=kafka 时）
	// 使用 interface{} 避免循环依赖，实际类型为 *messagequeue.KafkaConfig
	Kafka interface{} `yaml:"kafka,omitempty"`
	// RabbitMQ RabbitMQ 配置（当 type=rabbitmq 时）
	// 使用 interface{} 避免循环依赖，实际类型为 *messagequeue.RabbitMQConfig
	RabbitMQ interface{} `yaml:"rabbitmq,omitempty"`
}

// IsValid 检查消息队列类型是否有效
func (t MessageQueueType) IsValid() bool {
	switch t {
	case MessageQueueTypeNone, MessageQueueTypeKafka, MessageQueueTypeRabbitMQ:
		return true
	default:
		return false
	}
}

// String 返回消息队列类型的字符串表示
func (t MessageQueueType) String() string {
	return string(t)
}

// ============================================================================
// 配置加载器类型定义
// ============================================================================

// LoaderOption 配置加载器选项
type LoaderOption func(*LoaderConfig)

// LoaderConfig 配置加载器配置
type LoaderConfig struct {
	ConfigDir string
	EnvPrefix string
	Flags     []string
}

// WithConfigDir 设置配置目录
func WithConfigDir(dir string) LoaderOption {
	return func(c *LoaderConfig) {
		c.ConfigDir = dir
	}
}

// WithEnvPrefix 设置环境变量前缀
func WithEnvPrefix(prefix string) LoaderOption {
	return func(c *LoaderConfig) {
		c.EnvPrefix = prefix
	}
}

// WithFlags 设置命令行参数
func WithFlags(flags []string) LoaderOption {
	return func(c *LoaderConfig) {
		c.Flags = flags
	}
}

// DefaultConfigFiles 默认配置文件映射
// 这是统一的配置映射关系，所有服务都使用这个映射
// 如果某个服务不需要某个配置，对应的配置文件不存在时会自动跳过
// 配置模块名对应 ConfigRegistry 中的字段名（yaml tag）
var DefaultConfigFiles = map[string]string{
	"mysql":         "mysql.yaml",
	"redis":         "redis.yaml",
	"message_queue": "message_queue.yaml",
	"clickhouse":    "clickhouse.yaml",
	"email":         "email.yaml",
	"server":        "server.yaml",
	"log":           "log.yaml",
	"xxl_job":       "xxljob.yaml",
	"elasticsearch": "elasticsearch.yaml",
	"mongodb":       "mongodb.yaml",
	"postgresql":    "postgresql.yaml",
	"oss":           "oss.yaml",
	"config_center": "config_center.yaml",
	"services":      "services.yaml",
}

// IsEmpty 检查值是否为空（通用工具函数）
func IsEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return false // bool 类型不能为空，false 也是有效值
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Struct:
		// 对于 Duration 类型，检查是否为 0
		if v.Type().Name() == "Duration" {
			dur := v.Interface().(Duration)
			return time.Duration(dur) == 0
		}
		return false
	default:
		return false
	}
}

// ============================================================================
// 工具类型
// ============================================================================

// StringSlice 支持从字符串（逗号分隔）或数组解析的字符串切片类型
type StringSlice []string

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
// 支持两种格式：
// 1. 字符串（逗号分隔）："GET,POST,PUT"
// 2. 数组：["GET", "POST", "PUT"]
func (s *StringSlice) UnmarshalYAML(unmarshal func(interface{}) error) error {
	// 先尝试作为字符串解析
	var str string
	if err := unmarshal(&str); err == nil {
		// 如果是空字符串，返回空切片
		if str == "" {
			*s = []string{}
			return nil
		}
		// 按逗号分割并去除空格
		parts := strings.Split(str, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part != "" {
				result = append(result, part)
			}
		}
		*s = result
		return nil
	}

	// 如果字符串解析失败，尝试作为数组解析
	var arr []string
	if err := unmarshal(&arr); err != nil {
		return err
	}
	*s = arr
	return nil
}

// MarshalYAML 实现 yaml.Marshaler 接口
func (s *StringSlice) MarshalYAML() (interface{}, error) {
	return []string(*s), nil
}

// Strings 返回字符串切片
func (s *StringSlice) Strings() []string {
	return *s
}
