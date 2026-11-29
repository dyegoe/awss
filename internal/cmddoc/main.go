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

// Command cmddoc writes the command reference of awss under docs/commands: one Markdown page per
// command, the index and the page of the global flags (cmd.WriteDocs).
//
// `go generate ./cmd` runs it, after internal/fielddoc, whose field docs the pages show. A test of
// package cmd fails when the pages differ from what it would write now.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dyegoe/awss/cmd"
)

func main() {
	os.Exit(cli(os.Args[1:], os.Stderr))
}

// cli runs cmddoc with the arguments args and returns the exit code; errors go to stderr.
func cli(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("cmddoc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "../docs/commands", "the folder to write the pages into")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := run(*out); err != nil {
		_, _ = fmt.Fprintln(stderr, "cmddoc:", err)
		return 1
	}
	return 0
}

// run writes the command reference into the folder out.
func run(out string) error {
	if err := cmd.WriteDocs(out); err != nil {
		return fmt.Errorf("writing the command reference: %w", err)
	}
	return nil
}
