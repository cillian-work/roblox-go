package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

type Options struct {
	IncludePath string

	IsScript bool

	TypeInfo *types.Info

	Rojo *RojoProject

	Debug bool
}

type Result struct {
	SourcePath string
	OutputPath string
	Code       string
	NeedsLib   bool
}

func CompileSource(filename, src string, opts Options) (*Result, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filename, err)
	}

	if isScriptFile(filename) {
		opts.IsScript = true
	}

	if opts.TypeInfo == nil {
		info := &types.Info{
			Types: make(map[ast.Expr]types.TypeAndValue),
			Defs:  make(map[*ast.Ident]types.Object),
			Uses:  make(map[*ast.Ident]types.Object),
		}
		conf := types.Config{
			IgnoreFuncBodies: false,
			Error:            func(error) {},
		}
		_, _ = conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
		opts.TypeInfo = info
	}

	e := newEmitter(fset, file, opts)
	code := e.emitFile()

	return &Result{
		SourcePath: filename,
		OutputPath: OutputFilename(filename),
		Code:       code,
		NeedsLib:   e.needsRuntime,
	}, nil
}

func CompileFile(path string, opts Options) (*Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return CompileSource(path, string(data), opts)
}

func OutputFilename(goPath string) string {
	dir := filepath.Dir(goPath)
	base := filepath.Base(goPath)
	if strings.HasSuffix(base, ".go") {
		base = strings.TrimSuffix(base, ".go") + ".luau"
	} else {
		base += ".luau"
	}
	return filepath.Join(dir, base)
}

func isScriptFile(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, ".server.go") || strings.HasSuffix(base, ".client.go")
}

var luauKeywords = map[string]bool{
	"and":      true,
	"break":    true,
	"do":       true,
	"else":     true,
	"elseif":   true,
	"end":      true,
	"false":    true,
	"for":      true,
	"function": true,
	"goto":     true,
	"if":       true,
	"in":       true,
	"local":    true,
	"nil":      true,
	"not":      true,
	"or":       true,
	"repeat":   true,
	"return":   true,
	"then":     true,
	"true":     true,
	"until":    true,
	"while":    true,
	"self":     true,
}

func safeIdent(name string) string {
	if luauKeywords[name] {
		return name + "_"
	}
	return name
}

func escapeLuaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\x00':
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
