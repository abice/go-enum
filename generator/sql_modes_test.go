package generator

import (
	"fmt"
	"go/parser"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// A snapshot alone does not catch duplicate method declarations. Compile all
// combinations together in one temporary module, one package per combination.
func TestSQLModeCombinations(t *testing.T) {
	root := t.TempDir()
	write := func(dir, name, data string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0600))
	}
	write(root, "go.mod", "module modes\n\ngo 1.26.0\n")
	const (
		sql = 1 << iota
		sqlInt
		sqlNullStr
		sqlNullInt
	)
	opts := []Option{WithSQLDriver(), WithSQLInt(), WithSQLNullStr(), WithSQLNullInt()}
	const source = `package probe

// ENUM(Stop=7, Start)
type Signal string

// ENUM(Quiet=11, Loud)
type Volume int
`
	for mask := range 1 << len(opts) {
		dir := filepath.Join(root, fmt.Sprintf("flags%02d", mask))
		require.NoError(t, os.Mkdir(dir, 0700))
		args := []Option{WithNoParse(), WithMarshal()}
		for i, opt := range opts {
			if mask&(1<<i) != 0 {
				args = append(args, opt)
			}
		}
		g := NewGenerator(args...)
		f, err := parser.ParseFile(g.fileSet, "probe.go", source, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		write(dir, "probe.go", source)
		write(dir, "probe_enum.go", string(out))
		if mask == 0 {
			require.NotContains(t, string(out), " Scan(")
			continue
		}
		check := `package probe
import "testing"

func TestRoundTrip(t *testing.T) {
    var x Signal
    if err := x.Scan("Start"); err != nil || x != SignalStart { t.Fatalf("text: %s %v", x, err) }
`
		if mask&(sqlInt|sqlNullInt) != 0 { // --sqlint or --sqlnullint: integer SQL mapping
			check += `
    if err := x.Scan(int64(8)); err != nil || x != SignalStart { t.Fatalf("int: %s %v", x, err) }
    if val, err := x.Value(); err != nil || val != int64(8) { t.Fatalf("ID: %v %v", val, err) }
    if err := x.Scan(8.5); err == nil { t.Fatal("accepted fractional ID") }
`
		} else {
			check += `
    if val, err := x.Value(); err != nil || val != "Start" { t.Fatalf("text: %v %v",val, err) }
    if err := x.Scan(int64(8)); err == nil { t.Fatal("integer on string-only enum") }
`
		}
		if mask&(sql|sqlNullStr|sqlNullInt) != 0 { // --sqlint alone applies only to string enums.
			kind := `"Loud"`
			if mask&(sql|sqlNullStr) == 0 {
				kind = "int64(12)"
			}
			check += `
    if val, err := VolumeLoud.Value(); err != nil || val != ` + kind + ` { t.Fatalf("numeric: %v %v",val, err) }
`
		}
		if mask&sqlNullInt != 0 {
			check += `
    if val, err := NewNullSignal(SignalStart).Value(); err != nil || val != int64(8) { t.Fatalf("null int: %v %v",val, err) }
    if val, err := NewNullVolume(VolumeLoud).Value(); err != nil || val != int64(12) { t.Fatalf("wrapped: %v %v",val, err) }
`
		}
		if mask&sqlNullStr != 0 {
			suffix := ""
			if mask&sqlNullInt != 0 {
				suffix = "Str"
			}
			check += `
    if val, err := NewNullSignal` + suffix + `(SignalStart).Value(); err != nil || val != "Start" { t.Fatalf("nullable text: %v %v",val, err) }
    if val, err := NewNullVolume` + suffix + `(nil).Value(); err != nil || val != nil { t.Fatalf("null: %v %v",val, err) }
`
		}
		write(dir, "mode_test.go", check+"}\n")
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}

func TestSQLIntNumericTemplateContext(t *testing.T) {
	// A custom template can inspect the original flag and the per-enum decision.
	path := filepath.Join(t.TempDir(), "context.tmpl")
	const tmpl = `const {{.enum.Name}}Mode = "{{.sqlint}}/{{.anySQLEnabled}}/{{.generateParse}}/{{.generateError}}"
`
	require.NoError(t, os.WriteFile(path, []byte(tmpl), 0600))
	const source = "package probe\n\n// ENUM(Quiet, Loud)\ntype Volume int\n"
	g := NewGenerator(WithNoParse(), WithSQLInt(), WithTemplates(path))
	f, err := parser.ParseFile(g.fileSet, "volume.go", source, parser.ParseComments)
	require.NoError(t, err)
	out, err := g.Generate(f)
	require.NoError(t, err)
	require.Contains(t, string(out), `const VolumeMode = "true/false/false/false"`)
	require.Contains(t, string(out), "func (x Volume) IsValid()")
	for _, unwanted := range []string{"parseVolume", "_VolumeValue", "ErrInvalidVolume", "errVolumeNilPtr", " Scan(", " Value(", "database/sql/driver"} {
		require.NotContains(t, string(out), unwanted)
	}
}
