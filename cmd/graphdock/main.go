package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/graphdock/graphdock/internal/graph"
	"github.com/graphdock/graphdock/internal/model"
	"github.com/graphdock/graphdock/internal/scanner"
)

const version = "0.1.0-spike"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "scan":
		err = runScan(ctx, os.Args[2:])
	case "blast-radius":
		err = runBlastRadius(ctx, os.Args[2:])
	case "pr-comment":
		err = runPRComment(ctx, os.Args[2:])
	case "export-backstage":
		err = runExportBackstage(ctx, os.Args[2:])
	case "version":
		fmt.Printf("graphdock %s\n", version)
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "error: unknown subcommand %q\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `graphdock - Zero-YAML auto-discovery service catalog & dependency graph

Usage:
  graphdock <command> [flags]

Commands:
  scan              Scan a repository and emit metadata-only graph JSON
  blast-radius      Compute upstream/downstream impact for a service or resource
  pr-comment        Render a sticky Markdown PR blast-radius comment
  export-backstage  Export discovered graph as one-way Backstage catalog-info.yaml
  version           Print GraphDock CLI version

Run "graphdock <command> -h" for command-specific flags.`)
}

func runScan(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root directory to scan")
	overrides := fs.String("overrides", "", "optional path to human overrides JSON file")
	outPath := fs.String("output", "", "write JSON output to file instead of stdout")
	exportBS := fs.String("export-backstage", "", "optional path to also write Backstage catalog-info.yaml")
	minBSConf := fs.Float64("backstage-min-confidence", 0.70, "minimum edge confidence included in Backstage export")
	pretty := fs.Bool("pretty", true, "pretty-print JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}

	g, err := scanner.Scan(scanner.Options{
		RootDir:       *root,
		OverridesPath: *overrides,
	})
	if err != nil {
		return err
	}

	data, err := marshalJSON(g, *pretty)
	if err != nil {
		return err
	}

	if *outPath != "" {
		if err := writeFileSafe(*outPath, data); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "scanned %d files -> %d services, %d entities, %d edges (%d verified, %d orphan) in %dms\n",
			g.Stats.ScannedFiles, g.Stats.ServiceCount, g.Stats.EntityCount, g.Stats.EdgeCount, g.Stats.VerifiedEdges, g.Stats.OrphanServices, g.Stats.DurationMs)
	} else {
		_, _ = os.Stdout.Write(data)
		_, _ = os.Stdout.Write([]byte("\n"))
	}

	if *exportBS != "" {
		yamlData := graph.ExportBackstageYAML(g, *minBSConf)
		if err := writeFileSafe(*exportBS, []byte(yamlData)); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "exported Backstage catalog to %s\n", *exportBS)
	}
	return nil
}

func runBlastRadius(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("blast-radius", flag.ContinueOnError)
	graphPath := fs.String("graph", "", "path to scan JSON file (optional if --root is provided)")
	root := fs.String("root", ".", "repository root directory (used if --graph is empty)")
	overrides := fs.String("overrides", "", "optional overrides JSON file")
	target := fs.String("target", "", "target entity ID or name (required)")
	direction := fs.String("direction", "downstream", "traversal direction: downstream | upstream | both")
	minConf := fs.Float64("min-confidence", 0.70, "minimum edge confidence threshold (0.0 - 1.0)")
	verifiedOnly := fs.Bool("verified-only", false, "include only verified or pinned edges")
	maxDepth := fs.Int("max-depth", graph.DefaultMaxDepth, "maximum traversal hops (hard cap 6)")
	pretty := fs.Bool("pretty", true, "pretty-print JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *target == "" {
		return fmt.Errorf("--target is required")
	}

	g, err := loadOrScanGraph(*graphPath, *root, *overrides)
	if err != nil {
		return err
	}

	report, err := graph.ComputeBlastRadius(g, *target, graph.BlastOptions{
		Direction:     *direction,
		MinConfidence: *minConf,
		VerifiedOnly:  *verifiedOnly,
		MaxDepth:      *maxDepth,
	})
	if err != nil {
		return err
	}

	data, err := marshalJSON(report, *pretty)
	if err != nil {
		return err
	}
	_, _ = os.Stdout.Write(data)
	_, _ = os.Stdout.Write([]byte("\n"))
	return nil
}

func runPRComment(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("pr-comment", flag.ContinueOnError)
	graphPath := fs.String("graph", "", "path to scan JSON file (optional if --root is provided)")
	root := fs.String("root", ".", "repository root directory (used if --graph is empty)")
	overrides := fs.String("overrides", "", "optional overrides JSON file")
	target := fs.String("target", "", "changed service entity ID or name (required)")
	direction := fs.String("direction", "downstream", "traversal direction: downstream | upstream | both")
	minConf := fs.Float64("min-confidence", 0.70, "minimum edge confidence threshold")
	verifiedOnly := fs.Bool("verified-only", false, "include only verified or pinned edges")
	maxDepth := fs.Int("max-depth", graph.DefaultMaxDepth, "maximum traversal hops")
	graphURL := fs.String("graph-url", "", "optional deep link to interactive graph UI")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *target == "" {
		return fmt.Errorf("--target is required")
	}

	g, err := loadOrScanGraph(*graphPath, *root, *overrides)
	if err != nil {
		return err
	}

	report, err := graph.ComputeBlastRadius(g, *target, graph.BlastOptions{
		Direction:     *direction,
		MinConfidence: *minConf,
		VerifiedOnly:  *verifiedOnly,
		MaxDepth:      *maxDepth,
	})
	if err != nil {
		return err
	}

	fmt.Print(graph.RenderPRComment(report, *graphURL))
	return nil
}

func runExportBackstage(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("export-backstage", flag.ContinueOnError)
	graphPath := fs.String("graph", "", "path to scan JSON file (optional if --root is provided)")
	root := fs.String("root", ".", "repository root directory (used if --graph is empty)")
	overrides := fs.String("overrides", "", "optional overrides JSON file")
	minConf := fs.Float64("min-confidence", 0.70, "minimum edge confidence threshold")
	outPath := fs.String("output", "", "write catalog-info.yaml to file instead of stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}

	g, err := loadOrScanGraph(*graphPath, *root, *overrides)
	if err != nil {
		return err
	}
	yamlData := graph.ExportBackstageYAML(g, *minConf)
	if *outPath != "" {
		if err := writeFileSafe(*outPath, []byte(yamlData)); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "exported Backstage catalog to %s\n", *outPath)
		return nil
	}
	fmt.Print(yamlData)
	return nil
}

func loadOrScanGraph(graphPath, root, overrides string) (model.Graph, error) {
	if graphPath != "" {
		clean := filepath.Clean(graphPath)
		data, err := os.ReadFile(clean)
		if err != nil {
			return model.Graph{}, fmt.Errorf("read graph JSON: %w", err)
		}
		var g model.Graph
		if err := json.Unmarshal(data, &g); err != nil {
			return model.Graph{}, fmt.Errorf("parse graph JSON: %w", err)
		}
		return g, nil
	}
	return scanner.Scan(scanner.Options{
		RootDir:       root,
		OverridesPath: overrides,
	})
}

func marshalJSON(v any, pretty bool) ([]byte, error) {
	if pretty {
		return json.MarshalIndent(v, "", "  ")
	}
	return json.Marshal(v)
}

func writeFileSafe(path string, data []byte) error {
	clean := filepath.Clean(path)
	dir := filepath.Dir(clean)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}
	if err := os.WriteFile(clean, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", clean, err)
	}
	return nil
}
