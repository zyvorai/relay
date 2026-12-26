// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Content     string `json:"content,omitempty"`
}
type Store struct{ dir string }

func New(dir string) *Store { return &Store{dir: dir} }
func valid(name string) bool {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		return false
	}
	for _, r := range name {
		if !(r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
func (s *Store) Load(name string) (Skill, error) {
	if !valid(name) {
		return Skill{}, fmt.Errorf("invalid skill name")
	}
	b, err := os.ReadFile(filepath.Join(s.dir, name+".md"))
	if err != nil {
		return Skill{}, err
	}
	content := string(b)
	desc := ""
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		if line != "" {
			desc = line
			break
		}
	}
	return Skill{Name: name, Description: desc, Content: content}, nil
}
func (s *Store) Catalog() []Skill {
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	out := []Skill{}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		n := strings.TrimSuffix(e.Name(), ".md")
		sk, err := s.Load(n)
		if err == nil {
			sk.Content = ""
			out = append(out, sk)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
