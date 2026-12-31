package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/cillian-work/roblox-go/internal/compiler"
)

const version = "0.4.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "build":
		runBuild(os.Args[2:])
	case "watch", "-w", "--watch":
		runWatch(os.Args[2:])
	case "init":
		runInit(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("rbxgoc %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func runBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	srcDir := fs.String("src", "src", "source directory containing .go files")
	outDir := fs.String("out", "out", "output directory for compiled .luau files")
	file := fs.String("file", "", "compile a single .go file instead of a directory")
	include := fs.String("include", "", "custom Luau require expression for RuntimeLib")
	check := fs.Bool("check", false, "run full cross-package `go vet` type checking before compiling")
	debug := fs.Bool("debug", false, "emit `-- file:line` source comments in compiled Luau")
	watchShort := fs.Bool("w", false, "watch for changes and incrementally rebuild (like rbxtsc -w)")
	watchLong := fs.Bool("watch", false, "watch for changes and incrementally rebuild (like rbxtsc --watch)")
	_ = fs.Parse(args)

	if *watchShort || *watchLong {
		runWatchLoop(*srcDir, *outDir, *include)
		return
	}

	if *check {
		cmd := exec.Command("go", "vet", "./"+*srcDir+"/...")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "type check failed: %v\n", err)
			os.Exit(1)
		}
	}

	if *file != "" {
		res, err := compiler.CompileFile(*file, compiler.Options{IncludePath: *include, Debug: *debug})
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(res.OutputPath, []byte(res.Code), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("compiled %s -> %s\n", res.SourcePath, res.OutputPath)
		return
	}

	summary, err := compiler.BuildProject(compiler.BuildOptions{
		SrcDir:      *srcDir,
		OutDir:      *outDir,
		IncludePath: *include,
		Debug:       *debug,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("compiled %d file(s) into %s\n", summary.FilesCompiled, *outDir)
	if summary.RuntimeEmitted {
		fmt.Printf("emitted %s/include/RuntimeLib.luau\n", *outDir)
	}
}

func runWatch(args []string) {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	srcDir := fs.String("src", "src", "source directory containing .go files")
	outDir := fs.String("out", "out", "output directory for compiled .luau files")
	include := fs.String("include", "", "custom Luau require expression for RuntimeLib")
	_ = fs.Parse(args)
	runWatchLoop(*srcDir, *outDir, *include)
}

func runWatchLoop(srcDir, outDir, include string) {
	fmt.Printf("watching %s -> %s (press Ctrl+C to stop)\n", srcDir, outDir)
	err := compiler.WatchProject(compiler.BuildOptions{
		SrcDir:      srcDir,
		OutDir:      outDir,
		IncludePath: include,
	}, 500*time.Millisecond, func(summary *compiler.BuildSummary, err error) {
		ts := time.Now().Format("15:04:05")
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%s] error: %v\n", ts, err)
			return
		}
		fmt.Printf("[%s] compiled %d file(s) into %s\n", ts, summary.FilesCompiled, outDir)
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runInit(args []string) {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}
	if err := compiler.InitProject(dir); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("initialized roblox-go project in %s\n", dir)
	fmt.Println("run `rbxgoc build` or `rbxgoc watch` to compile Go sources to Luau")
}

func printUsage() {
	fmt.Println(`rbxgoc - Go to Luau compiler for Roblox (like roblox-ts, for Go)

Usage:
  rbxgoc build [-src src] [-out out] [-file path] [-include expr] [-check] [-w|--watch]
  rbxgoc watch [-src src] [-out out] [-include expr]   (alias: -w, --watch)
  rbxgoc init [dir]
  rbxgoc version`)
}
