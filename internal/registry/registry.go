package registry

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

type Param struct {
	Name     string   `yaml:"name"`
	Label    string   `yaml:"label"`
	Type     string   `yaml:"type"`
	Required bool     `yaml:"required"`
	Default  string   `yaml:"default"`
	Choices  []string `yaml:"choices"`
}

type Script struct {
	ID           string  `yaml:"id"`
	Name         string  `yaml:"name"`
	Description  string  `yaml:"description"`
	Shell        string  `yaml:"shell"`
	Script       string  `yaml:"script"`
	Params       []Param `yaml:"params"`
	Dangerous    bool    `yaml:"dangerous"`
	RequiresRoot bool    `yaml:"requires_root"`

	Category string `yaml:"-"`
	Source   string `yaml:"-"`
}

func LoadEmbedded(fsys embed.FS, root string) ([]Script, error) {
	var out []Script
	err := fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(path.Ext(p))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		data, err := fsys.ReadFile(p)
		if err != nil {
			return err
		}

		var s Script
		if err := yaml.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}

		s.Category = categoryFromPath(root, p)
		s.Source = p
		out = append(out, s)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func categoryFromPath(root, path string) string {
	rel := strings.TrimPrefix(path, root+"/")
	parts := strings.Split(rel, "/")
	if len(parts) >= 2 {
		return cleanCategory(parts[0])
	}
	return "default"
}

func cleanCategory(c string) string {
	cleaned := strings.TrimLeft(c, "0123456789-_")
	if cleaned == "" {
		return c
	}
	return cleaned
}

func Validate(scripts []Script) error {
	seen := map[string]string{}
	var errs []error
	for _, s := range scripts {
		if s.ID == "" {
			errs = append(errs, fmt.Errorf("%s: пустой id", s.Source))
			continue
		}
		if s.Name == "" {
			errs = append(errs, fmt.Errorf("%s: пустой name", s.Source))
		}
		if s.Script == "" {
			errs = append(errs, fmt.Errorf("%s: пустой script", s.Source))
			continue
		}
		if prev, ok := seen[s.ID]; ok {
			errs = append(errs, fmt.Errorf("дубликат id %q: %s и %s", s.ID, prev, s.Source))
		} else {
			seen[s.ID] = s.Source
		}

		for _, p := range s.Params {
			if p.Name == "" {
				errs = append(errs, fmt.Errorf("%s: параметр без name", s.Source))
			}
			if p.Type == "choice" && len(p.Choices) == 0 {
				errs = append(errs, fmt.Errorf("%s: параметр %q с type=choice без choices", s.Source, p.Name)) 
			}
		}
	}
	return errors.Join(errs...)
}

