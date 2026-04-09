package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"pafaul/despagettifier/language"
	"pafaul/despagettifier/language/golang"
	"pafaul/despagettifier/language/js"
	"pafaul/despagettifier/language/rust"
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittergo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	treesitterrust "github.com/tree-sitter/tree-sitter-rust/bindings/go"
)

var languages = map[string]*language.Language{
	"js":   {Extension: ".js", Language: treesitter.NewLanguage(treesitterjs.Language()), Processor: new(js.Processor)},
	"go":   {Extension: ".go", Language: treesitter.NewLanguage(treesittergo.Language()), Processor: new(golang.Processor)},
	"rust": {Extension: ".rs", Language: treesitter.NewLanguage(treesitterrust.Language()), Processor: new(rust.Processor)},
}

func printHelp() {
	log.Println(`
Usage:
  go build -o main .
  ./main [flags] <file> [file ...]
  ./main [flags] <glob_pattern>

Flags:
  -sort mode   Sort analysis rows before printing. mode is one of:
                complexity — highest cyclomatic complexity first (ties by file path, then source position)
                line       — file path, then line and column within the file
                name       — function name (first column), then file path and source position
                (empty)    — processor order per file (default)
                With multiple input files, a non-empty mode sorts across all files and prints one table.

You may pass multiple files or shell-expanded paths. Quote a pattern to expand
wildcards (*, ?, [...]) inside this program. Recursive ** is not supported here;
use your shell to expand **/*.go into multiple arguments.

Examples:
  ./main foo.go bar.go
  ./main -sort complexity *.go
  ./main -sort line 'pkg/*.go'
  ./main *.go
  ./main 'pkg/*.go'

Note: patterns use filepath.Glob (no ** recursion). For trees of files, pass
paths expanded by your shell (e.g. zsh **/*.go) or run ./main once per directory.`)
}

func languageForFilename(filename string) *language.Language {
	for _, v := range languages {
		if v.SuitableFilename(filename) {
			return v
		}
	}
	return nil
}

func main() {
	sortFlag := flag.String("sort", "", "sort mode: complexity, line, name, or empty (global across files when set)")
	flag.Usage = printHelp
	flag.Parse()

	if len(flag.Args()) < 1 {
		printHelp()
		os.Exit(1)
	}

	sortMode, err := parseSortMode(*sortFlag)
	if err != nil {
		log.Fatalf("%v\n", err)
	}

	paths, err := expandPathPatterns(flag.Args())
	if err != nil {
		log.Fatalf("%v\n", err)
	}

	multi := len(paths) > 1

	parser := treesitter.NewParser()
	defer parser.Close()

	type parsedFile struct {
		path     string
		fileTree *treesitter.Tree
		res      []source_file.SourceFileProcessResult
	}

	work := make([]parsedFile, 0, len(paths))
	for _, filename := range paths {
		fileLang := languageForFilename(filename)
		if fileLang == nil {
			log.Fatalf("unknown language of the file: %v\n", filename)
		}

		code, err := os.ReadFile(filename)
		if err != nil {
			log.Fatalf("could not open file: %v", err.Error())
		}

		sourceFile := source_file.SourceFile{
			Filename: filename,
			Code:     code,
		}

		if err := parser.SetLanguage(fileLang.Language); err != nil {
			log.Fatalf("Could not set language, err: %v\n", err)
		}

		fileTree := parser.Parse(sourceFile.Code, nil)

		if fileLang.Processor == nil {
			fileTree.Close()
			log.Fatalf("source file processor is not configured for language: %v", fileLang.Extension)
		}

		res, err := fileLang.Processor.ProcessSourceFile(tree.NewFromTreeSitter(fileTree.RootNode()), &sourceFile)
		if err != nil {
			fileTree.Close()
			log.Fatalf("Cannot process source file %v, error: %v", sourceFile.String(), err)
		}

		work = append(work, parsedFile{path: filename, fileTree: fileTree, res: res})
	}

	defer func() {
		for i := range work {
			if work[i].fileTree != nil {
				work[i].fileTree.Close()
			}
		}
	}()

	header := "function | code place | decision points | exit points | cyclomatic complexity"

	if sortMode == SortNone {
		for _, w := range work {
			if multi {
				fmt.Printf("=== %s ===\n", w.path)
			}
			fmt.Println(header)
			for _, r := range w.res {
				fmt.Println(r.String())
			}
		}
		return
	}

	var flat []source_file.SourceFileProcessResult
	for _, w := range work {
		flat = append(flat, w.res...)
	}
	sortProcessResults(flat, sortMode)
	fmt.Println(header)
	for _, r := range flat {
		fmt.Println(r.String())
	}
}
