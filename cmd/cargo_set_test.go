package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetCratesIOReplaceWithLeavesOtherSources(t *testing.T) {
	in := `[source.crates-io]
replace-with = "vendored-sources"

[source."git+https://example.com/dep.git"]
git = "https://example.com/dep.git"
replace-with = "vendored-sources"

[source.vendored-sources]
directory = "vendor"
`
	got := setCratesIOReplaceWith(in)

	if !strings.HasPrefix(got, "[source.crates-io]\nreplace-with = \"mirava\"\n") {
		t.Fatalf("crates-io not pointed at mirava:\n%s", got)
	}
	if n := strings.Count(got, `replace-with = "vendored-sources"`); n != 1 {
		t.Fatalf("the git source's replace-with was changed (%d left):\n%s", n, got)
	}
}

func TestSetCratesIOReplaceWithAddsKeyToExistingSection(t *testing.T) {
	got := setCratesIOReplaceWith("[source.crates-io]\n\n[net]\nretry = 3\n")
	want := "[source.crates-io]\nreplace-with = \"mirava\"\n\n[net]\nretry = 3\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestSetCratesIOReplaceWithNewSection(t *testing.T) {
	if got, want := setCratesIOReplaceWith(""), "[source.crates-io]\nreplace-with = \"mirava\"\n"; got != want {
		t.Fatalf("empty config: got %q, want %q", got, want)
	}
	got := setCratesIOReplaceWith("[net]\nretry = 3")
	want := "[net]\nretry = 3\n\n[source.crates-io]\nreplace-with = \"mirava\"\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetCargoMirrorKeepsOtherSourcesAndRoundTrips(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgPath := filepath.Join(home, ".cargo", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := "[source.\"git+https://example.com/dep.git\"]\ngit = \"https://example.com/dep.git\"\nreplace-with = \"vendored-sources\"\n"
	if err := os.WriteFile(cfgPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := setCargoMirror("https://mirror.example/crates/"); err != nil {
		t.Fatal(err)
	}
	if err := setCargoMirror("https://other.example/crates"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg := string(data)
	for _, want := range []string{
		`replace-with = "vendored-sources"`,
		"[source.crates-io]\nreplace-with = \"mirava\"",
		`registry = "sparse+https://other.example/crates"`,
	} {
		if !strings.Contains(cfg, want) {
			t.Fatalf("config lacks %q:\n%s", want, cfg)
		}
	}
	if strings.Count(cfg, "[source.mirava]") != 1 || strings.Count(cfg, "[source.crates-io]") != 1 {
		t.Fatalf("sections duplicated:\n%s", cfg)
	}
}

func TestSetCargoMirrorDoesNotOverwriteUnreadableConfig(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read the file anyway")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgPath := filepath.Join(home, ".cargo", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("[net]\nretry = 3\n"), 0o200); err != nil {
		t.Fatal(err)
	}
	if err := setCargoMirror("https://mirror.example/crates"); err == nil {
		t.Fatal("expected an error for an unreadable config")
	}
	if err := os.Chmod(cfgPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(cfgPath); string(data) != "[net]\nretry = 3\n" {
		t.Fatalf("config was overwritten: %q", data)
	}
}
