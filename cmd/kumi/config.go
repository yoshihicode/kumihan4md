package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

// configExcluded は設定ファイルに書けないオプション（実行ごとに指定するもの・動作モードを切り替えるもの）。
var configExcluded = map[string]bool{
	"conf":     true,
	"o":        true,
	"check":    true,
	"version":  true,
	"h1-break": true, // 非推奨。設定ファイルでは break-levels を使う
}

// configPathKeys は値がファイルパスのオプション。相対パスは設定ファイルのディレクトリを基準に解決する。
var configPathKeys = map[string]bool{
	"css":    true,
	"html":   true,
	"chrome": true,
}

// applyConfig は YAML の設定ファイルを読み、fs のオプションに値を設定する。
// キーはオプション名（"keep-lines" または "keep_lines"）。
// cliSet に含まれる（コマンドラインで指定された）オプションは上書きしない。
func applyConfig(fs *flag.FlagSet, path string, cliSet map[string]bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	var m yaml.MapSlice
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("config %s: %w", path, err)
	}
	baseDir := filepath.Dir(path)

	for _, item := range m {
		key, ok := item.Key.(string)
		if !ok {
			return fmt.Errorf("config %s: invalid key %v", path, item.Key)
		}
		name := strings.ReplaceAll(key, "_", "-")
		if configExcluded[name] || fs.Lookup(name) == nil {
			return fmt.Errorf("config %s: unknown option %q", path, key)
		}
		if cliSet[name] {
			continue // コマンドラインの指定を優先する
		}
		value, err := configValue(name, item.Value)
		if err != nil {
			return fmt.Errorf("config %s: %s: %w", path, key, err)
		}
		if configPathKeys[name] && value != "" && !filepath.IsAbs(value) {
			value = filepath.Join(baseDir, value)
		}
		if err := fs.Set(name, value); err != nil {
			return fmt.Errorf("config %s: %s: %w", path, key, err)
		}
	}
	return nil
}

// configValue は YAML の値をオプションの文字列表現に変換する。
// cover-labels だけは front matter の cover_labels と同じマップ形式も受け付ける。
func configValue(name string, v any) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	case bool, int, int64, uint64, float64:
		return fmt.Sprint(v), nil
	case yaml.MapSlice:
		if name != "cover-labels" {
			return "", fmt.Errorf("a map is not allowed")
		}
		pairs := make([]string, 0, len(v))
		for _, kv := range v {
			pairs = append(pairs, fmt.Sprintf("%v=%v", kv.Key, kv.Value))
		}
		return strings.Join(pairs, ","), nil
	default:
		return "", fmt.Errorf("unsupported value %v", v)
	}
}
