package app

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	jsonexport "github.com/Kgym-Hina/cs_demo_analyzer/internal/export/json"
	textexport "github.com/Kgym-Hina/cs_demo_analyzer/internal/export/text"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/parser"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/ui"
)

func Run(args []string, output io.Writer) error {
	if len(args) > 0 && strings.EqualFold(args[0], "ui") {
		options, err := ui.ParseOptions(args[1:], output, ui.LocalMode)
		if err != nil {
			return err
		}
		return ui.Run(output, options)
	}
	if len(args) > 0 && strings.EqualFold(args[0], "serve") {
		options, err := ui.ParseOptions(args[1:], output, ui.RemoteMode)
		if err != nil {
			return err
		}
		return ui.Run(output, options)
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: cs-analyzer <match.dem> | cs-analyzer ui [flags] | cs-analyzer serve [flags]")
	}

	inputPath := args[0]
	if !strings.EqualFold(filepath.Ext(inputPath), ".dem") {
		return fmt.Errorf("input must be a .dem file: %s", inputPath)
	}

	match, err := parser.Analyze(inputPath)
	if err != nil {
		return fmt.Errorf("analyze demo: %w", err)
	}

	basePath := strings.TrimSuffix(inputPath, filepath.Ext(inputPath))
	jsonPath := basePath + ".json"
	textPath := basePath + ".txt"
	if err := jsonexport.Write(jsonPath, match); err != nil {
		return err
	}
	if err := textexport.Write(textPath, match); err != nil {
		return err
	}

	fmt.Fprintf(output, "Generated %s\nGenerated %s\n", jsonPath, textPath)
	return nil
}
