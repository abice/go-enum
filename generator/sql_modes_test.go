package generator

import (
	"fmt"
	"go/parser"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A snapshot alone does not catch duplicate method declarations. Compile all
// combinations together in one temporary module, one package per combination.
func TestSQLModeCombinations(t *testing.T) {
	root := t.TempDir()
	write := func(dir, name, data string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600))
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
	for _, marshal := range []bool{false, true} {
		prefix := "nomarshal"
		if marshal {
			prefix = "marshal"
		}
		for mask := range 1 << len(opts) {
			dir := filepath.Join(root, fmt.Sprintf("%s_flags%02d", prefix, mask))
			require.NoError(t, os.Mkdir(dir, 0o700))
			args := []Option{WithNoParse()}
			if marshal {
				args = append(args, WithMarshal())
			}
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
			generated := string(out)
			if !marshal {
				assert.NotContains(t, generated, "MarshalText")
				assert.NotContains(t, generated, "MarshalJSON")
				if mask&(sql|sqlNullStr|sqlNullInt) == 0 {
					assert.NotContains(t, generated, "parseVolume")
					assert.NotContains(t, generated, "ErrInvalidVolume")
					assert.NotContains(t, generated, "func (x *Volume) Scan(")
					assert.NotContains(t, generated, "func (x Volume) Value()")
				}
			}
			write(dir, "probe.go", source)
			write(dir, "probe_enum.go", generated)
			if mask == 0 {
				require.NotContains(t, generated, " Scan(")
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
	if val, err := x.Value(); err != nil || val != "Start" { t.Fatalf("text: %v %v", val, err) }
	if err := x.Scan(int64(8)); err == nil { t.Fatal("integer on string-only enum") }
`
			}
			if mask&(sql|sqlNullStr|sqlNullInt) != 0 { // --sqlint alone applies only to string enums.
				kind := `"Loud"`
				if mask&(sql|sqlNullStr) == 0 {
					kind = "int64(12)"
				}
				check += `
	if val, err := VolumeLoud.Value(); err != nil || val != ` + kind + ` { t.Fatalf("numeric: %v %v", val, err) }
	var v Volume
	if err := v.Scan("Loud"); err != nil || v != VolumeLoud { t.Fatalf("numeric text: %v %v", v, err) }
	if err := v.Scan(int64(11)); err != nil || v != VolumeQuiet { t.Fatalf("numeric int: %v %v", v, err) }
`
				if mask&sqlNullInt != 0 {
					check += `
	if err := v.Scan("12"); err != nil || v != VolumeLoud { t.Fatalf("numeric decimal string: %v %v", v, err) }
`
				} else {
					check += `
	if err := v.Scan("12"); err == nil { t.Fatal("accepted decimal string without sqlnullint") }
`
				}
				check += `
	if err := v.Scan("bogus"); err == nil { t.Fatal("accepted invalid numeric text") }
	if err := v.Scan(true); err == nil { t.Fatal("accepted invalid numeric type") }
`
			}
			if mask&sqlNullInt != 0 {
				check += `
	if val, err := NewNullSignal(SignalStart).Value(); err != nil || val != int64(8) { t.Fatalf("null int: %v %v", val, err) }
	if val, err := NewNullVolume(VolumeLoud).Value(); err != nil || val != int64(12) { t.Fatalf("wrapped: %v %v", val, err) }
	if ns := NewNullSignal(int64(999)); ns.Valid {
		t.Fatalf("unmapped signal ID marked valid: %+v", ns)
	} else if val, err := ns.Value(); err != nil || val != nil {
		t.Fatalf("invalid null signal ID Value() = %v, %v", val, err)
	}
	if ns := NewNullSignal("bogus"); ns.Valid {
		t.Fatalf("invalid signal text marked valid: %+v", ns)
	}
	if nv := NewNullVolume("bogus"); nv.Valid {
		t.Fatalf("invalid volume text marked valid: %+v", nv)
	} else if val, err := nv.Value(); err != nil || val != nil {
		t.Fatalf("invalid null volume Value() = %v, %v", val, err)
	}
	if nv := NewNullVolume(true); nv.Valid {
		t.Fatalf("invalid volume type marked valid: %+v", nv)
	}
`
			}
			if mask&sqlNullStr != 0 {
				suffix := ""
				if mask&sqlNullInt != 0 {
					suffix = "Str"
				}
				check += `
	if val, err := NewNullSignal` + suffix + `(SignalStart).Value(); err != nil || val != "Start" { t.Fatalf("nullable text: %v %v", val, err) }
	if val, err := NewNullVolume` + suffix + `(nil).Value(); err != nil || val != nil { t.Fatalf("null: %v %v", val, err) }
	if ns := NewNullSignal` + suffix + `("bogus"); ns.Valid {
		t.Fatalf("invalid nullable signal text marked valid: %+v", ns)
	} else if val, err := ns.Value(); err != nil || val != nil {
		t.Fatalf("invalid nullable signal Value() = %v, %v", val, err)
	}
	if nv := NewNullVolume` + suffix + `("bogus"); nv.Valid {
		t.Fatalf("invalid nullable volume text marked valid: %+v", nv)
	} else if val, err := nv.Value(); err != nil || val != nil {
		t.Fatalf("invalid nullable volume Value() = %v, %v", val, err)
	}
`
			}
			write(dir, "mode_test.go", check+"}\n")
		}
	}

	vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
	vetCmd.Dir = root
	vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
	vetOutput, err := vetCmd.CombinedOutput()
	require.NoError(t, err, "%s", vetOutput)

	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}

func TestSQLModeSingleStringEnumNoParse(t *testing.T) {
	const source = `package solo

// ENUM(Stop=7, Start)
type Signal string
`
	g := NewGenerator(WithNoParse(), WithSQLDriver(), WithSQLInt())
	f, err := parser.ParseFile(g.fileSet, "signal.go", source, parser.ParseComments)
	require.NoError(t, err)

	out, err := g.Generate(f)
	require.NoError(t, err)
	generated := string(out)

	assert.Equal(t, 1, strings.Count(generated, "func (x *Signal) Scan("))
	assert.Equal(t, 1, strings.Count(generated, "func (x Signal) Value()"))
	assert.NotContains(t, generated, "func ParseSignal(")
	assert.Contains(t, generated, "func parseSignal(")

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module solo\n\ngo 1.26.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "signal.go"), []byte(source), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "signal_enum.go"), out, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "signal_test.go"), []byte(`package solo

import "testing"

func TestSignal(t *testing.T) {
	var s Signal
	if err := s.Scan(int64(8)); err != nil || s != SignalStart {
		t.Fatalf("Scan(8) = %v, %v", s, err)
	}
	if err := s.Scan("Stop"); err != nil || s != SignalStop {
		t.Fatalf("Scan(Stop) = %v, %v", s, err)
	}
	if val, err := s.Value(); err != nil || val != int64(7) {
		t.Fatalf("Value() = %v, %v", val, err)
	}
}
`), 0o600))

	vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
	vetCmd.Dir = dir
	vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
	vetOutput, err := vetCmd.CombinedOutput()
	require.NoError(t, err, "%s", vetOutput)

	testCmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	testCmd.Dir = dir
	testCmd.Env = append(testCmd.Environ(), "GOWORK=off")
	testOutput, err := testCmd.CombinedOutput()
	require.NoError(t, err, "%s", testOutput)
}

func TestSQLIntNumericTemplateContext(t *testing.T) {
	// A custom template can inspect the original flag and the per-enum decision.
	path := filepath.Join(t.TempDir(), "context.tmpl")
	const tmpl = `const {{.enum.Name}}Mode = "{{.sqlint}}/{{.anySQLEnabled}}/{{.generateParse}}/{{.generateError}}"
`
	require.NoError(t, os.WriteFile(path, []byte(tmpl), 0o600))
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

func TestSQLModeComputedTemplateContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sql_mode.tmpl")
	const tmpl = `const {{.enum.Name}}SQL = "{{.anySQLEnabled}}/{{.sqlEnabled}}/{{.sqlScanInt}}/{{.sqlValueAsInt}}/{{.sqlNullEnabled}}/{{.sqlNullValueAsInt}}/{{.sqlNullStrEnabled}}/{{.generateParse}}/{{.generateError}}"
`
	require.NoError(t, os.WriteFile(path, []byte(tmpl), 0o600))

	const source = `package probe

// ENUM(Quiet, Loud)
type Volume int

// ENUM(Stop=7, Start)
type Signal string
`
	tests := []struct {
		name       string
		opts       []Option
		wantVolume string
		wantSignal string
	}{
		{
			name:       "sqlint only",
			opts:       []Option{WithNoParse(), WithSQLInt()},
			wantVolume: "false/false/false/false/false/false/false/false/false",
			wantSignal: "true/true/true/true/false/false/false/true/true",
		},
		{
			name:       "sql and sqlint",
			opts:       []Option{WithNoParse(), WithSQLDriver(), WithSQLInt()},
			wantVolume: "true/true/false/false/false/false/false/true/true",
			wantSignal: "true/true/true/true/false/false/false/true/true",
		},
		{
			name:       "sqlnullint only",
			opts:       []Option{WithNoParse(), WithSQLNullInt()},
			wantVolume: "true/true/true/true/true/true/false/true/true",
			wantSignal: "true/true/true/true/true/true/false/true/true",
		},
		{
			name:       "sqlnullstr only",
			opts:       []Option{WithNoParse(), WithSQLNullStr()},
			wantVolume: "true/true/false/false/true/false/false/true/true",
			wantSignal: "true/true/false/false/true/false/false/true/true",
		},
		{
			name:       "sqlnullint and sqlnullstr",
			opts:       []Option{WithNoParse(), WithSQLNullInt(), WithSQLNullStr()},
			wantVolume: "true/true/true/false/true/true/true/true/true",
			wantSignal: "true/true/true/true/true/true/true/true/true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := append(append([]Option{}, tt.opts...), WithTemplates(path))
			g := NewGenerator(opts...)
			f, err := parser.ParseFile(g.fileSet, "probe.go", source, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)
			generated := string(out)
			assert.Contains(t, generated, `const VolumeSQL = "`+tt.wantVolume+`"`)
			assert.Contains(t, generated, `const SignalSQL = "`+tt.wantSignal+`"`)
		})
	}
}
