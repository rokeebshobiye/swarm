package workspace

import (
	"context"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

const defaultMaxSampleBytes = 2048

type Analysis struct {
	Root           string         `json:"root"`
	FileCount      int            `json:"file_count"`
	TotalBytes     int64          `json:"total_bytes"`
	Languages      map[string]int `json:"languages"`
	Directories    []string       `json:"directories"`
	ImportantFiles []FileSummary  `json:"important_files"`
}

type FileSummary struct {
	Path     string `json:"path"`
	Bytes    int64  `json:"bytes"`
	Language string `json:"language,omitempty"`
	Sample   string `json:"sample,omitempty"`
}

type Analyzer struct {
	MaxSampleBytes int
}

func NewAnalyzer() Analyzer {
	return Analyzer{MaxSampleBytes: defaultMaxSampleBytes}
}

func (a Analyzer) Analyze(_ context.Context, workspace *Workspace) (Analysis, error) {
	maxSampleBytes := a.MaxSampleBytes
	if maxSampleBytes <= 0 {
		maxSampleBytes = defaultMaxSampleBytes
	}

	analysis := Analysis{
		Root:           workspace.Path,
		Languages:      map[string]int{},
		Directories:    []string{},
		ImportantFiles: []FileSummary{},
	}
	directories := map[string]bool{}

	err := filepath.WalkDir(workspace.Path, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relativePath, err := filepath.Rel(workspace.Path, path)
		if err != nil {
			return err
		}
		if relativePath == "." {
			return nil
		}
		relativePath = filepath.ToSlash(relativePath)

		if entry.IsDir() {
			if shouldIgnoreDir(entry.Name()) {
				return filepath.SkipDir
			}
			directories[relativePath] = true
			return nil
		}
		if shouldIgnoreFile(entry.Name()) {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() > 1_000_000 {
			return nil
		}

		analysis.FileCount++
		analysis.TotalBytes += info.Size()
		language := languageForPath(relativePath)
		if language != "" {
			analysis.Languages[language]++
		}

		if isImportantFile(relativePath) {
			summary := FileSummary{
				Path:     relativePath,
				Bytes:    info.Size(),
				Language: language,
			}
			content, err := workspace.ReadFile(relativePath)
			if err == nil && isText(content) {
				if len(content) > maxSampleBytes {
					content = content[:maxSampleBytes]
				}
				summary.Sample = string(content)
			}
			analysis.ImportantFiles = append(analysis.ImportantFiles, summary)
		}
		return nil
	})
	if err != nil {
		return Analysis{}, err
	}

	for directory := range directories {
		analysis.Directories = append(analysis.Directories, directory)
	}
	sort.Strings(analysis.Directories)
	sort.Slice(analysis.ImportantFiles, func(i, j int) bool {
		return analysis.ImportantFiles[i].Path < analysis.ImportantFiles[j].Path
	})
	return analysis, nil
}

func shouldIgnoreDir(name string) bool {
	switch name {
	case ".git", "node_modules", "vendor", "dist", "build", "coverage", ".next", ".turbo", "target", "bin", "tmp":
		return true
	default:
		return false
	}
}

func shouldIgnoreFile(name string) bool {
	switch name {
	case ".DS_Store":
		return true
	default:
		return false
	}
}

func isImportantFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	lowerPath := strings.ToLower(path)
	if base == "readme.md" || base == "go.mod" || base == "package.json" || base == "dockerfile" || strings.HasSuffix(base, ".sql") {
		return true
	}
	if strings.HasPrefix(lowerPath, ".github/workflows/") || strings.HasPrefix(lowerPath, "infrastructure/") || strings.HasPrefix(lowerPath, "deployments/") {
		return true
	}
	return strings.HasPrefix(path, "docs/") && strings.HasSuffix(strings.ToLower(path), ".md")
}

func languageForPath(path string) string {
	base := strings.ToLower(filepath.Base(path))
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case base == "dockerfile":
		return "Dockerfile"
	case base == "go.mod" || ext == ".go":
		return "Go"
	case ext == ".ts" || ext == ".tsx":
		return "TypeScript"
	case ext == ".js" || ext == ".jsx":
		return "JavaScript"
	case ext == ".md":
		return "Markdown"
	case ext == ".sql":
		return "SQL"
	case ext == ".yaml" || ext == ".yml":
		return "YAML"
	case ext == ".json":
		return "JSON"
	case ext == ".tf":
		return "Terraform"
	default:
		return ""
	}
}

func isText(content []byte) bool {
	for _, b := range content {
		if b == 0 {
			return false
		}
	}
	return true
}
