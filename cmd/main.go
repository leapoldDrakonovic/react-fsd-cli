package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fsd-cli/internal/fsd"
)

func main() {
	if len(os.Args) < 2 {
		printRootHelp()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "help", "-h", "--help":
		printRootHelp()
		return
	case "init":
		runInit(os.Args[2:])
		return
	case "gen", "generate":
		runGen(os.Args[2:])
		return
	case "version", "-v", "--version":
		fmt.Println("fsd-cli v0.1.0")
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printRootHelp()
		os.Exit(1)
	}
}

func printRootHelp() {
	fmt.Println("Usage: fsd-cli <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  init           Create base FSD folder structure")
	fmt.Println("  gen|generate   Generate a slice in a layer (entities/features/widgets/pages)")
	fmt.Println("  version        Print version")
	fmt.Println()
	fmt.Println("Run 'fsd-cli <command> -h' for command-specific help.")
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	root := fs.String("root", ".", "Root directory where structure will be created")
	fs.SetOutput(os.Stdout)
	fs.Usage = func() {
		fmt.Println("Usage: fsd-cli init [--root PATH]")
		fmt.Println("Creates base FSD structure: app, pages, widgets, features, entities, shared/(ui,lib,config,api)")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve root: %v\n", err)
		os.Exit(1)
	}

	if err := fsd.CreateBaseStructure(absRoot); err != nil {
		fmt.Fprintf(os.Stderr, "init error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Initialized FSD structure at %s\n", absRoot)
}

func runGen(args []string) {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	root := fs.String("root", ".", "Root directory where structure will be generated")
	withUI := fs.Bool("with-ui", true, "Generate UI component stub")
	withModel := fs.Bool("with-model", true, "Generate model stub")
	withLib := fs.Bool("with-lib", true, "Generate lib stub")
	fs.SetOutput(os.Stdout)
	fs.Usage = func() {
		fmt.Println("Usage: fsd-cli gen <layer> <name> [--root PATH] [--with-ui=true] [--with-model=true] [--with-lib=true]")
		fmt.Println("Layers: entities, features, widgets, pages")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return
	}
	remaining := fs.Args()
	if len(remaining) < 2 {
		fs.Usage()
		os.Exit(1)
	}
	layer := strings.ToLower(remaining[0])
	name := remaining[1]

	if err := validateLayer(layer); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if err := validateName(name); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve root: %v\n", err)
		os.Exit(1)
	}

	opts := fsd.GenerateOptions{
		Root:      absRoot,
		Layer:     layer,
		Name:      name,
		WithUI:    *withUI,
		WithModel: *withModel,
		WithLib:   *withLib,
	}

	outPath, err := fsd.GenerateSlice(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated %s/%s at %s\n", layer, name, outPath)
}

func validateLayer(layer string) error {
	switch layer {
	case "entities", "features", "widgets", "pages":
		return nil
	default:
		return errors.New("layer must be one of: entities, features, widgets, pages")
	}
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required and cannot be empty")
	}
	if strings.ContainsAny(name, " /\\:\t\n") {
		return errors.New("name must not contain spaces or path separators")
	}
	return nil
}
