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
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestSetFieldByPath 测试 SetFieldByPath 函数
func TestSetFieldByPath(t *testing.T) {
	type TestConfig struct {
		Name  string
		Value int
		Nested struct {
			Field string
		}
	}

	cfg := &TestConfig{}

	// 测试设置简单字段
	if err := SetFieldByPath(cfg, "name", "test"); err != nil {
		t.Fatalf("SetFieldByPath failed: %v", err)
	}
	if cfg.Name != "test" {
		t.Errorf("Expected Name to be 'test', got '%s'", cfg.Name)
	}

	// 测试设置嵌套字段
	if err := SetFieldByPath(cfg, "nested.field", "nested_value"); err != nil {
		t.Fatalf("SetFieldByPath failed: %v", err)
	}
	if cfg.Nested.Field != "nested_value" {
		t.Errorf("Expected Nested.Field to be 'nested_value', got '%s'", cfg.Nested.Field)
	}

	// 测试设置整数字段
	if err := SetFieldByPath(cfg, "value", "42"); err != nil {
		t.Fatalf("SetFieldByPath failed: %v", err)
	}
	if cfg.Value != 42 {
		t.Errorf("Expected Value to be 42, got %d", cfg.Value)
	}

	// 测试不存在的字段
	if err := SetFieldByPath(cfg, "nonexistent", "value"); err == nil {
		t.Error("Expected error for nonexistent field, got nil")
	}
}

// TestApplyDefaults 测试 ApplyDefaults 函数
func TestApplyDefaults(t *testing.T) {
	type TestConfig struct {
		Name    string `default:"default_name"`
		Value   int    `default:"100"`
		Enabled bool   `default:"true"`
		NoDefault string
	}

	cfg := &TestConfig{}

	ApplyDefaults(cfg)

	if cfg.Name != "default_name" {
		t.Errorf("Expected Name to be 'default_name', got '%s'", cfg.Name)
	}
	if cfg.Value != 100 {
		t.Errorf("Expected Value to be 100, got %d", cfg.Value)
	}
	if !cfg.Enabled {
		t.Error("Expected Enabled to be true, got false")
	}
	if cfg.NoDefault != "" {
		t.Errorf("Expected NoDefault to be empty, got '%s'", cfg.NoDefault)
	}
}

// TestLoadFromFiles 测试 LoadFromFiles 函数
func TestLoadFromFiles(t *testing.T) {
	// 创建临时测试目录
	tmpDir := t.TempDir()

	// 创建测试配置文件
	testConfig := `
name: test
value: 42
`
	configFile := filepath.Join(tmpDir, "test.yaml")
	if err := os.WriteFile(configFile, []byte(testConfig), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	type TestConfig struct {
		Name  string `yaml:"name"`
		Value int    `yaml:"value"`
	}

	cfg := &TestConfig{}

	configFiles := map[string]string{
		"test": "test.yaml",
	}

	if err := LoadFromFiles(tmpDir, configFiles, cfg); err != nil {
		t.Fatalf("LoadFromFiles failed: %v", err)
	}

	if cfg.Name != "test" {
		t.Errorf("Expected Name to be 'test', got '%s'", cfg.Name)
	}
	if cfg.Value != 42 {
		t.Errorf("Expected Value to be 42, got %d", cfg.Value)
	}
}

// TestIsEmpty 测试 IsEmpty 函数
func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"empty string", "", true},
		{"non-empty string", "test", false},
		{"zero int", 0, true},
		{"non-zero int", 42, false},
		{"nil pointer", (*string)(nil), true},
		{"empty slice", []string{}, true},
		{"non-empty slice", []string{"test"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := reflect.ValueOf(tt.value)
			result := IsEmpty(v)
			if result != tt.expected {
				t.Errorf("IsEmpty(%v) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}
