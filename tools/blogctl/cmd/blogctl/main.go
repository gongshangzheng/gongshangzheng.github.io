package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"gongshangzheng.github.io/tools/blogctl/internal/build"
	"gongshangzheng.github.io/tools/blogctl/internal/disclosure"
	"gongshangzheng.github.io/tools/blogctl/internal/filequery"
	"gongshangzheng.github.io/tools/blogctl/internal/lint"
	"gongshangzheng.github.io/tools/blogctl/internal/localroot"
	"gongshangzheng.github.io/tools/blogctl/internal/media"
	"gongshangzheng.github.io/tools/blogctl/internal/ops"
	"gongshangzheng.github.io/tools/blogctl/internal/render"
	"gongshangzheng.github.io/tools/blogctl/internal/search"
	"gongshangzheng.github.io/tools/blogctl/internal/serve"
	"gongshangzheng.github.io/tools/blogctl/internal/sm"
	"gongshangzheng.github.io/tools/blogctl/internal/store"
)

const defaultStorePath = ".blogctl/state.json"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, disclosure.SkillManual())
		return 2
	}
	switch args[0] {
	case "--skill":
		fmt.Print(disclosure.SkillManual())
		return 0
	case "--help", "-h", "help":
		fmt.Print(disclosure.SkillManual())
		return 0
	case "create":
		return cmdCreate(args[1:])
	case "list":
		return cmdList(args[1:])
	case "inspect":
		return cmdInspect(args[1:])
	case "transition":
		return cmdTransition(args[1:])
	case "answer":
		return cmdAnswer(args[1:])
	case "build":
		return cmdBuild(args[1:])
	case "draft":
		return cmdDraft(args[1:])
	case "lint":
		return cmdLint(args[1:])
	case "media":
		return cmdMedia(args[1:])
	case "render":
		return cmdRender(args[1:])
	case "search":
		return cmdSearch(args[1:])
	case "serve":
		return cmdServe(args[1:])
	case "root":
		return cmdRoot(args[1:])
	case "file":
		return cmdFile(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		return 2
	}
}

func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags []string
	var positionals []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && i+1 < len(args) {
				name := strings.TrimLeft(arg, "-")
				if f := fs.Lookup(name); f != nil {
					bf, isBool := f.Value.(interface{ IsBoolFlag() bool })
					if !isBool || !bf.IsBoolFlag() {
						i++
						flags = append(flags, args[i])
					}
				}
			}
			continue
		}
		positionals = append(positionals, arg)
	}
	if err := fs.Parse(flags); err != nil {
		return nil, err
	}
	return positionals, nil
}

func resolveStorePath(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	if env := os.Getenv("BLOGCTL_STORE"); env != "" {
		return env
	}
	return defaultStorePath
}

func writeJSON(v any) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "encode json: %v\n", err)
		return 1
	}
	return 0
}

func writeErr(err error, asJSON bool) int {
	if asJSON {
		var te *sm.TransitionError
		if errors.As(err, &te) {
			enc := json.NewEncoder(os.Stderr)
			enc.SetIndent("", "  ")
			_ = enc.Encode(te)
			return 1
		}
		enc := json.NewEncoder(os.Stderr)
		_ = enc.Encode(map[string]string{"error": err.Error()})
		return 1
	}
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	return 1
}

func cmdCreate(args []string) int {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	kind := fs.String("kind", "", "entity kind")
	title := fs.String("title", "", "display title")
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	entity, err := store.New(resolveStorePath(*storePath)).Create(sm.EntityKind(*kind), *title)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	view := disclosure.BuildInspect(entity)
	if *asJSON {
		return writeJSON(view)
	}
	fmt.Print(disclosure.FormatInspect(view))
	return 0
}

func cmdList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	entities, err := store.New(resolveStorePath(*storePath)).List()
	if err != nil {
		return writeErr(err, *asJSON)
	}
	views := make([]disclosure.InspectView, 0, len(entities))
	for _, entity := range entities {
		views = append(views, disclosure.BuildInspect(entity))
	}
	if *asJSON {
		return writeJSON(views)
	}
	if len(views) == 0 {
		fmt.Println("(no entities)")
		return 0
	}
	for _, v := range views {
		fmt.Printf("%s\t%s\t%s\t%s\n", v.UUID, v.Kind, v.State, v.Title)
	}
	return 0
}

func cmdInspect(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) != 1 {
		fmt.Fprintln(os.Stderr, "usage: blogctl inspect <uuid> [--store <path>] [--json]")
		return 2
	}
	entity, err := store.New(resolveStorePath(*storePath)).Get(pos[0])
	if err != nil {
		return writeErr(err, *asJSON)
	}
	view := disclosure.BuildInspect(entity)
	if *asJSON {
		return writeJSON(view)
	}
	fmt.Print(disclosure.FormatInspect(view))
	return 0
}

func parseFacts(raw string) (sm.Facts, error) {
	var facts sm.Facts
	if strings.TrimSpace(raw) == "" {
		return facts, nil
	}
	for _, part := range strings.Split(raw, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			return facts, fmt.Errorf("invalid fact %q (expected key=true|false)", part)
		}
		val, err := strconv.ParseBool(kv[1])
		if err != nil {
			return facts, fmt.Errorf("invalid boolean for fact %q: %w", kv[0], err)
		}
		switch kv[0] {
		case "has_sources":
			facts.HasSources = val
		case "has_headings":
			facts.HasHeadings = val
		case "has_reason":
			facts.HasReason = val
		case "file_exists":
			facts.FileExists = val
		case "zero_errors":
			facts.ZeroErrors = val
		case "zero_errors_and_http_200":
			facts.ZeroErrorsAndHTTP200 = val
		case "publish_job_pushed":
			facts.PublishJobPushed = val
		case "no_missing_assets":
			facts.NoMissingAssets = val
		case "tests_and_perf_ok":
			facts.TestsAndPerfOK = val
		case "encode_ok":
			facts.EncodeOK = val
		case "dims_json_updated":
			facts.DimsJSONUpdated = val
		default:
			return facts, fmt.Errorf("unknown fact %q", kv[0])
		}
	}
	return facts, nil
}

func cmdTransition(args []string) int {
	fs := flag.NewFlagSet("transition", flag.ContinueOnError)
	actor := fs.String("actor", "", "actor: machine|agent|human")
	factRaw := fs.String("fact", "", "comma-separated guard facts (key=true|false)")
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) != 2 {
		fmt.Fprintln(os.Stderr, "usage: blogctl transition <uuid> <event> --actor <role> [--fact k=v,...] [--store <path>] [--json]")
		return 2
	}
	facts, err := parseFacts(*factRaw)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	entity, _, err := store.New(resolveStorePath(*storePath)).ApplyTransition(
		pos[0],
		sm.Actor(*actor),
		sm.Event(pos[1]),
		facts,
	)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	view := disclosure.BuildInspect(entity)
	if *asJSON {
		return writeJSON(view)
	}
	fmt.Print(disclosure.FormatInspect(view))
	return 0
}

func cmdAnswer(args []string) int {
	fs := flag.NewFlagSet("answer", flag.ContinueOnError)
	actor := fs.String("actor", "", "actor: agent|human")
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) != 2 {
		fmt.Fprintln(os.Stderr, "usage: blogctl answer <uuid> <option-slug> --actor <role> [--store <path>] [--json]")
		return 2
	}
	entity, _, err := store.New(resolveStorePath(*storePath)).ApplyAnswer(
		pos[0],
		sm.Actor(*actor),
		pos[1],
	)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	view := disclosure.BuildInspect(entity)
	if *asJSON {
		return writeJSON(view)
	}
	fmt.Print(disclosure.FormatInspect(view))
	return 0
}

func cmdDraft(args []string) int {
	if len(args) == 0 || args[0] != "create" {
		fmt.Fprintln(os.Stderr, "usage: blogctl draft create --title <title> [--store <path>] [--json]")
		return 2
	}
	fs := flag.NewFlagSet("draft create", flag.ContinueOnError)
	title := fs.String("title", "", "draft title")
	storePath := fs.String("store", "", "state store path")
	asJSON := fs.Bool("json", false, "output JSON")
	if _, err := parseInterspersed(fs, args[1:]); err != nil {
		return 2
	}
	entity, err := ops.CreateDraft(store.New(resolveStorePath(*storePath)), *title)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	view := disclosure.BuildInspect(entity)
	if *asJSON {
		return writeJSON(view)
	}
	fmt.Print(disclosure.FormatInspect(view))
	return 0
}

func cmdLint(args []string) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	root := fs.String("root", "", "repository root directory")
	filePath := fs.String("file", "", "single HTML file to lint")
	perf := fs.Bool("perf", false, "run performance budget checks against <root>/public")
	asJSON := fs.Bool("json", false, "output JSON")
	if _, err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	repoRoot, err := localroot.Resolve(*root)
	if err != nil {
		return writeErr(err, *asJSON)
	}

	var findings []lint.Finding
	if *filePath == "" && !*perf {
		home, _ := os.UserHomeDir()
		repoFindings, err := ops.RunLint(ops.LintOptions{
			PagesDir:    filepath.Join(repoRoot, "src", "pages"),
			RepoRoot:    repoRoot,
			HomeDir:     home,
			StaticRoots: []string{filepath.Join(repoRoot, "public"), repoRoot},
		})
		if err != nil {
			return writeErr(err, *asJSON)
		}
		findings = append(findings, repoFindings...)
	}
	if *filePath != "" {
		htmlFindings, err := lint.CheckHTMLFile(*filePath)
		if err != nil {
			return writeErr(err, *asJSON)
		}
		findings = append(findings, htmlFindings...)
	}
	if *perf {
		perfFindings, _, err := lint.CheckPerfBudget(
			filepath.Join(repoRoot, "public"),
			filepath.Join(repoRoot, "data", "perf-heavy-pages.json"),
			lint.DefaultBudgets(),
		)
		if err != nil {
			return writeErr(err, *asJSON)
		}
		findings = append(findings, perfFindings...)
	}
	if findings == nil {
		findings = []lint.Finding{}
	}

	hasError := false
	for _, f := range findings {
		if f.Severity == lint.SeverityError {
			hasError = true
			break
		}
	}

	if *asJSON {
		if code := writeJSON(findings); code != 0 {
			return code
		}
	} else if len(findings) == 0 {
		fmt.Println("ok (0 findings)")
	} else {
		for _, f := range findings {
			fmt.Printf("%s\t%s\t%s:%d\t%s\n", f.Severity, f.Rule, f.Path, f.Line, f.Message)
		}
	}
	if hasError {
		return 1
	}
	return 0
}

func cmdMedia(args []string) int {
	if len(args) == 0 || args[0] != "ingest" {
		fmt.Fprintln(os.Stderr, "usage: blogctl media ingest <src> --out-dir <dir> [--dims <path>] [--key <rel>] [--json]")
		return 2
	}
	fs := flag.NewFlagSet("media ingest", flag.ContinueOnError)
	outDir := fs.String("out-dir", "", "output directory for webp assets")
	dimsPath := fs.String("dims", "", "optional media-dims.json path to update")
	key := fs.String("key", "", "optional key override for media-dims.json")
	asJSON := fs.Bool("json", false, "output JSON")
	pos, err := parseInterspersed(fs, args[1:])
	if err != nil {
		return 2
	}
	if len(pos) != 1 || *outDir == "" {
		fmt.Fprintln(os.Stderr, "usage: blogctl media ingest <src> --out-dir <dir> [--dims <path>] [--key <rel>] [--json]")
		return 2
	}
	res, err := media.Ingest(context.Background(), media.Options{
		SrcPath: pos[0],
		OutDir:  *outDir,
	})
	if err != nil {
		return writeErr(err, *asJSON)
	}
	dimsKey := ""
	if *dimsPath != "" {
		dimsKey = *key
		if dimsKey == "" {
			dimsKey = filepath.ToSlash(filepath.Base(res.PrimaryPath))
		}
		if _, err := media.UpdateDims(*dimsPath, media.DimsMap{dimsKey: {res.Width, res.Height}}); err != nil {
			return writeErr(err, *asJSON)
		}
	}
	if *asJSON {
		return writeJSON(struct {
			media.Result
			DimsKey string `json:"dims_key,omitempty"`
		}{
			Result:  res,
			DimsKey: dimsKey,
		})
	}
	fmt.Printf("%s (%dx%d, %d variants)\n", res.PrimaryPath, res.Width, res.Height, len(res.Variants))
	return 0
}

func cmdRender(args []string) int {
	if len(args) == 0 || args[0] != "mermaid" {
		fmt.Fprintln(os.Stderr, "usage: blogctl render mermaid <html-file> --cache-dir <dir> [--out <file>] [--mmdc <bin>] [--json]")
		return 2
	}
	fs := flag.NewFlagSet("render mermaid", flag.ContinueOnError)
	cacheDir := fs.String("cache-dir", "", "mermaid SVG cache directory")
	outPath := fs.String("out", "", "optional output HTML file path")
	mmdc := fs.String("mmdc", "", "optional mmdc binary for rendering cache misses")
	asJSON := fs.Bool("json", false, "output JSON")
	pos, err := parseInterspersed(fs, args[1:])
	if err != nil {
		return 2
	}
	if len(pos) != 1 || *cacheDir == "" {
		fmt.Fprintln(os.Stderr, "usage: blogctl render mermaid <html-file> --cache-dir <dir> [--out <file>] [--mmdc <bin>] [--json]")
		return 2
	}
	raw, err := os.ReadFile(pos[0])
	if err != nil {
		return writeErr(err, *asJSON)
	}
	opts := render.TransformOptions{
		Cache: render.NewCache(*cacheDir),
	}
	if *mmdc != "" {
		opts.Renderer = render.NewMMDCRenderer(render.MMDCConfig{Binary: *mmdc})
	}
	res, err := render.TransformHTML(context.Background(), string(raw), opts)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	if *outPath != "" {
		if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
			return writeErr(err, *asJSON)
		}
		if err := os.WriteFile(*outPath, []byte(res.HTML), 0o644); err != nil {
			return writeErr(err, *asJSON)
		}
	}
	if *asJSON {
		uncached := res.Uncached
		if uncached == nil {
			uncached = []render.UnrenderedBlock{}
		}
		return writeJSON(map[string]any{
			"total":           res.Total,
			"cache_hits":      res.CacheHits,
			"rendered":        res.Rendered,
			"uncached":        uncached,
			"scripts_removed": res.ScriptsRemoved,
			"out":             *outPath,
		})
	}
	if *outPath == "" {
		fmt.Print(res.HTML)
	} else {
		fmt.Printf("wrote %s (total=%d cache_hits=%d rendered=%d uncached=%d scripts_removed=%d)\n",
			*outPath, res.Total, res.CacheHits, res.Rendered, len(res.Uncached), res.ScriptsRemoved)
	}
	return 0
}

func cmdSearch(args []string) int {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	root := fs.String("root", "", "repository root directory")
	query := fs.String("query", "", "keyword query")
	tag := fs.String("tag", "", "tag filter")
	category := fs.String("category", "", "category filter")
	inRaw := fs.String("in", "", "comma-separated scopes: page,report,slide,draft")
	asJSON := fs.Bool("json", false, "output JSON")
	if _, err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	scopes, err := search.ParseScopes(strings.Split(*inRaw, ","))
	if err != nil {
		return writeErr(err, *asJSON)
	}
	repoRoot, err := localroot.Resolve(*root)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	items, err := search.Scan(repoRoot)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	matched := search.Filter(items, search.Query{
		Keyword:  *query,
		Tag:      *tag,
		Category: *category,
		Scopes:   scopes,
	})
	if matched == nil {
		matched = []search.Result{}
	}
	if *asJSON {
		return writeJSON(matched)
	}
	for _, item := range matched {
		fmt.Printf("%s\t%s\t%s\t%s\n", item.Source, item.Slug, item.Title, item.Path)
	}
	return 0
}

func cmdBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	root := fs.String("root", "", "repository root directory")
	full := fs.Bool("full", false, "force full rebuild ignoring cache")
	verbose := fs.Bool("verbose", false, "enable verbose build output")
	asJSON := fs.Bool("json", false, "output JSON summary")
	if _, err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	repoRoot, err := localroot.Resolve(*root)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	summary, err := build.Run(build.Options{
		Root:    repoRoot,
		Full:    *full,
		Verbose: *verbose,
	})
	if err != nil {
		return writeErr(err, *asJSON)
	}
	if *asJSON {
		return writeJSON(summary)
	}
	fmt.Printf("build complete: posts=%d articles=%d/%d taxonomy=%d/%d search=%d/%d mermaid=%d/%d lint_errors=%d lint_warnings=%d\n",
		summary.Posts,
		summary.Articles.Built, summary.Articles.Total,
		summary.Taxonomy.Built, summary.Taxonomy.Total,
		summary.Search.Built, summary.Search.Total,
		summary.MermaidHits, summary.MermaidRender,
		summary.LintErrors, summary.LintWarnings,
	)
	return 0
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	root := fs.String("root", "", "repository root directory")
	dir := fs.String("dir", "", "static root directory (default: <root>/public)")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	port := fs.Int("port", 0, "listen port (overrides port in --addr)")
	watch := fs.Bool("watch", false, "watch src/, assets/, and config.json and rebuild on changes")
	if _, err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	repoRoot, err := localroot.Resolve(*root)
	if err != nil {
		return writeErr(err, false)
	}
	serveDir := *dir
	if serveDir == "" {
		serveDir = filepath.Join(repoRoot, "public")
	}
	listenAddr := *addr
	if *port > 0 {
		host := "127.0.0.1"
		if idx := strings.LastIndex(listenAddr, ":"); idx >= 0 {
			host = listenAddr[:idx]
		}
		listenAddr = fmt.Sprintf("%s:%d", host, *port)
	}
	cfg := serve.Config{
		Root:  serveDir,
		Addr:  listenAddr,
		Watch: *watch,
	}
	if *watch {
		cfg.WatchDirs = []string{
			filepath.Join(repoRoot, "src"),
			filepath.Join(repoRoot, "assets"),
			filepath.Join(repoRoot, "config.json"),
		}
		cfg.OnChange = func(_ context.Context) error {
			_, err := build.Run(build.Options{Root: repoRoot})
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := serve.ListenAndServe(ctx, cfg); err != nil {
		return writeErr(err, false)
	}
	return 0
}

func cmdRoot(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: blogctl root init <dir> | root show | root clear")
		return 2
	}
	switch args[0] {
	case "init":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: blogctl root init <dir>")
			return 2
		}
		saved, err := localroot.Save(args[1])
		if err != nil {
			return writeErr(err, false)
		}
		fmt.Printf("saved blog root: %s\n", saved)
		return 0
	case "show":
		flagRoot := ""
		if len(args) == 2 {
			flagRoot = args[1]
		}
		root, source, err := localroot.Show(flagRoot)
		if err != nil {
			return writeErr(err, false)
		}
		fmt.Printf("%s (%s)\n", root, source)
		return 0
	case "clear":
		home, err := os.UserHomeDir()
		if err != nil {
			return writeErr(err, false)
		}
		if err := os.Remove(localroot.SavePath(home)); err != nil && !os.IsNotExist(err) {
			return writeErr(err, false)
		}
		fmt.Println("cleared saved blog root")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown root subcommand %q\n", args[0])
		return 2
	}
}

func parseScopesFlag(inRaw string) ([]string, bool) {
	scopes, err := search.ParseScopes(strings.Split(inRaw, ","))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return nil, false
	}
	return scopes, true
}

func cmdFile(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: blogctl file list | file tree | file show <ref> [chapter]")
		return 2
	}
	fs := flag.NewFlagSet("file", flag.ContinueOnError)
	root := fs.String("root", "", "repository root directory")
	inRaw := fs.String("in", "", "comma-separated scopes: page,report,slide,draft")
	depth := fs.Int("depth", 0, "tree depth limit (0 = unlimited)")
	asJSON := fs.Bool("json", false, "output JSON")
	sub := args[0]
	pos, err := parseInterspersed(fs, args[1:])
	if err != nil {
		return 2
	}
	scopes, ok := parseScopesFlag(*inRaw)
	if !ok {
		return 2
	}
	repoRoot, err := localroot.Resolve(*root)
	if err != nil {
		return writeErr(err, *asJSON)
	}
	switch sub {
	case "list":
		entries, err := filequery.List(repoRoot, scopes)
		if err != nil {
			return writeErr(err, *asJSON)
		}
		if *asJSON {
			return writeJSON(entries)
		}
		for _, e := range entries {
			fmt.Printf("%s\t%s\t%s\t%s\t%dkB\t%s\n", e.Source, e.Slug, e.Title, e.Path, e.Size/1024, e.Modified)
		}
		return 0
	case "tree":
		out, err := filequery.Tree(repoRoot, scopes, *depth)
		if err != nil {
			return writeErr(err, false)
		}
		fmt.Print(out)
		return 0
	case "show":
		if len(pos) < 1 || len(pos) > 2 {
			fmt.Fprintln(os.Stderr, "usage: blogctl file show <slug|title|path> [chapter] [--in <scopes>] [--json]")
			return 2
		}
		ref := pos[0]
		if len(pos) == 2 {
			section, entry, err := filequery.ShowSection(repoRoot, ref, pos[1], scopes)
			if err != nil {
				return writeErr(err, false)
			}
			fmt.Printf("# %s — %s (%s)\n\n", ref, entry.Title, entry.Path)
			fmt.Print(section)
			return 0
		}
		headings, entry, err := filequery.Sections(repoRoot, ref, scopes)
		if err != nil {
			return writeErr(err, *asJSON)
		}
		if *asJSON {
			return writeJSON(map[string]any{
				"file":     entry,
				"sections": headings,
			})
		}
		fmt.Printf("%s — %s (%s)\n", ref, entry.Title, entry.Path)
		for _, h := range headings {
			fmt.Printf("  %s%s\n", h.Number, h.Text)
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown file subcommand %q\n", sub)
		return 2
	}
}
