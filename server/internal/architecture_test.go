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

const (
	featuresPrefix   = "server/internal/features/"
	pgxPrefix        = "github.com/jackc/pgx"
	humaPrefix       = "github.com/danielgtaylor/huma"
	sqlcPrefix       = "server/internal/core/repository/db/postgres/sqlc"
	coreRepoPrefix   = "server/internal/core/repository/"
	coreTransPrefix  = "server/internal/core/transport/"
	coreConfigPrefix = "server/internal/core/config"
	coreLoggerPrefix = "server/internal/core/logger"
)

type importEntry struct {
	relPath    string
	importPath string
	pos        token.Position
}

func walkImports(t *testing.T, root string, fn func(entry importEntry)) {
	t.Helper()
	files := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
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
		rel := filepath.ToSlash(path)
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			fn(importEntry{
				relPath:    rel,
				importPath: importPath,
				pos:        files.Position(spec.Pos()),
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func hasAnyPrefix(value string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func splitFeaturePath(relPath string) (feature, layer string, ok bool) {
	rest, inFeatures := strings.CutPrefix(relPath, "features/")
	if !inFeatures {
		return "", "", false
	}
	feature, tail, hasTail := strings.Cut(rest, "/")
	if !hasTail {
		return "", "", false
	}
	layer, _, _ = strings.Cut(tail, "/")
	return feature, layer, true
}

func TestFeaturesDoNotImportOtherFeatures(t *testing.T) {
	walkImports(t, "features", func(entry importEntry) {
		feature, _, ok := splitFeaturePath(entry.relPath)
		if !ok {
			return
		}
		targetPath, inFeatures := strings.CutPrefix(entry.importPath, featuresPrefix)
		target, _, _ := strings.Cut(targetPath, "/")
		if inFeatures && target != feature {
			t.Errorf("%s: %s must not import %s", entry.pos, feature, entry.importPath)
		}
	})
}

func TestCoreDoesNotImportFeatures(t *testing.T) {
	walkImports(t, "core", func(entry importEntry) {
		if strings.HasPrefix(entry.importPath, featuresPrefix) {
			t.Errorf("%s: core must not import %s", entry.pos, entry.importPath)
		}
	})
}

func TestCoreLayerBoundaries(t *testing.T) {
	walkImports(t, "core", func(entry importEntry) {
		switch {
		case strings.HasPrefix(entry.relPath, "core/domain/"):
			if hasAnyPrefix(entry.importPath, coreRepoPrefix, coreTransPrefix, coreConfigPrefix, coreLoggerPrefix, pgxPrefix, humaPrefix) || entry.importPath == "net/http" {
				t.Errorf("%s: core/domain must not import %s", entry.pos, entry.importPath)
			}
		case strings.HasPrefix(entry.relPath, "core/repository/"):
			if hasAnyPrefix(entry.importPath, coreTransPrefix, humaPrefix) {
				t.Errorf("%s: core/repository must not import %s", entry.pos, entry.importPath)
			}
		case strings.HasPrefix(entry.relPath, "core/transport/"):
			if hasAnyPrefix(entry.importPath, coreRepoPrefix, pgxPrefix) {
				t.Errorf("%s: core/transport must not import %s", entry.pos, entry.importPath)
			}
		}
	})
}

func TestFeatureLayerBoundaries(t *testing.T) {
	walkImports(t, "features", func(entry importEntry) {
		feature, layer, ok := splitFeaturePath(entry.relPath)
		if !ok {
			return
		}
		ownPrefix := featuresPrefix + feature + "/"
		ownRepo := ownPrefix + "repository/"
		ownService := ownPrefix + "service"
		ownTransport := ownPrefix + "transport/"

		switch layer {
		case "transport":
			if hasAnyPrefix(entry.importPath, ownRepo, coreRepoPrefix, pgxPrefix) {
				t.Errorf("%s: %s/transport must not import %s", entry.pos, feature, entry.importPath)
			}
		case "repository":
			if hasAnyPrefix(entry.importPath, ownTransport, ownService, coreTransPrefix, humaPrefix, pgxPrefix) {
				t.Errorf("%s: %s/repository must not import %s", entry.pos, feature, entry.importPath)
			}
		case "service":
			if hasAnyPrefix(entry.importPath, ownRepo, ownTransport, coreRepoPrefix, coreTransPrefix, sqlcPrefix, humaPrefix, pgxPrefix) || entry.importPath == "net/http" {
				t.Errorf("%s: %s/service must not import %s", entry.pos, feature, entry.importPath)
			}
		case "compiler":
			if hasAnyPrefix(entry.importPath, ownRepo, ownService, ownTransport, coreRepoPrefix, coreTransPrefix, pgxPrefix, humaPrefix) || entry.importPath == "net/http" {
				t.Errorf("%s: %s/compiler must not import %s", entry.pos, feature, entry.importPath)
			}
		}
	})
}
