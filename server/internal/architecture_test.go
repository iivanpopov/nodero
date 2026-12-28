package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFeaturesDoNotImportOtherFeatures(t *testing.T) {
	const prefix = "server/internal/features/"
	files := token.NewFileSet()

	err := filepath.WalkDir("features", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(filepath.ToSlash(path), "features/")
		feature, _, inFeature := strings.Cut(rel, "/")
		if entry.IsDir() || !inFeature || filepath.Ext(path) != ".go" {
			return nil
		}

		file, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			featurePath, internal := strings.CutPrefix(importPath, prefix)
			target, _, _ := strings.Cut(featurePath, "/")
			if internal && target != feature {
				t.Errorf("%s: %s must not import %s", files.Position(spec.Pos()), feature, importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCoreDoesNotImportFeatures(t *testing.T) {
	const prefix = "server/internal/features/"
	files := token.NewFileSet()

	err := filepath.WalkDir("core", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}

		file, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(importPath, prefix) {
				t.Errorf("%s: core must not import %s", files.Position(spec.Pos()), importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
