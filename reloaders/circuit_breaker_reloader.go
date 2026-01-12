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

package reloaders

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CircuitBreakerReloader 熔断器配置重载器
type CircuitBreakerReloader struct {
	manager interface{} // 使用 interface{} 避免循环依赖，实际使用时需要类型断言
}

// NewCircuitBreakerReloader 创建熔断器配置重载器
func NewCircuitBreakerReloader(manager interface{}) *CircuitBreakerReloader {
	return &CircuitBreakerReloader{
		manager: manager,
	}
}

// Patterns 返回配置键模式列表（实现 hotreload.Reloader 接口）
func (r *CircuitBreakerReloader) Patterns() []string {
	return []string{
		"server.features.circuit_breaker.max_requests",
		"server.features.circuit_breaker.interval",
		"server.features.circuit_breaker.timeout",
		"gateway.features.circuit_breaker.max_requests",
		"gateway.features.circuit_breaker.interval",
		"gateway.features.circuit_breaker.timeout",
	}
}

// OnChange 配置变更回调（实现 hotreload.Reloader 接口）
func (r *CircuitBreakerReloader) OnChange(key, oldValue, newValue string) error {
	// TODO: 实现熔断器配置更新逻辑
	// 实际处理需要根据具体的熔断器实现来完成
	return nil
}

// Validate 验证配置值
func (r *CircuitBreakerReloader) Validate(key, value string) error {
	if value == "" {
		return fmt.Errorf("value cannot be empty")
	}

	if strings.HasSuffix(key, ".max_requests") {
		maxRequests, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return fmt.Errorf("invalid max_requests value: %s", value)
		}
		if maxRequests == 0 {
			return fmt.Errorf("max_requests must be greater than 0, got %d", maxRequests)
		}
	} else if strings.HasSuffix(key, ".interval") || strings.HasSuffix(key, ".timeout") {
		duration, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("invalid duration value: %s", value)
		}
		if duration <= 0 {
			return fmt.Errorf("duration must be greater than 0, got %v", duration)
		}
	}

	return nil
}
