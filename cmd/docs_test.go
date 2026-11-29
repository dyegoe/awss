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
	"regexp"
	"strings"
	"testing"
)

// readme returns the text of the repository README.
func readme(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	return string(b)
}

// TestSubcommands_readmeLinks checks README.md links every runnable command to its page of the command
// reference, so a new command cannot ship without a line in the first page's Commands table. Its flags
// and sort fields are on that generated page.
func TestSubcommands_readmeLinks(t *testing.T) {
	resetCLI(t, nil)
	text := readme(t)
	for _, c := range docCommands(rootCmd) {
		if !c.Runnable() {
			continue
		}
		link := "](docs/commands/" + docPage(c) + ")"
		if !strings.Contains(text, link) {
			t.Errorf("README.md has no link %q for %s", link, c.CommandPath())
		}
	}
}

// TestSubcommands_readmeNoPinnedVersion checks the README install steps do not pin a release
// (VERSION=v0.23.0): release-please does not update the README, so a pinned version goes stale with
// the next release. The steps find the latest release instead.
func TestSubcommands_readmeNoPinnedVersion(t *testing.T) {
	pinned := regexp.MustCompile(`VERSION=v?\d+\.\d+`)
	if m := pinned.FindString(readme(t)); m != "" {
		t.Errorf("README.md pins a release with %q; find the latest release instead", m)
	}
}
