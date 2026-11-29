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
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// minExamples is how many worked examples every runnable command shows in --help.
const minExamples = 2

// exampleCommands returns the commands of an Example text, one per example: the comment lines are
// left out, and a command continued with a trailing backslash is joined into one line.
func exampleCommands(t *testing.T, example string) []string {
	t.Helper()
	var cmds []string
	var cur strings.Builder
	for _, line := range strings.Split(example, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cont := strings.HasSuffix(line, `\`)
		cur.WriteString(strings.TrimSpace(strings.TrimSuffix(line, `\`)))
		if cont {
			cur.WriteString(" ")
			continue
		}
		cmds = append(cmds, cur.String())
		cur.Reset()
	}
	if cur.Len() > 0 {
		t.Errorf("example ends with a continued line: %q", cur.String())
	}
	return cmds
}

// shellWords splits a command line as a shell would for the examples: single and double quotes group
// words, and a pipe or a redirection ends the awss command.
func shellWords(line string) []string {
	var words []string
	var cur strings.Builder
	inWord := false
	var quote rune
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		case (r == '|' || r == '>') && !inWord:
			return words
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words
}

// isCommandOf reports whether the example line runs the command c.
func isCommandOf(line string, c *cobra.Command) bool {
	path := c.CommandPath()
	return line == path || strings.HasPrefix(line, path+" ")
}

// TestSubcommands_examples checks every runnable command shows at least minExamples worked examples
// of itself in its Example field, each after a comment.
func TestSubcommands_examples(t *testing.T) {
	resetCLI(t, nil)
	for _, c := range documentedCommands(rootCmd) {
		if !c.Runnable() {
			continue
		}
		got := 0
		for _, line := range exampleCommands(t, c.Example) {
			if isCommandOf(line, c) {
				got++
			}
		}
		if got < minExamples {
			t.Errorf("%s has %d examples of itself in Example, want at least %d", c.CommandPath(), got, minExamples)
		}
		for _, block := range strings.Split(c.Example, "\n\n") {
			if !strings.HasPrefix(strings.TrimSpace(block), "#") {
				t.Errorf("%s: an example has no comment before it: %q", c.CommandPath(), block)
			}
		}
	}
}

// TestSubcommands_examplesNotInLong checks no command keeps a worked example in its long description:
// the examples live in the Example field only, the one place the docs generator reads.
func TestSubcommands_examplesNotInLong(t *testing.T) {
	resetCLI(t, nil)
	indented := regexp.MustCompile(`(?m)^[ \t]+awss `)
	for _, c := range append(documentedCommands(rootCmd), rootCmd) {
		if m := indented.FindString(c.Long); m != "" {
			t.Errorf("%s has an indented awss command in Long; move it to Example", c.CommandPath())
		}
	}
}

// TestSubcommands_examplesParse checks the flags of every example exist on the command it runs, so an
// example cannot name a renamed or removed flag.
func TestSubcommands_examplesParse(t *testing.T) {
	resetCLI(t, nil)
	for _, c := range documentedCommands(rootCmd) {
		for _, line := range exampleCommands(t, c.Example) {
			words := shellWords(line)
			if len(words) == 0 || words[0] != "awss" {
				t.Errorf("%s: example %q does not start with awss", c.CommandPath(), line)
				continue
			}
			target, rest, err := rootCmd.Find(words[1:])
			if err != nil || target == rootCmd {
				t.Errorf("%s: example %q runs no command: %v", c.CommandPath(), line, err)
				continue
			}
			if err := target.ParseFlags(rest); err != nil {
				t.Errorf("%s: example %q: %v", c.CommandPath(), line, err)
			}
		}
	}
}

// TestSubcommands_shellWords checks the example splitter groups quoted words and stops at a pipe or redirection.
func TestSubcommands_shellWords(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "plain", line: "awss ec2 --all", want: []string{"awss", "ec2", "--all"}},
		{
			name: "single quotes", line: "awss s3 --names 'prod-*,*-logs'",
			want: []string{"awss", "s3", "--names", "prod-*,*-logs"},
		},
		{name: "double quotes", line: `awss ec2 --tags "Env=a b"`, want: []string{"awss", "ec2", "--tags", "Env=a b"}},
		{name: "pipe", line: "awss rds --all | jq '.data'", want: []string{"awss", "rds", "--all"}},
		{name: "redirection", line: "awss ec2 --all > out.json", want: []string{"awss", "ec2", "--all"}},
		{
			name: "pipe inside quotes", line: "awss s3 --names 'logs|backup' --regex",
			want: []string{"awss", "s3", "--names", "logs|backup", "--regex"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shellWords(tt.line); !slices.Equal(got, tt.want) {
				t.Errorf("shellWords(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

// TestSubcommands_exampleCommands checks the example comments are left out and continued lines are joined.
func TestSubcommands_exampleCommands(t *testing.T) {
	example := "  # A comment\n  awss tgw routes --cidrs 10.0.0.1 \\\n    --match longest\n\n" +
		"  # Another\n  awss tgw routes"
	got := exampleCommands(t, example)
	want := []string{"awss tgw routes --cidrs 10.0.0.1 --match longest", "awss tgw routes"}
	if !slices.Equal(got, want) {
		t.Errorf("exampleCommands(%q) = %q, want %q", example, got, want)
	}
}
