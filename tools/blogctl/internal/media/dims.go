package media

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type DimsMap map[string][2]int

func LoadDims(path string) (DimsMap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DimsMap{}, nil
		}
		return nil, fmt.Errorf("read dims %s: %w", path, err)
	}
	var out DimsMap
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("invalid dims json %s: %w", path, err)
	}
	if out == nil {
		out = DimsMap{}
	}
	return out, nil
}

func MarshalDims(m DimsMap) ([]byte, error) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, k := range keys {
		keyJSON, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		dims := m[k]
		if _, err := fmt.Fprintf(&buf, "  %s: [\n    %d,\n    %d\n  ]", keyJSON, dims[0], dims[1]); err != nil {
			return nil, err
		}
		if i+1 < len(keys) {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

func UpdateDims(path string, updates DimsMap) (DimsMap, error) {
	existing, err := LoadDims(path)
	if err != nil {
		return nil, err
	}
	for k, v := range updates {
		if v[0] <= 0 || v[1] <= 0 {
			return nil, fmt.Errorf("invalid dimensions for %s: %v", k, v)
		}
		existing[filepath.ToSlash(k)] = v
	}

	data, err := MarshalDims(existing)
	if err != nil {
		return nil, fmt.Errorf("marshal dims %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return nil, fmt.Errorf("write temp dims %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return nil, fmt.Errorf("rename dims %s: %w", path, err)
	}
	return existing, nil
}
