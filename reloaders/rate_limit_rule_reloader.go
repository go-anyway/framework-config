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
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-anyway/framework-log"
	"github.com/go-anyway/framework-ratelimit"

	"go.uber.org/zap"
)

// RateLimitRuleReloader 业务限流规则重载器
type RateLimitRuleReloader struct {
	getRateLimitManager func() ratelimit.RateLimitManager // 获取限流器管理器的函数
}

// NewRateLimitRuleReloader 创建业务限流规则重载器
// getRateLimitManager: 获取限流器管理器的函数，用于支持热更新
func NewRateLimitRuleReloader(getRateLimitManager func() ratelimit.RateLimitManager) *RateLimitRuleReloader {
	return &RateLimitRuleReloader{
		getRateLimitManager: getRateLimitManager,
	}
}

// Patterns 返回配置键模式列表（实现 hotreload.Reloader 接口）
func (r *RateLimitRuleReloader) Patterns() []string {
	return []string{
		"gateway.rate_limit.rules.",
	}
}

// OnChange 配置变更回调（实现 hotreload.Reloader 接口）
func (r *RateLimitRuleReloader) OnChange(key, oldValue, newValue string) error {
	if newValue == "" {
		return fmt.Errorf("value for key %s cannot be empty", key)
	}

	// 解析键名，格式：gateway.rate_limit.rules.<rule_name>.<field>
	// 例如：gateway.rate_limit.rules.api_limits.enabled
	parts := strings.Split(key, ".")
	if len(parts) < 5 {
		return fmt.Errorf("invalid rate limit rule key format: %s, expected: gateway.rate_limit.rules.<rule_name>.<field>", key)
	}

	ruleName := parts[3] // 规则名称
	field := parts[4]    // 字段名

	// 获取业务限流管理器
	if r.getRateLimitManager == nil {
		log.Warn("Get rate limit manager function is nil, skipping rule update",
			zap.String("key", key))
		return nil
	}

	manager := r.getRateLimitManager()
	if manager == nil {
		log.Warn("Rate limit manager not found, skipping rule update",
			zap.String("key", key))
		return nil
	}

	// 获取现有规则
	rules := manager.GetRules()
	var rule *ratelimit.Rule
	for _, r := range rules {
		if r.Name == ruleName {
			rule = r
			break
		}
	}

	// 如果规则不存在，创建新规则
	if rule == nil {
		rule = &ratelimit.Rule{
			Name:       ruleName,
			Enabled:    true,
			Priority:   100,
			Dimensions: []ratelimit.RateLimitDimension{ratelimit.DimensionGlobal},
			Rate:       10.0,
			Burst:      20,
			Algorithm:  ratelimit.AlgorithmTokenBucket,
			Fallback:   ratelimit.StrategyReject,
		}
	}

	// 更新字段
	switch field {
	case "enabled":
		enabled, err := strconv.ParseBool(newValue)
		if err != nil {
			return fmt.Errorf("invalid enabled value for key %s: %w", key, err)
		}
		rule.Enabled = enabled

	case "priority":
		priority, err := strconv.Atoi(newValue)
		if err != nil {
			return fmt.Errorf("invalid priority value for key %s: %w", key, err)
		}
		rule.Priority = priority

	case "rate":
		rate, err := strconv.ParseFloat(newValue, 64)
		if err != nil {
			return fmt.Errorf("invalid rate value for key %s: %w", key, err)
		}
		if rate <= 0 {
			return fmt.Errorf("rate must be greater than 0, got %f", rate)
		}
		rule.Rate = rate

	case "burst":
		burst, err := strconv.Atoi(newValue)
		if err != nil {
			return fmt.Errorf("invalid burst value for key %s: %w", key, err)
		}
		if burst <= 0 {
			return fmt.Errorf("burst must be greater than 0, got %d", burst)
		}
		rule.Burst = burst

	case "algorithm":
		algorithm := ratelimit.AlgorithmType(newValue)
		switch algorithm {
		case ratelimit.AlgorithmTokenBucket, ratelimit.AlgorithmLeakyBucket,
			ratelimit.AlgorithmFixedWindow, ratelimit.AlgorithmSlidingWindow:
			rule.Algorithm = algorithm
		default:
			return fmt.Errorf("unsupported algorithm: %s", newValue)
		}

	case "dimensions":
		// 支持逗号分隔的维度列表
		dims := strings.Split(newValue, ",")
		dimensions := make([]ratelimit.RateLimitDimension, 0, len(dims))
		for _, dim := range dims {
			dim = strings.TrimSpace(dim)
			if dim != "" {
				dimensions = append(dimensions, ratelimit.RateLimitDimension(dim))
			}
		}
		if len(dimensions) > 0 {
			rule.Dimensions = dimensions
		}

	case "fallback", "fallback_type":
		fallbackType := ratelimit.FallbackStrategyType(newValue)
		switch fallbackType {
		case ratelimit.StrategyReject, ratelimit.StrategyQueue,
			ratelimit.StrategyDegrade, ratelimit.StrategyRedirect, ratelimit.StrategyBypass:
			rule.Fallback = fallbackType
		default:
			return fmt.Errorf("unsupported fallback type: %s", newValue)
		}

	case "rule":
		// 支持完整的规则JSON配置
		if err := json.Unmarshal([]byte(newValue), rule); err != nil {
			return fmt.Errorf("failed to unmarshal rule JSON for key %s: %w", key, err)
		}
		rule.Name = ruleName // 确保规则名称正确

	default:
		return fmt.Errorf("unknown rate limit rule field: %s", field)
	}

	// 更新或注册规则
	if err := manager.UpdateRule(ruleName, rule); err != nil {
		return fmt.Errorf("failed to update rate limit rule: %w", err)
	}

	log.Info("Rate limit rule updated via hot-reload",
		zap.String("key", key),
		zap.String("rule", ruleName),
		zap.String("field", field),
		zap.String("old_value", oldValue),
		zap.String("new_value", newValue))

	return nil
}

// Validate 验证配置值
func (r *RateLimitRuleReloader) Validate(key, value string) error {
	if value == "" {
		return fmt.Errorf("value cannot be empty")
	}

	// 解析键名
	parts := strings.Split(key, ".")
	if len(parts) < 5 {
		return fmt.Errorf("invalid rate limit rule key format: %s", key)
	}

	field := parts[4]

	switch field {
	case "enabled":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("invalid enabled value: %s", value)
		}
	case "priority":
		priority, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid priority value: %s", value)
		}
		if priority < 0 {
			return fmt.Errorf("priority must be >= 0, got %d", priority)
		}
	case "rate":
		rate, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("invalid rate value: %s", value)
		}
		if rate <= 0 {
			return fmt.Errorf("rate must be greater than 0, got %f", rate)
		}
	case "burst":
		burst, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid burst value: %s", value)
		}
		if burst <= 0 {
			return fmt.Errorf("burst must be greater than 0, got %d", burst)
		}
	case "algorithm":
		algorithm := ratelimit.AlgorithmType(value)
		switch algorithm {
		case ratelimit.AlgorithmTokenBucket, ratelimit.AlgorithmLeakyBucket,
			ratelimit.AlgorithmFixedWindow, ratelimit.AlgorithmSlidingWindow:
			// 有效
		default:
			return fmt.Errorf("unsupported algorithm: %s", value)
		}
	case "fallback_type":
		fallbackType := ratelimit.FallbackStrategyType(value)
		switch fallbackType {
		case ratelimit.StrategyReject, ratelimit.StrategyQueue,
			ratelimit.StrategyDegrade, ratelimit.StrategyRedirect, ratelimit.StrategyBypass:
			// 有效
		default:
			return fmt.Errorf("unsupported fallback type: %s", value)
		}
	case "rule":
		// 验证JSON格式
		var rule ratelimit.Rule
		if err := json.Unmarshal([]byte(value), &rule); err != nil {
			return fmt.Errorf("invalid rule JSON: %w", err)
		}
		if err := ratelimit.ValidateRule(&rule); err != nil {
			return fmt.Errorf("invalid rule: %w", err)
		}
	}

	return nil
}
