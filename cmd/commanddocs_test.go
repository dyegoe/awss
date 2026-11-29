/*
Copyright © 2022 Dyego Alexandre Eugenio github@dyego.com.br

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// docsDir is the folder of the command reference, from the cmd package.
const docsDir = "../docs/commands"

// TestWriteDocs_repository checks docs/commands holds exactly the pages the generator writes now:
// none missing, none stale, none left from a removed command.
func TestWriteDocs_repository(t *testing.T) {
	resetCLI(t, nil)
	want := commandDocs()
	files, err := filepath.Glob(filepath.Join(docsDir, "*.md"))
	if err != nil {
		t.Fatalf("listing %s: %v", docsDir, err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		text, ok := want[name]
		switch {
		case !ok:
			t.Errorf("%s is no command's page; run go generate ./cmd", path)
		case string(got) != text:
			t.Errorf("%s is stale; run go generate ./cmd", path)
		}
		delete(want, name)
	}
	for name := range want {
		t.Errorf("%s/%s is missing; run go generate ./cmd", docsDir, name)
	}
}

// TestWriteDocs checks WriteDocs writes every page into a new folder and removes a stale page.
func TestWriteDocs(t *testing.T) {
	resetCLI(t, nil)
	dir := filepath.Join(t.TempDir(), "commands")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("creating %s: %v", dir, err)
	}
	stale := filepath.Join(dir, "gone.md")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatalf("writing %s: %v", stale, err)
	}
	if err := WriteDocs(dir); err != nil {
		t.Fatalf("WriteDocs(%s) error = %v", dir, err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatalf("listing %s: %v", dir, err)
	}
	if got, want := len(files), len(commandDocs()); got != want {
		t.Errorf("WriteDocs(%s) wrote %d pages, want %d", dir, got, want)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("WriteDocs(%s) kept %s, want it removed", dir, stale)
	}
}

// TestWriteDocs_badFolder checks WriteDocs reports a folder it cannot create.
func TestWriteDocs_badFolder(t *testing.T) {
	resetCLI(t, nil)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}
	if err := WriteDocs(filepath.Join(file, "commands")); err == nil {
		t.Errorf("WriteDocs(under a file) error = nil, want an error")
	}
}

// TestCommandDocs checks every command has a page with its sections: examples for a runnable
// command, a Commands list for a group, Fields for a command with an engine, and links that point
// to pages that exist.
func TestCommandDocs(t *testing.T) {
	resetCLI(t, nil)
	pages := commandDocs()
	for _, c := range docCommands(rootCmd) {
		page, ok := pages[docPage(c)]
		if !ok {
			t.Errorf("commandDocs() has no page for %s", c.CommandPath())
			continue
		}
		checkSection(t, c, page, "# "+c.CommandPath()+"\n", true)
		checkSection(t, c, page, "## Examples", c.Runnable())
		checkSection(t, c, page, "## Commands", !c.Runnable())
		checkSection(t, c, page, "## Fields", engineOf(c) != nil)
	}
	for name, page := range pages {
		for _, link := range docLinks(page) {
			if _, ok := pages[link]; !ok {
				t.Errorf("%s links to %s, which commandDocs() does not write", name, link)
			}
		}
	}
}

// checkSection fails the test when the page of c has the heading and want is false, or lacks it
// and want is true.
func checkSection(t *testing.T, c interface{ CommandPath() string }, page, heading string, want bool) {
	t.Helper()
	if got := strings.Contains(page, heading); got != want {
		t.Errorf("page of %s has %q = %v, want %v", c.CommandPath(), heading, got, want)
	}
}

// docLinks returns the targets of the relative Markdown links of page: "](tgw.md)" gives tgw.md.
func docLinks(page string) []string {
	var links []string
	for _, part := range strings.Split(page, "](")[1:] {
		target, _, _ := strings.Cut(part, ")")
		links = append(links, target)
	}
	return links
}

// TestMarkdownBlocks checks prose stays paragraphs, escaped, with the flag names in code font, and
// indented lines become text blocks without their common indentation.
func TestMarkdownBlocks(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "prose", text: "\nOne line\nand more.\n\nSecond.\n", want: "One line\nand more.\n\nSecond.\n"},
		{
			name: "indented block after prose",
			text: "Filters:\n  --a   one\n        more\nAfter.",
			want: "Filters:\n\n```text\n--a   one\n      more\n```\n\nAfter.\n",
		},
		{name: "glob and placeholder", text: "Use 'prod-*' or <ID>.", want: "Use 'prod-\\*' or \\<ID\\>.\n"},
		{name: "empty", text: "\n", want: ""},
		{name: "flag", text: "Use --all here.", want: "Use `--all` here.\n"},
		{name: "flag in parentheses", text: "(see --sort)", want: "(see `--sort`)\n"},
		{name: "not a flag", text: "a--b", want: "a--b\n"},
		{name: "specials", text: "a_b [c] `d` \\", want: "a\\_b \\[c\\] \\`d\\` \\\\\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := markdownBlocks(tt.text); got != tt.want {
				t.Errorf("markdownBlocks(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

// TestTableCell checks a cell is one line with its pipes escaped.
func TestTableCell(t *testing.T) {
	if got, want := tableCell("a |\n  b"), `a \| b`; got != want {
		t.Errorf("tableCell(%q) = %q, want %q", "a |\n  b", got, want)
	}
}

// TestDedent checks the indentation of the first non-blank line is removed from every line.
func TestDedent(t *testing.T) {
	text := "\n  # a\n  b \\\n    c\n"
	if got, want := dedent(text), "# a\nb \\\n  c"; got != want {
		t.Errorf("dedent(%q) = %q, want %q", text, got, want)
	}
}

// TestFlagDoc checks the value placeholder and the default of a flag, as --help prints them.
func TestFlagDoc(t *testing.T) {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("sort", "name", "Sort by these. `id`")
	fs.String("plain", "x", "A string.")
	fs.Int("count", 3, "How many.")
	fs.Bool("all", false, "Everything.")
	fs.StringSlice("ids", nil, "These IDs. `i-1`")
	tests := []struct {
		flag      string
		wantValue string
		wantUsage string
	}{
		{flag: "sort", wantValue: "id", wantUsage: `Sort by these. (default "name")`},
		{flag: "plain", wantValue: "string", wantUsage: `A string. (default "x")`},
		{flag: "count", wantValue: "int", wantUsage: "How many. (default 3)"},
		{flag: "all", wantValue: "", wantUsage: "Everything."},
		{flag: "ids", wantValue: "i-1", wantUsage: "These IDs."},
	}
	for _, tt := range tests {
		t.Run(tt.flag, func(t *testing.T) {
			value, usage := flagDoc(fs.Lookup(tt.flag))
			if value != tt.wantValue || usage != tt.wantUsage {
				t.Errorf("flagDoc(%s) = %q, %q, want %q, %q", tt.flag, value, usage, tt.wantValue, tt.wantUsage)
			}
		})
	}
}

// TestCommandFlags checks a command page lists its own flags and none of the global ones.
func TestCommandFlags(t *testing.T) {
	resetCLI(t, nil)
	var got []string
	commandFlags(tgwRoutesCmd).VisitAll(func(f *pflag.Flag) { got = append(got, f.Name) })
	for _, name := range []string{"cidrs", "sort"} {
		if !slices.Contains(got, name) {
			t.Errorf("commandFlags(tgw routes) = %v, want it to have %s", got, name)
		}
	}
	for _, name := range []string{"profiles", "output", "help"} {
		if slices.Contains(got, name) {
			t.Errorf("commandFlags(tgw routes) = %v, want no %s", got, name)
		}
	}
}
