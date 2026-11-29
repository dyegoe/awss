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

// Package cmd enables the CLI commands and flags.
//
// It is based on Cobra and Viper.
package cmd

import (
	"fmt"
	"strings"

	"github.com/dyegoe/awss/common"
	"github.com/dyegoe/awss/search"
	searchOrg "github.com/dyegoe/awss/search/org"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	labelOrgSort = "org.sort"

	flagStatuses = "statuses"
)

// orgFilters represents the filters for the org command. ListAccounts has no server-side filter,
// so search/org matches them client-side.
type orgFilters struct {
	Statuses []string `filter:"status"`
}

var orgF = orgFilters{}

// orgFilterFlags lists the org filter flag names.
var orgFilterFlags = []string{flagStatuses}

// orgCmd represents the org command.
var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "List the accounts of the AWS Organization.",
	Long: `
List the accounts of the AWS Organization: ID, name, email, status and joined date.

Run it with one profile allowed to call organizations:ListAccounts: the management account or a
delegated administrator. A profile without that permission gets an AccessDenied error, never an
empty list.

Organizations is a global service and one call lists the whole organization, so org takes
exactly one profile (--profiles, or the default resolution) and ignores --regions.

Filter by status with --statuses.

Account tags need one API call per account, so they are fetched only with --show-tags or
--show-tags-keys.

--statuses takes any case (PENDING_CLOSURE works too), and awss matches it after the listing:
ListAccounts has no filter. Several profiles, or --profiles all with more than one, is an error
before any call. The result set shows the region global.

A profile without the permission prints the AccessDeniedException (or
AWSOrganizationsNotInUseException) in its result set. There is no batch call for tags: AWS allows
10 ListTagsForResource calls per second per account and 12 for the whole organization, shared with
every other caller, so awss paces them at 5 per second (about 30 seconds for 150 accounts) and
retries a throttled call up to 10 times. An account whose tags still cannot be read shows its
error and no tags.
`,
	Example: `  # Every account of the organization
  awss org --profiles org-management

  # The accounts being closed or suspended
  awss org --profiles org-management --statuses suspended,pending-closure

  # Every account, with its Owner and CostCenter tags
  awss org --profiles org-management --show-tags-keys Owner,CostCenter`,
	Args: cobra.NoArgs,
	RunE: orgRunE,
}

func orgRunE(cmd *cobra.Command, _ []string) error {
	// Every profile would list the same organization: refuse several before any call.
	if profiles := viper.GetStringSlice(labelProfiles); len(profiles) != 1 {
		return fmt.Errorf("org lists one organization: pass one profile with --profiles, not %d (%s)",
			len(profiles), strings.Join(profiles, ","))
	}
	if err := searchOrg.CheckStatuses(orgF.Statuses); err != nil {
		return err
	}
	viper.Set(labelRegions, []string{searchOrg.Region})

	return runSearch(cmd, &cmdSpec{
		sortLabel: labelOrgSort, filterFlags: orgFilterFlags, optionalFilters: true,
	}, nil, nil, orgF)
}

// orgEngine is what the org command runs over every profile and region.
var orgEngine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		return searchOrg.New(profile, region, filters, opts.SortField, opts.ShowTags)
	},
	SortFields:     searchOrg.GetSortFields,
	SortFieldNames: searchOrg.SortFieldNames,
}

// orgSubcommand is the org command: the engine it runs, the values of its fixed-list flags, and how
// it registers and binds its flags.
//
// org lists one organization: the command passes one profile and the region searchOrg.Region.
var orgSubcommand = &subcommand{
	cmd:       orgCmd,
	engine:    orgEngine,
	lists:     flagValues{flagStatuses: searchOrg.StatusNames},
	initFlags: orgInitFlags,
	initViper: orgInitViper,
}

func orgInitFlags() {
	rootCmd.AddCommand(orgCmd)

	orgCmd.Flags().StringSliceVarP(&orgF.Statuses, flagStatuses, "s", []string{},
		listHelp("Keep the accounts with these statuses", searchOrg.StatusNames(), "active,suspended"))
	orgCmd.Flags().String(flagSort, "name", sortHelp(orgEngine, "accounts", "name"))
}

func orgInitViper() error {
	return bindFlags(orgCmd, map[string]string{labelOrgSort: flagSort})
}
