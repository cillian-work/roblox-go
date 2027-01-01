package compiler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type BuildOptions struct {
	SrcDir      string
	OutDir      string
	IncludePath string
	Debug       bool
}

type BuildSummary struct {
	FilesCompiled  int
	RuntimeEmitted bool
	Outputs        []string
}

func BuildProject(opts BuildOptions) (*BuildSummary, error) {
	if opts.SrcDir == "" {
		opts.SrcDir = "src"
	}
	if opts.OutDir == "" {
		opts.OutDir = "out"
	}

	summary := &BuildSummary{}
	anyNeedsLib := false

	var rojo *RojoProject
	for _, candidate := range []string{
		filepath.Join(filepath.Dir(opts.SrcDir), "default.project.json"),
		"default.project.json",
	} {
		if proj, err := LoadRojoProject(candidate); err == nil {
			rojo = proj
			break
		}
	}

	err := filepath.WalkDir(opts.SrcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}

		rel, err := filepath.Rel(opts.SrcDir, path)
		if err != nil {
			return err
		}
		res, err := CompileFile(path, Options{
			IncludePath: opts.IncludePath,
			Rojo:        rojo,
			Debug:       opts.Debug,
		})
		if err != nil {
			return err
		}

		outRel := OutputFilename(rel)
		outPath := filepath.Join(opts.OutDir, outRel)
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(outPath, []byte(res.Code), 0o644); err != nil {
			return err
		}

		summary.FilesCompiled++
		summary.Outputs = append(summary.Outputs, outPath)
		if res.NeedsLib {
			anyNeedsLib = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	runtimePath := filepath.Join(opts.OutDir, "include", "RuntimeLib.luau")
	if err := os.MkdirAll(filepath.Dir(runtimePath), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(runtimePath, []byte(RuntimeLibSource), 0o644); err != nil {
		return nil, err
	}
	summary.RuntimeEmitted = true
	summary.Outputs = append(summary.Outputs, runtimePath)
	_ = anyNeedsLib

	return summary, nil
}

func WatchProject(opts BuildOptions, interval time.Duration, onBuild func(*BuildSummary, error)) error {
	if opts.SrcDir == "" {
		opts.SrcDir = "src"
	}
	if opts.OutDir == "" {
		opts.OutDir = "out"
	}
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}

	snapshot := func() map[string]time.Time {
		files := make(map[string]time.Time)
		_ = filepath.WalkDir(opts.SrcDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			if info, err := d.Info(); err == nil {
				files[path] = info.ModTime()
			}
			return nil
		})
		return files
	}

	last := snapshot()
	summary, err := BuildProject(opts)
	runtimeWritten := summary != nil && summary.RuntimeEmitted
	if onBuild != nil {
		onBuild(summary, err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		curr := snapshot()
		var modified []string
		for k, v := range curr {
			if pv, ok := last[k]; !ok || !pv.Equal(v) {
				modified = append(modified, k)
			}
		}
		var deleted []string
		for k := range last {
			if _, ok := curr[k]; !ok {
				deleted = append(deleted, k)
			}
		}
		if len(modified) == 0 && len(deleted) == 0 {
			continue
		}
		last = curr

		inc := &BuildSummary{}
		var buildErr error

		for _, path := range deleted {
			if rel, err := filepath.Rel(opts.SrcDir, path); err == nil {
				outPath := filepath.Join(opts.OutDir, OutputFilename(rel))
				_ = os.Remove(outPath)
			}
		}

		for _, path := range modified {
			rel, err := filepath.Rel(opts.SrcDir, path)
			if err != nil {
				buildErr = err
				break
			}
			res, err := CompileFile(path, Options{IncludePath: opts.IncludePath})
			if err != nil {
				buildErr = err
				break
			}
			outPath := filepath.Join(opts.OutDir, OutputFilename(rel))
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				buildErr = err
				break
			}
			if err := os.WriteFile(outPath, []byte(res.Code), 0o644); err != nil {
				buildErr = err
				break
			}
			inc.FilesCompiled++
			inc.Outputs = append(inc.Outputs, outPath)
			if res.NeedsLib && !runtimeWritten {
				runtimePath := filepath.Join(opts.OutDir, "include", "RuntimeLib.luau")
				if err := os.MkdirAll(filepath.Dir(runtimePath), 0o755); err == nil {
					if err := os.WriteFile(runtimePath, []byte(RuntimeLibSource), 0o644); err == nil {
						runtimeWritten = true
						inc.RuntimeEmitted = true
						inc.Outputs = append(inc.Outputs, runtimePath)
					}
				}
			}
		}

		if onBuild != nil {
			onBuild(inc, buildErr)
		}
	}
	return nil
}

func InitProject(targetDir string) error {
	dirs := []string{
		filepath.Join(targetDir, "src", "server"),
		filepath.Join(targetDir, "src", "client"),
		filepath.Join(targetDir, "src", "shared"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	projectName := filepath.Base(targetDir)
	if projectName == "." || projectName == "" {
		projectName = "roblox-go-game"
	}

	rojoJSON := fmt.Sprintf(`{
  "name": %q,
  "tree": {
    "$className": "DataModel",
    "ReplicatedStorage": {
      "Shared": {
        "$path": "out/shared"
      },
      "include": {
        "$path": "out/include"
      }
    },
    "ServerScriptService": {
      "Server": {
        "$path": "out/server"
      }
    },
    "StarterPlayer": {
      "StarterPlayerScripts": {
        "Client": {
          "$path": "out/client"
        }
      }
    }
  }
}
`, projectName)

	serverGo := `package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

func main() {
	fmt.Println("Hello from roblox-go server!")
	part := rbx.NewInstance("Part")
	part.Name = "GoPart"
	part.Parent = &rbx.Workspace.Instance
}
`

	clientGo := `package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

func main() {
	fmt.Println("Hello from roblox-go client!")
	rbx.Wait(1)
	fmt.Println("Client ready!")
}
`

	sharedGo := `package shared

// Greeting returns a welcome message for a player.
func Greeting(name string) string {
	return "Welcome, " + name + "!"
}
`

	files := map[string]string{
		filepath.Join(targetDir, "go.mod"):                          fmt.Sprintf("module %s\n\ngo 1.26\n", projectName),
		filepath.Join(targetDir, "default.project.json"):            rojoJSON,
		filepath.Join(targetDir, "src", "server", "main.server.go"): serverGo,
		filepath.Join(targetDir, "src", "client", "main.client.go"): clientGo,
		filepath.Join(targetDir, "src", "shared", "greet.go"):       sharedGo,
	}

	for path, content := range files {
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}

	return nil
}
