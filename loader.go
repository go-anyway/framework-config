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
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// LoadFromFiles 从配置文件加载配置到目标结构
// configDir: 配置目录路径
// configFiles: 配置文件名映射，key 为配置模块名，value 为文件名
// target: 目标配置结构，必须是指向结构体的指针
func LoadFromFiles(configDir string, configFiles map[string]string, target interface{}) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Ptr {
		return fmt.Errorf("target must be a pointer to struct")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to struct")
	}

	for module, filename := range configFiles {
		filePath := filepath.Join(configDir, filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			continue // 文件不存在，跳过
		}

		// #nosec G304 -- 文件路径来自配置目录，已验证
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read config file %s: %w", filePath, err)
		}

		// 替换环境变量引用
		data = ExpandEnvVars(data)

		// 根据模块名找到对应的字段
		field := findFieldByModule(v, module)
		if !field.IsValid() {
			continue // 字段不存在，跳过
		}

		// 保存原字段引用（用于非指针类型字段）
		originalField := field
		isPointerField := field.Kind() == reflect.Ptr

		// 确保字段是指针类型以便 unmarshal
		if !isPointerField {
			fieldType := field.Type()
			// 创建指针以便 unmarshal
			newField := reflect.New(fieldType)
			// 如果原字段已经有值（非零值），先复制到新字段
			if !field.IsZero() {
				newField.Elem().Set(field)
			}
			field = newField
		} else if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}

		// 解析 YAML
		if err := yaml.Unmarshal(data, field.Interface()); err != nil {
			return fmt.Errorf("failed to parse %s config: %w", module, err)
		}

		// 如果原字段不是指针类型，需要将解析后的值设置回原字段
		if !isPointerField {
			originalField.Set(field.Elem())
		}
	}

	return nil
}

// ExpandEnvVars 展开环境变量引用，支持 ${VAR:-default} 格式
func ExpandEnvVars(data []byte) []byte {
	str := string(data)
	replacer := func(match string) string {
		// 匹配 ${VAR:-default} 或 ${VAR} 格式
		match = strings.TrimPrefix(match, "${")
		match = strings.TrimSuffix(match, "}")

		var varName, defaultValue string
		if idx := strings.Index(match, ":-"); idx != -1 {
			varName = match[:idx]
			defaultValue = match[idx+2:]
		} else {
			varName = match
		}

		value := os.Getenv(varName)
		if value == "" {
			return defaultValue
		}
		return value
	}

	// 简单的替换实现
	result := str
	for {
		start := strings.Index(result, "${")
		if start == -1 {
			break
		}
		end := strings.Index(result[start:], "}")
		if end == -1 {
			break
		}
		end += start
		match := result[start : end+1]
		result = result[:start] + replacer(match) + result[end+1:]
	}

	return []byte(result)
}

// findFieldByModule 根据模块名查找字段
func findFieldByModule(v reflect.Value, module string) reflect.Value {
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 检查 yaml 标签
		yamlTag := field.Tag.Get("yaml")
		if yamlTag != "" {
			yamlName := strings.Split(yamlTag, ",")[0]
			if yamlName == module {
				return fieldValue
			}
		}

		// 检查字段名（转小写）
		if strings.ToLower(field.Name) == module {
			return fieldValue
		}
	}
	return reflect.Value{}
}

// SetFieldByPath 根据路径设置字段值
func SetFieldByPath(target interface{}, fieldPath, value string) error {
	v := reflect.ValueOf(target)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	fields := strings.Split(fieldPath, ".")
	for i, fieldName := range fields {
		if v.Kind() == reflect.Ptr {
			if v.IsNil() {
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}

		// 查找字段：尝试 CamelCase、原始名称、YAML 标签
		field := findField(v, fieldName)
		if !field.IsValid() {
			return fmt.Errorf("field %s not found", fieldName)
		}

		if i == len(fields)-1 {
			// 最后一个字段，设置值
			return setFieldValue(field, value)
		}

		// 嵌套字段，继续深入
		if field.Kind() == reflect.Ptr {
			if field.IsNil() {
				field.Set(reflect.New(field.Type().Elem()))
			}
			v = field.Elem()
		} else {
			v = field
		}
	}

	return nil
}

// findField 查找字段，支持多种匹配方式
func findField(v reflect.Value, fieldName string) reflect.Value {
	// 1. 尝试 snake_case 转 CamelCase
	if len(fieldName) > 0 {
		parts := strings.Split(fieldName, "_")
		var camelCase string
		for _, part := range parts {
			if len(part) > 0 {
				camelCase += strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
			}
		}
		if field := v.FieldByName(camelCase); field.IsValid() {
			return field
		}
	}

	// 2. 尝试原始名称
	if field := v.FieldByName(fieldName); field.IsValid() {
		return field
	}

	// 3. 尝试 YAML 标签
	return findFieldByYAMLTag(v, fieldName)
}

// findFieldByYAMLTag 通过 YAML 标签查找字段
func findFieldByYAMLTag(v reflect.Value, tagValue string) reflect.Value {
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		yamlTag := field.Tag.Get("yaml")
		if yamlTag != "" {
			yamlName := strings.Split(yamlTag, ",")[0]
			if yamlName == tagValue {
				return v.Field(i)
			}
		}
	}
	return reflect.Value{}
}

// setFieldValue 设置字段值
func setFieldValue(field reflect.Value, value string) error {
	if !field.CanSet() {
		return fmt.Errorf("field cannot be set")
	}

	// 处理 Duration 类型（可能在 Int 或 Struct 中）
	if field.Type().Name() == "Duration" {
		return setDurationValue(field, value)
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		val, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(val)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		val, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(val)
	case reflect.Float32, reflect.Float64:
		val, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("failed to parse float value %s: %w", value, err)
		}
		field.SetFloat(val)
	case reflect.Bool:
		val, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		field.SetBool(val)
	case reflect.Struct:
		return fmt.Errorf("unsupported struct type: %s", field.Type().Name())
	case reflect.Slice:
		values := strings.Split(value, ",")
		elemType := field.Type().Elem()
		slice := reflect.MakeSlice(field.Type(), len(values), len(values))
		for i, v := range values {
			elem := reflect.New(elemType).Elem()
			if err := setFieldValue(elem, strings.TrimSpace(v)); err != nil {
				return err
			}
			slice.Index(i).Set(elem)
		}
		field.Set(slice)
	default:
		return fmt.Errorf("unsupported field type: %s", field.Kind())
	}

	return nil
}

// setDurationValue 设置 Duration 类型字段值
func setDurationValue(field reflect.Value, value string) error {
	dur, err := time.ParseDuration(value)
	if err != nil {
		return err
	}
	if field.Kind() == reflect.Int || field.Kind() == reflect.Int64 {
		field.SetInt(int64(dur))
	} else {
		field.Set(reflect.ValueOf(Duration(dur)))
	}
	return nil
}

// ApplyDefaults 应用默认值到结构体
func ApplyDefaults(cfg interface{}) {
	v := reflect.ValueOf(cfg)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}

	applyStructDefaults(v)
}

// applyStructDefaults 应用结构体默认值
func applyStructDefaults(v reflect.Value) {
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// 跳过未导出的字段
		if !field.CanSet() {
			continue
		}

		// 检查 default 标签
		defaultValue := fieldType.Tag.Get("default")
		if defaultValue != "" && IsEmpty(field) {
			if field.Kind() == reflect.Slice {
				// 切片的默认值用逗号分隔
				values := strings.Split(defaultValue, ",")
				elemType := field.Type().Elem()
				slice := reflect.MakeSlice(field.Type(), len(values), len(values))
				for i, v := range values {
					elem := reflect.New(elemType).Elem()
					if err := setFieldValue(elem, strings.TrimSpace(v)); err != nil {
						continue
					}
					slice.Index(i).Set(elem)
				}
				field.Set(slice)
			} else {
				// 忽略默认值设置失败，因为默认值不是必需的
				_ = setFieldValue(field, defaultValue)
			}
		}

		// 递归处理嵌套结构体
		if field.Kind() == reflect.Struct {
			applyStructDefaults(field)
		} else if field.Kind() == reflect.Ptr && !field.IsNil() && field.Elem().Kind() == reflect.Struct {
			applyStructDefaults(field.Elem())
		}
	}
}

// Validate 验证配置结构体
// 注意：必填字段验证已移至 app.ValidateConfig，此函数保留用于未来扩展通用验证逻辑
func Validate(cfg interface{}) error {
	// 目前所有验证逻辑都在 app.ValidateConfig 中实现
	// 此函数保留为占位符，以便未来添加通用验证逻辑（如类型检查、范围检查等）
	return nil
}

// SetFieldFunc 字段设置函数类型
// 用于服务特定的字段设置逻辑
type SetFieldFunc func(module, fieldPath, value string) error

// LoadResult 配置加载结果
type LoadResult struct {
	Registry interface{} // 配置注册表（通常是 *shared.ConfigRegistry）
}

// LoadConfig 统一配置加载函数
// 自动检测配置中心并创建实例，整合所有配置加载逻辑
// configDir: 配置目录路径
// envPrefix: 环境变量前缀
// flags: 命令行参数
// registry: 配置注册表（必须是指向结构体的指针）
// setField: 字段设置函数，用于将配置值设置到 registry 上
// configFiles: 配置文件映射（如果为 nil，使用 DefaultConfigFiles）
func LoadConfig(configDir, envPrefix string, flags []string, registry interface{}, setField SetFieldFunc, configFiles map[string]string) (*LoadResult, error) {
	if registry == nil {
		return nil, fmt.Errorf("registry cannot be nil")
	}
	if setField == nil {
		return nil, fmt.Errorf("setField cannot be nil")
	}

	// 使用默认配置文件映射（如果未提供）
	if configFiles == nil {
		configFiles = DefaultConfigFiles
	}

	// 1. 从配置文件加载（最低优先级）
	if err := LoadFromFiles(configDir, configFiles, registry); err != nil {
		return nil, fmt.Errorf("failed to load config files: %w", err)
	}

	// 2. 配置中心相关功能已迁移到 pkg/configcenter
	// 配置加载不再处理配置中心，由使用方直接调用 configcenter.LoadFromFile

	// 3. 从命令行参数加载（中等优先级）
	if err := loadFromFlags(flags, setField); err != nil {
		return nil, fmt.Errorf("failed to load config from flags: %w", err)
	}

	// 4. 从环境变量加载（最高优先级）
	if err := loadFromEnv(envPrefix, setField); err != nil {
		return nil, fmt.Errorf("failed to load config from env: %w", err)
	}

	// 5. 应用默认值
	ApplyDefaults(registry)

	// 6. 验证配置
	if err := Validate(registry); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &LoadResult{
		Registry: registry,
	}, nil
}

// loadFromFlags 从命令行参数加载配置
func loadFromFlags(flags []string, setField SetFieldFunc) error {
	for _, flag := range flags {
		if !strings.HasPrefix(flag, "--") {
			continue
		}

		flag = strings.TrimPrefix(flag, "--")
		parts := strings.SplitN(flag, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// 解析键名，格式：module.field 或 module.nested.field
		keys := strings.Split(key, ".")
		if len(keys) < 2 {
			continue
		}

		module := keys[0]
		fieldPath := strings.Join(keys[1:], ".")

		if err := setField(module, fieldPath, value); err != nil {
			return fmt.Errorf("failed to set field %s.%s: %w", module, fieldPath, err)
		}
	}

	return nil
}

// loadFromEnv 从环境变量加载配置
func loadFromEnv(prefix string, setField SetFieldFunc) error {
	envMap := make(map[string]map[string]string)

	// 收集所有环境变量
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// 解析环境变量名，格式：PREFIX_MODULE_FIELD 或 MODULE_FIELD
		var module, field string
		if prefix != "" {
			prefixUpper := strings.ToUpper(prefix) + "_"
			if !strings.HasPrefix(key, prefixUpper) {
				continue
			}
			key = strings.TrimPrefix(key, prefixUpper)
		}

		parts = strings.SplitN(key, "_", 2)
		if len(parts) < 2 {
			continue
		}

		module = strings.ToLower(parts[0])
		field = strings.ToLower(parts[1])

		// 将 FIELD_NAME 转换为 field_name
		field = strings.ReplaceAll(field, "_", ".")

		if envMap[module] == nil {
			envMap[module] = make(map[string]string)
		}
		envMap[module][field] = value
	}

	// 应用环境变量到配置
	for module, fields := range envMap {
		for fieldPath, value := range fields {
			if err := setField(module, fieldPath, value); err != nil {
				// 忽略不存在的字段
				continue
			}
		}
	}

	return nil
}
