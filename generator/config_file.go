package generator

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	// DefaultConfigFileName is the preferred repository-root config filename.
	DefaultConfigFileName = ".go-enum.yaml"
	// AltConfigFileName is the alternate repository-root config filename.
	AltConfigFileName = ".go-enum.yml"
	// DefaultOutputSuffix is the default generated filename suffix before ".go".
	DefaultOutputSuffix = "_enum"
)

// EnumOptionSet holds enum-scoped options supported in config defaults, path overrides,
// per-enum overrides, and CLI overrides. Nil fields inherit from lower-precedence layers.
type EnumOptionSet struct {
	NoPrefix    *bool              `yaml:"noprefix,omitempty" json:"noprefix,omitempty"`
	NoIota      *bool              `yaml:"no_iota,omitempty" json:"no_iota,omitempty"`
	Lower       *bool              `yaml:"lower,omitempty" json:"lower,omitempty"`
	NoCase      *bool              `yaml:"nocase,omitempty" json:"nocase,omitempty"`
	Marshal     *bool              `yaml:"marshal,omitempty" json:"marshal,omitempty"`
	SQL         *bool              `yaml:"sql,omitempty" json:"sql,omitempty"`
	SQLInt      *bool              `yaml:"sqlint,omitempty" json:"sqlint,omitempty"`
	Flag        *bool              `yaml:"flag,omitempty" json:"flag,omitempty"`
	Prefix      *string            `yaml:"prefix,omitempty" json:"prefix,omitempty"`
	Names       *bool              `yaml:"names,omitempty" json:"names,omitempty"`
	Values      *bool              `yaml:"values,omitempty" json:"values,omitempty"`
	NoCamel     *bool              `yaml:"nocamel,omitempty" json:"nocamel,omitempty"`
	Ptr         *bool              `yaml:"ptr,omitempty" json:"ptr,omitempty"`
	SQLNullInt  *bool              `yaml:"sqlnullint,omitempty" json:"sqlnullint,omitempty"`
	SQLNullStr  *bool              `yaml:"sqlnullstr,omitempty" json:"sqlnullstr,omitempty"`
	MustParse   *bool              `yaml:"mustparse,omitempty" json:"mustparse,omitempty"`
	ForceLower  *bool              `yaml:"forcelower,omitempty" json:"forcelower,omitempty"`
	ForceUpper  *bool              `yaml:"forceupper,omitempty" json:"forceupper,omitempty"`
	NoComments  *bool              `yaml:"nocomments,omitempty" json:"nocomments,omitempty"`
	NoParse     *bool              `yaml:"noparse,omitempty" json:"noparse,omitempty"`
	Aliases     *map[string]string `yaml:"aliases,omitempty" json:"aliases,omitempty"`
	Initialisms *[]string          `yaml:"initialisms,omitempty" json:"initialisms,omitempty"`
}

// OptionSet holds both enum-scoped and file-scoped options for defaults, path overrides,
// and CLI overrides. Nil fields inherit from lower-precedence layers.
type OptionSet struct {
	EnumOptionSet `yaml:",inline"`
	JSONPkg       *string   `yaml:"jsonpkg,omitempty" json:"jsonpkg,omitempty"`
	OutputSuffix  *string   `yaml:"output_suffix,omitempty" json:"output_suffix,omitempty"`
	Templates     *[]string `yaml:"templates,omitempty" json:"templates,omitempty"`
	BuildTags     *[]string `yaml:"buildtags,omitempty" json:"buildtags,omitempty"`
}

// PathOverride applies an OptionSet to input files whose path (relative to the config file
// directory) matches Match.
type PathOverride struct {
	Match     string `yaml:"match" json:"match"`
	OptionSet `yaml:",inline"`
}

// FileConfig represents a .go-enum.yaml configuration file.
type FileConfig struct {
	Dir      string                   `yaml:"-" json:"-"`
	Path     string                   `yaml:"-" json:"-"`
	Defaults OptionSet                `yaml:"defaults,omitempty" json:"defaults,omitempty"`
	Paths    []PathOverride           `yaml:"paths,omitempty" json:"paths,omitempty"`
	Enums    map[string]EnumOptionSet `yaml:"enums,omitempty" json:"enums,omitempty"`
}

// ResolvedFileConfig contains the effective GeneratorConfig and output suffix for one input file.
type ResolvedFileConfig struct {
	Config       GeneratorConfig
	OutputSuffix string
}

// DiscoverConfigFile walks upward from startPath (a file or directory) looking for
// .go-enum.yaml or .go-enum.yml. Discovery stops after inspecting the first directory
// containing a go.mod or .git boundary. Returns ("", nil) if no config file is found.
func DiscoverConfigFile(startPath string) (string, error) {
	if startPath == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("discover config: get working directory: %w", err)
		}
		startPath = wd
	}

	abs, err := filepath.Abs(startPath)
	if err != nil {
		return "", fmt.Errorf("discover config: resolve path %q: %w", startPath, err)
	}

	dir := abs
	if info, statErr := os.Stat(abs); statErr == nil && !info.IsDir() {
		dir = filepath.Dir(abs)
	}

	for {
		yamlPath := filepath.Join(dir, DefaultConfigFileName)
		ymlPath := filepath.Join(dir, AltConfigFileName)

		hasYAML := isRegularFile(yamlPath)
		hasYML := isRegularFile(ymlPath)
		if hasYAML && hasYML {
			return "", fmt.Errorf("ambiguous config in %s: both %s and %s exist", dir, DefaultConfigFileName, AltConfigFileName)
		}
		if hasYAML {
			return yamlPath, nil
		}
		if hasYML {
			return ymlPath, nil
		}

		if isRepoOrModuleBoundary(dir) {
			return "", nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func isRegularFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func isRepoOrModuleBoundary(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return true
	}
	return false
}

// LoadFileConfig reads, parses, and validates a .go-enum.yaml configuration file.
// Unknown YAML fields are rejected.
func LoadFileConfig(configPath string) (*FileConfig, error) {
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config %q: %w", configPath, err)
	}

	raw, err := os.ReadFile(absPath) //nolint:gosec // user-specified or discovered config file path
	if err != nil {
		return nil, fmt.Errorf("load config %q: %w", absPath, err)
	}

	fc, err := ParseFileConfig(raw, filepath.Dir(absPath))
	if err != nil {
		return nil, fmt.Errorf("load config %q: %w", absPath, err)
	}
	fc.Path = absPath
	return fc, nil
}

// ParseFileConfig parses and validates YAML bytes into a FileConfig rooted at configDir.
// Unknown YAML fields are rejected.
func ParseFileConfig(raw []byte, configDir string) (*FileConfig, error) {
	fc := &FileConfig{Dir: configDir}
	if len(bytes.TrimSpace(raw)) == 0 {
		return fc, nil
	}

	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(fc); err != nil {
		if errors.Is(err, io.EOF) {
			return fc, nil
		}
		return nil, err
	}

	// Reject trailing YAML documents to prevent silent partial parsing.
	var extra any
	if err := dec.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("unexpected trailing YAML document: %w", err)
	} else if err == nil {
		return nil, errors.New("unexpected multiple YAML documents in config file")
	}

	fc.Dir = configDir
	if err := fc.Validate(); err != nil {
		return nil, err
	}
	return fc, nil
}

// Validate checks path patterns, enum keys, and option values within fc.
func (fc *FileConfig) Validate() error {
	if fc == nil {
		return nil
	}

	if err := validateEnumOptionSet("defaults", fc.Defaults.EnumOptionSet); err != nil {
		return err
	}

	for i, po := range fc.Paths {
		if strings.TrimSpace(po.Match) == "" {
			return fmt.Errorf("paths[%d]: match pattern must not be empty", i)
		}
		if err := validatePathPattern(po.Match); err != nil {
			return fmt.Errorf("paths[%d] (%q): %w", i, po.Match, err)
		}
		if err := validateEnumOptionSet(fmt.Sprintf("paths[%d] (%q)", i, po.Match), po.EnumOptionSet); err != nil {
			return err
		}
	}

	for enumName, opts := range fc.Enums {
		if strings.TrimSpace(enumName) == "" {
			return errors.New("enums: enum name key must not be empty")
		}
		if err := validateEnumOptionSet(fmt.Sprintf("enums.%s", enumName), opts); err != nil {
			return err
		}
	}

	return nil
}

func validateEnumOptionSet(scope string, opts EnumOptionSet) error {
	if opts.Initialisms != nil {
		if _, err := ParseInitialisms(*opts.Initialisms); err != nil {
			return fmt.Errorf("%s.initialisms: %w", scope, err)
		}
	}
	return nil
}

// Resolve computes the effective GeneratorConfig and output suffix for filePath
// using strict layered precedence:
//
//	CLI flag > per-enum override > per-path override > config defaults > built-in defaults
//
// A nil receiver is valid and resolves cliOverrides on top of built-in defaults.
func (fc *FileConfig) Resolve(filePath string, cliOverrides OptionSet) (ResolvedFileConfig, error) {
	baseLayer := OptionSet{}

	if fc != nil {
		baseLayer.mergeFrom(fc.Defaults, fc.Dir)

		relPath, hasRel := relativeConfigPath(fc.Dir, filePath)
		if hasRel {
			for _, po := range fc.Paths {
				matched, err := matchConfigPath(po.Match, relPath)
				if err != nil {
					return ResolvedFileConfig{}, fmt.Errorf("match path override %q: %w", po.Match, err)
				}
				if matched {
					baseLayer.mergeFrom(po.OptionSet, fc.Dir)
				}
			}
		}
	}

	// File-level effective config: baseLayer (built-in + defaults + paths) < CLI.
	fileLayer := baseLayer.clone()
	fileLayer.mergeFrom(cliOverrides, "")

	resolved, err := fileLayer.toResolvedConfig(false)
	if err != nil {
		return ResolvedFileConfig{}, err
	}

	// Per-enum overrides: built-in < defaults < paths < per-enum < CLI.
	// Incompatible flag checks (such as noparse + mustparse) are deferred to
	// Generator.Generate for per-enum overrides so an override for an enum in
	// another file does not cause false errors on unrelated files.
	if fc != nil && len(fc.Enums) > 0 {
		overrides := make(map[string]GeneratorConfig, len(fc.Enums))
		for enumName, enumOpts := range fc.Enums {
			enumLayer := baseLayer.clone()
			enumLayer.mergeEnumFrom(enumOpts)
			enumLayer.mergeFrom(cliOverrides, "")

			enumResolved, err := enumLayer.toResolvedConfig(false)
			if err != nil {
				return ResolvedFileConfig{}, fmt.Errorf("enum %q: %w", enumName, err)
			}
			overrides[enumName] = enumResolved.Config
		}
		resolved.Config.EnumOverrides = overrides
	} else if resolved.Config.NoParse && resolved.Config.MustParse {
		return ResolvedFileConfig{}, errors.New("--noparse and --mustparse are incompatible: MustParse requires the Parse method to exist")
	}

	return resolved, nil
}

func (o OptionSet) clone() OptionSet {
	out := OptionSet{
		EnumOptionSet: o.EnumOptionSet.clone(),
		JSONPkg:       clonePtr(o.JSONPkg),
		OutputSuffix:  clonePtr(o.OutputSuffix),
		Templates:     cloneSlicePtr(o.Templates),
		BuildTags:     cloneSlicePtr(o.BuildTags),
	}
	return out
}

func (e EnumOptionSet) clone() EnumOptionSet {
	return EnumOptionSet{
		NoPrefix:    clonePtr(e.NoPrefix),
		NoIota:      clonePtr(e.NoIota),
		Lower:       clonePtr(e.Lower),
		NoCase:      clonePtr(e.NoCase),
		Marshal:     clonePtr(e.Marshal),
		SQL:         clonePtr(e.SQL),
		SQLInt:      clonePtr(e.SQLInt),
		Flag:        clonePtr(e.Flag),
		Prefix:      clonePtr(e.Prefix),
		Names:       clonePtr(e.Names),
		Values:      clonePtr(e.Values),
		NoCamel:     clonePtr(e.NoCamel),
		Ptr:         clonePtr(e.Ptr),
		SQLNullInt:  clonePtr(e.SQLNullInt),
		SQLNullStr:  clonePtr(e.SQLNullStr),
		MustParse:   clonePtr(e.MustParse),
		ForceLower:  clonePtr(e.ForceLower),
		ForceUpper:  clonePtr(e.ForceUpper),
		NoComments:  clonePtr(e.NoComments),
		NoParse:     clonePtr(e.NoParse),
		Aliases:     cloneMapPtr(e.Aliases),
		Initialisms: cloneSlicePtr(e.Initialisms),
	}
}

func (o *OptionSet) mergeFrom(src OptionSet, templateBaseDir string) {
	o.mergeEnumFrom(src.EnumOptionSet)
	if src.JSONPkg != nil {
		o.JSONPkg = clonePtr(src.JSONPkg)
	}
	if src.OutputSuffix != nil {
		o.OutputSuffix = clonePtr(src.OutputSuffix)
	}
	if src.Templates != nil {
		resolved := make([]string, len(*src.Templates))
		for i, tmpl := range *src.Templates {
			if templateBaseDir != "" && !filepath.IsAbs(tmpl) {
				resolved[i] = filepath.Join(templateBaseDir, tmpl)
			} else {
				resolved[i] = tmpl
			}
		}
		o.Templates = &resolved
	}
	if src.BuildTags != nil {
		o.BuildTags = cloneSlicePtr(src.BuildTags)
	}
}

func (o *OptionSet) mergeEnumFrom(src EnumOptionSet) {
	if src.NoPrefix != nil {
		o.NoPrefix = clonePtr(src.NoPrefix)
	}
	if src.NoIota != nil {
		o.NoIota = clonePtr(src.NoIota)
	}
	if src.Lower != nil {
		o.Lower = clonePtr(src.Lower)
	}
	if src.NoCase != nil {
		o.NoCase = clonePtr(src.NoCase)
	}
	if src.Marshal != nil {
		o.Marshal = clonePtr(src.Marshal)
	}
	if src.SQL != nil {
		o.SQL = clonePtr(src.SQL)
	}
	if src.SQLInt != nil {
		o.SQLInt = clonePtr(src.SQLInt)
	}
	if src.Flag != nil {
		o.Flag = clonePtr(src.Flag)
	}
	if src.Prefix != nil {
		o.Prefix = clonePtr(src.Prefix)
	}
	if src.Names != nil {
		o.Names = clonePtr(src.Names)
	}
	if src.Values != nil {
		o.Values = clonePtr(src.Values)
	}
	if src.NoCamel != nil {
		o.NoCamel = clonePtr(src.NoCamel)
	}
	if src.Ptr != nil {
		o.Ptr = clonePtr(src.Ptr)
	}
	if src.SQLNullInt != nil {
		o.SQLNullInt = clonePtr(src.SQLNullInt)
	}
	if src.SQLNullStr != nil {
		o.SQLNullStr = clonePtr(src.SQLNullStr)
	}
	if src.MustParse != nil {
		o.MustParse = clonePtr(src.MustParse)
	}
	if src.ForceLower != nil {
		o.ForceLower = clonePtr(src.ForceLower)
	}
	if src.ForceUpper != nil {
		o.ForceUpper = clonePtr(src.ForceUpper)
	}
	if src.NoComments != nil {
		o.NoComments = clonePtr(src.NoComments)
	}
	if src.NoParse != nil {
		o.NoParse = clonePtr(src.NoParse)
	}
	if src.Aliases != nil {
		o.Aliases = cloneMapPtr(src.Aliases)
	}
	if src.Initialisms != nil {
		o.Initialisms = cloneSlicePtr(src.Initialisms)
	}
}

func (o OptionSet) toResolvedConfig(checkIncompatible bool) (ResolvedFileConfig, error) {
	cfg := *NewGeneratorConfig()
	outputSuffix := DefaultOutputSuffix

	lower := derefBool(o.Lower)
	noCase := derefBool(o.NoCase)

	cfg.NoPrefix = derefBool(o.NoPrefix)
	cfg.NoIota = derefBool(o.NoIota)
	cfg.LowercaseLookup = lower || noCase
	cfg.CaseInsensitive = noCase
	cfg.Marshal = derefBool(o.Marshal)
	cfg.SQL = derefBool(o.SQL)
	cfg.SQLInt = derefBool(o.SQLInt)
	cfg.Flag = derefBool(o.Flag)
	cfg.Names = derefBool(o.Names)
	cfg.Values = derefBool(o.Values)
	cfg.LeaveSnakeCase = derefBool(o.NoCamel)
	cfg.Ptr = derefBool(o.Ptr)
	cfg.SQLNullInt = derefBool(o.SQLNullInt)
	cfg.SQLNullStr = derefBool(o.SQLNullStr)
	cfg.MustParse = derefBool(o.MustParse)
	cfg.ForceLower = derefBool(o.ForceLower)
	cfg.ForceUpper = derefBool(o.ForceUpper)
	cfg.NoComments = derefBool(o.NoComments)
	cfg.NoParse = derefBool(o.NoParse)

	if o.Prefix != nil {
		cfg.Prefix = *o.Prefix
	}
	if o.JSONPkg != nil && *o.JSONPkg != "" {
		cfg.JSONPkg = *o.JSONPkg
	}
	if o.OutputSuffix != nil && *o.OutputSuffix != "" {
		outputSuffix = *o.OutputSuffix
	}
	if o.Aliases != nil {
		cfg.ReplacementNames = maps.Clone(*o.Aliases)
		if cfg.ReplacementNames == nil {
			cfg.ReplacementNames = map[string]string{}
		}
	}
	if o.Initialisms != nil {
		parsed, err := ParseInitialisms(*o.Initialisms)
		if err != nil {
			return ResolvedFileConfig{}, err
		}
		cfg.Initialisms = parsed
	}
	if o.BuildTags != nil {
		cfg.BuildTags = slices.Clone(*o.BuildTags)
	}
	if o.Templates != nil {
		cfg.TemplateFileNames = slices.Clone(*o.Templates)
	}

	if checkIncompatible && cfg.NoParse && cfg.MustParse {
		return ResolvedFileConfig{}, errors.New("--noparse and --mustparse are incompatible: MustParse requires the Parse method to exist")
	}

	return ResolvedFileConfig{
		Config:       cfg,
		OutputSuffix: outputSuffix,
	}, nil
}

func relativeConfigPath(configDir, filePath string) (string, bool) {
	if configDir == "" || filePath == "" {
		return "", false
	}
	absConfigDir, err := filepath.Abs(configDir)
	if err != nil {
		return "", false
	}
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(absConfigDir, absFile)
	if err != nil {
		return "", false
	}
	relSlash := filepath.ToSlash(rel)
	if relSlash == ".." || strings.HasPrefix(relSlash, "../") {
		return "", false
	}
	return strings.TrimPrefix(relSlash, "./"), true
}

func validatePathPattern(pattern string) error {
	p := normalizeMatchPattern(pattern)
	if p == "" {
		return errors.New("match pattern must not be empty")
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("invalid glob segment %q: %w", seg, err)
		}
	}
	return nil
}

func normalizeMatchPattern(pattern string) string {
	p := filepath.ToSlash(strings.TrimSpace(pattern))
	p = strings.TrimPrefix(p, "./")
	return p
}

// matchConfigPath matches a slash-separated relative path against a pattern that
// supports directory prefixes (e.g., "internal/api"), standard path.Match globs
// (e.g., "example/*.go"), and "**" multi-segment wildcards (e.g., "internal/**/status.go").
func matchConfigPath(pattern, relPath string) (bool, error) {
	p := normalizeMatchPattern(pattern)
	if p == "" {
		return false, errors.New("match pattern must not be empty")
	}
	rel := strings.TrimPrefix(filepath.ToSlash(relPath), "./")

	// Plain directory prefix without glob metacharacters (e.g. "internal/api" or "internal/api/").
	if !strings.ContainsAny(p, "*?[") && !strings.HasSuffix(p, ".go") {
		dirPrefix := strings.TrimSuffix(p, "/")
		return rel == dirPrefix || strings.HasPrefix(rel, dirPrefix+"/"), nil
	}

	patSegs := strings.Split(strings.TrimSuffix(p, "/"), "/")
	pathSegs := strings.Split(rel, "/")
	return matchSegments(patSegs, pathSegs)
}

func matchSegments(patSegs, pathSegs []string) (bool, error) {
	for len(patSegs) > 0 {
		if patSegs[0] == "**" {
			// Collapse consecutive "**" segments.
			for len(patSegs) > 1 && patSegs[1] == "**" {
				patSegs = patSegs[1:]
			}
			if len(patSegs) == 1 {
				return true, nil
			}
			for i := 0; i <= len(pathSegs); i++ {
				ok, err := matchSegments(patSegs[1:], pathSegs[i:])
				if err != nil {
					return false, err
				}
				if ok {
					return true, nil
				}
			}
			return false, nil
		}

		if len(pathSegs) == 0 {
			return false, nil
		}

		ok, err := path.Match(patSegs[0], pathSegs[0])
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		patSegs = patSegs[1:]
		pathSegs = pathSegs[1:]
	}
	return len(pathSegs) == 0, nil
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneSlicePtr[T any](p *[]T) *[]T {
	if p == nil {
		return nil
	}
	cp := slices.Clone(*p)
	return &cp
}

func cloneMapPtr[K comparable, V any](p *map[K]V) *map[K]V {
	if p == nil {
		return nil
	}
	cp := maps.Clone(*p)
	return &cp
}

func derefBool(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}
