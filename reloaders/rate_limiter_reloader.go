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

	"github.com/go-anyway/framework-log"
	"github.com/go-anyway/framework-ratelimit"

	"go.uber.org/zap"
)

// RateLimiterReloader 限流器配置重载器
type RateLimiterReloader struct {
	getRateLimitManager func() ratelimit.RateLimitManager // 获取限流器管理器的函数
}

// NewRateLimiterReloader 创建限流器配置重载器
// getRateLimitManager: 获取限流器管理器的函数，用于支持热更新
func NewRateLimiterReloader(getRateLimitManager func() ratelimit.RateLimitManager) *RateLimiterReloader {
	return &RateLimiterReloader{
		getRateLimitManager: getRateLimitManager,
	}
}

// Patterns 返回配置键模式列表（实现 hotreload.Reloader 接口）
func (r *RateLimiterReloader) Patterns() []string {
	return []string{
		"gateway.features.rate_limit.rate",
		"gateway.features.rate_limit.burst",
	}
}

// OnChange 配置变更回调（实现 hotreload.Reloader 接口）
func (r *RateLimiterReloader) OnChange(key, oldValue, newValue string) error {
	if newValue == "" {
		return fmt.Errorf("value for key %s cannot be empty", key)
	}

	parts := strings.Split(key, ".")
	if len(parts) < 4 {
		return fmt.Errorf("invalid rate limit key format: %s", key)
	}
	param := parts[len(parts)-1] // "rate" or "burst"

	// 获取业务限流管理器
	if r.getRateLimitManager == nil {
		log.Warn("Get rate limit manager function is nil, skipping update",
			zap.String("key", key))
		return nil
	}

	manager := r.getRateLimitManager()
	if manager == nil {
		log.Warn("Rate limit manager not found, skipping update",
			zap.String("key", key))
		return nil
	}

	// 获取默认规则
	rules := manager.GetRules()
	var defaultRule *ratelimit.Rule
	for _, rule := range rules {
		if rule.Name == "global_default" {
			defaultRule = rule
			break
		}
	}

	// 如果没有默认规则，创建一个
	if defaultRule == nil {
		defaultRule = &ratelimit.Rule{
			Name:        "global_default",
			Enabled:     true,
			Priority:    100,
			Dimensions:  []ratelimit.RateLimitDimension{ratelimit.DimensionGlobal},
			Rate:        10.0, // 默认值
			Burst:       20,   // 默认值
			Algorithm:   ratelimit.AlgorithmTokenBucket,
			Fallback:    ratelimit.StrategyReject,
			Description: "全局默认限流规则",
		}
		if err := manager.RegisterRule(defaultRule); err != nil {
			return fmt.Errorf("failed to create default rule: %w", err)
		}
	}

	// 更新规则
	switch param {
	case "rate":
		newRate, err := strconv.ParseFloat(newValue, 64)
		if err != nil {
			return fmt.Errorf("invalid rate value for key %s: %w", key, err)
		}
		if newRate == defaultRule.Rate {
			return nil // 值没有变化
		}
		defaultRule.Rate = newRate
		if err := manager.UpdateRule("global_default", defaultRule); err != nil {
			return fmt.Errorf("failed to update rate limit rule: %w", err)
		}
		log.Info("Rate limit rule updated via hot-reload",
			zap.String("key", key),
			zap.String("param", "rate"),
			zap.Float64("old_rate", defaultRule.Rate),
			zap.Float64("new_rate", newRate))

	case "burst":
		newBurst, err := strconv.Atoi(newValue)
		if err != nil {
			return fmt.Errorf("invalid burst value for key %s: %w", key, err)
		}
		if newBurst == defaultRule.Burst {
			return nil // 值没有变化
		}
		defaultRule.Burst = newBurst
		if err := manager.UpdateRule("global_default", defaultRule); err != nil {
			return fmt.Errorf("failed to update rate limit rule: %w", err)
		}
		log.Info("Rate limit rule updated via hot-reload",
			zap.String("key", key),
			zap.String("param", "burst"),
			zap.Int("old_burst", defaultRule.Burst),
			zap.Int("new_burst", newBurst))

	default:
		return fmt.Errorf("unknown rate limit parameter: %s", param)
	}

	return nil
}

// Validate 验证配置值
func (r *RateLimiterReloader) Validate(key, value string) error {
	if value == "" {
		return fmt.Errorf("value cannot be empty")
	}

	if strings.HasSuffix(key, ".rate") {
		rate, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("invalid rate value: %s", value)
		}
		if rate <= 0 {
			return fmt.Errorf("rate must be greater than 0, got %f", rate)
		}
	} else if strings.HasSuffix(key, ".burst") {
		burst, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid burst value: %s", value)
		}
		if burst <= 0 {
			return fmt.Errorf("burst must be greater than 0, got %d", burst)
		}
	}

	return nil
}
