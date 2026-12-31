package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// build keeps only the given features of each word, in that order. A word that lacks one, as unknown words may, gets an empty one.
func build(source, target string, features []int) error {
	var ids connections
	widest := 0
	choose := func(row string) string {
		fields := split(row)
		widest = max(widest, len(fields))
		kept := make([]string, len(features))
		for i, f := range features {
			if f < len(fields) {
				kept[i] = fields[f]
			}
		}
		return strings.Join(kept, ",")
	}
	steps := []struct {
		name   string
		shrink func([]byte) ([]byte, error)
	}{
		{"matrix.bin", func(b []byte) (out []byte, err error) {
			out, ids, err = shrinkMatrix(b)
			return out, err
		}},
		{"sys.dic", func(b []byte) ([]byte, error) { return shrinkDictionary(b, ids, choose) }},
		{"unk.dic", func(b []byte) ([]byte, error) { return shrinkDictionary(b, ids, choose) }},
		{"char.bin", func(b []byte) ([]byte, error) { return b, nil }},
		{"dicrc", func(b []byte) ([]byte, error) { return shrinkConfig(b, choose) }},
	}
	files := map[string][]byte{}
	for _, s := range steps {
		b, err := os.ReadFile(filepath.Join(source, s.name))
		if err != nil {
			return err
		}
		if files[s.name], err = s.shrink(b); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	if last := slices.Max(features); last >= widest {
		return fmt.Errorf("no word has feature %d: the last is %d", last, widest-1)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(target, name), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// split leaves the quotes on, because a kept field must still be one field.
func split(row string) (fields []string) {
	start, quoted := 0, false
	for i := range len(row) {
		switch {
		case row[i] == '"' && row[start] == '"':
			quoted = !quoted
		case row[i] == ',' && !quoted:
			fields = append(fields, row[start:i])
			start = i + 1
		}
	}
	return append(fields, row[start:])
}

// shrinkConfig drops the output formats, which refer to features by their old numbers.
func shrinkConfig(dicrc []byte, choose func(string) string) ([]byte, error) {
	var kept strings.Builder
	for line := range strings.Lines(string(dicrc)) {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch {
		case !ok || strings.HasPrefix(key, ";") || strings.HasPrefix(key, "#") || strings.Contains(key, "-format"):
			continue
		case key == "userdic":
			return nil, errors.New("user dictionaries are not supported: remove userdic")
		case key == "bos-feature" || key == "unk-feature":
			value = choose(value)
		}
		fmt.Fprintf(&kept, "%s = %s\n", key, value)
	}
	return []byte(kept.String()), nil
}
