package fsd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateBaseStructure(root string) error {
	dirs := []string{
		filepath.Join(root, "app"),
		filepath.Join(root, "pages"),
		filepath.Join(root, "widgets"),
		filepath.Join(root, "features"),
		filepath.Join(root, "entities"),
		filepath.Join(root, "shared"),
		filepath.Join(root, "shared", "ui"),
		filepath.Join(root, "shared", "lib"),
		filepath.Join(root, "shared", "config"),
		filepath.Join(root, "shared", "api"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
	}
	return nil
}

type GenerateOptions struct {
	Root      string
	Layer     string
	Name      string
	WithUI    bool
	WithModel bool
	WithLib   bool
}

func GenerateSlice(opts GenerateOptions) (string, error) {
	base := filepath.Join(opts.Root, opts.Layer, opts.Name)
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", fmt.Errorf("create base dir: %w", err)
	}

	createdDirs := []string{}
	if opts.WithUI {
		if err := os.MkdirAll(filepath.Join(base, "ui"), 0o755); err != nil {
			return "", err
		}
		createdDirs = append(createdDirs, "ui")
		compName := toPascal(opts.Name)
		if err := writeFileIfNotExists(filepath.Join(base, "ui", compName+".tsx"), reactComponentTemplate(compName)); err != nil {
			return "", err
		}
	}
	if opts.WithModel {
		if err := os.MkdirAll(filepath.Join(base, "model"), 0o755); err != nil {
			return "", err
		}
		createdDirs = append(createdDirs, "model")
		if err := writeFileIfNotExists(filepath.Join(base, "model", "index.ts"), modelTemplate()); err != nil {
			return "", err
		}
	}
	if opts.WithLib {
		if err := os.MkdirAll(filepath.Join(base, "lib"), 0o755); err != nil {
			return "", err
		}
		createdDirs = append(createdDirs, "lib")
		if err := writeFileIfNotExists(filepath.Join(base, "lib", "index.ts"), libTemplate()); err != nil {
			return "", err
		}
	}

	if err := writeFileIfNotExists(filepath.Join(base, "index.ts"), indexTemplate(createdDirs)); err != nil {
		return "", err
	}

	return base, nil
}

func writeFileIfNotExists(path string, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func toPascal(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
	}
	return strings.Join(parts, "")
}

func reactComponentTemplate(name string) string {
	return "" +
		"import React from 'react'\n\n" +
		fmt.Sprintf("export const %s: React.FC = () => {\n", name) +
		fmt.Sprintf("\treturn <div>%s</div>\n", name) +
		"}\n"
}

func modelTemplate() string {
	return "export {}\n"
}

func libTemplate() string {
	return "export {}\n"
}

func indexTemplate(parts []string) string {
	if len(parts) == 0 {
		return "export {}\n"
	}
	lines := make([]string, 0, len(parts))
	for _, p := range parts {
		lines = append(lines, fmt.Sprintf("export * as %s from './%s'", p, p))
	}
	return strings.Join(lines, "\n") + "\n"
}
