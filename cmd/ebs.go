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
	"github.com/dyegoe/awss/common"
	"github.com/dyegoe/awss/search"
	searchEBS "github.com/dyegoe/awss/search/ebs"

	"github.com/spf13/cobra"
)

const (
	labelEbsAll            = "ebs.all"
	labelEbsSort           = "ebs.sort"
	labelEbsNoInstanceName = "ebs.no-instance-name"
)

// ebsFilters represents the filters for the ebs command.
//
// The filters are used to filter the results.
// common.StructToFilters is used to convert the struct to a map[string][]string.
// The AWS filter names must be present in the struct tag `filter:"filter-name"`.
type ebsFilters struct {
	IDs               []string `filter:"volume-id"`
	Tags              []string `filter:"tag"`
	TagsKey           []string `filter:"tag-key"`
	AvailabilityZones []string `filter:"availability-zone"`
	Statuses          []string `filter:"status"`
	VolumeTypes       []string `filter:"volume-type"`
	InstanceIDs       []string `filter:"attachment.instance-id"`
	Encrypted         []string `filter:"encrypted"`
}

var ebsF = ebsFilters{}

// ebsCmd represents the ebs command.
var ebsCmd = &cobra.Command{
	Use:   "ebs",
	Short: "Search for EBS volumes.",
	Long: `
Search for EBS volumes.
` + filtersHelp("EBS volumes", ebsFilterFlags) + `
You can use multiple values for each filter, separated by comma.
Example: --ids vol-1230456078901,vol-1230456078902

You can use multiple filters at the same time: they combine with AND.

Use --all to search for all EBS volumes without any filter.
This flag cannot be combined with other filters.

(You can use the wildcard '*' to search for all values in a filter)

--no-instance-name skips the lookup of the attached instances' names, for faster results.
`,
	Example: `  # The volumes attached to an instance
  awss ebs --instance-ids i-1234567890abcdef0

  # Available (unattached) and in-use volumes in two availability zones
  awss ebs --statuses available,in-use --availability-zones a,b

  # Unattached volumes in every profile and region: candidates to delete
  awss ebs --statuses available --profiles all --regions all`,
	Args: cobra.NoArgs,
	RunE: ebsRunE,
}

// ebsFilterFlags lists all EBS filter flag names for mutual exclusivity with --all.
var ebsFilterFlags = []string{
	flagIDs, flagTags, flagTagsKey, flagAvailabilityZones,
	"statuses", "volume-types", "instance-ids", "encrypted",
}

func ebsRunE(cmd *cobra.Command, _ []string) error {
	return runSearch(cmd, &cmdSpec{
		allLabel:            labelEbsAll,
		sortLabel:           labelEbsSort,
		noInstanceNameLabel: labelEbsNoInstanceName,
		filterFlags:         ebsFilterFlags,
	}, ebsF.AvailabilityZones, ebsF.Tags, ebsF)
}

// ebsEngine is what the ebs command runs over every profile and region.
var ebsEngine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		return searchEBS.New(profile, region, filters, opts.SortField, opts.NoInstanceName)
	},
	SortFields:     searchEBS.GetSortFields,
	SortFieldNames: searchEBS.SortFieldNames,
}

// ebsSubcommand is the ebs command: the engine it runs, the values of its fixed-list flags, and how
// it registers and binds its flags.
var ebsSubcommand = &subcommand{
	cmd:       ebsCmd,
	engine:    ebsEngine,
	lists:     flagValues{flagStatuses: volumeStateNames, "volume-types": volumeTypeNames, "encrypted": trueFalse},
	initFlags: ebsInitFlags,
	initViper: ebsInitViper,
}

func ebsInitFlags() {
	rootCmd.AddCommand(ebsCmd)

	ebsCmd.Flags().BoolP(flagAll, "a", false,
		"Search for all EBS volumes without any filter. Cannot be combined with other filters.")
	ebsCmd.Flags().StringSliceVarP(&ebsF.IDs, flagIDs, "i", []string{},
		"Filter EBS volumes by IDs. `vol-1230456078901,vol-1230456078902`")
	ebsCmd.Flags().StringSliceVarP(&ebsF.Tags, flagTags, "t", []string{},
		"Filter EBS volumes by tags. `'Key=Value1:Value2,Environment=Production'`")
	ebsCmd.Flags().StringSliceVarP(&ebsF.TagsKey, flagTagsKey, "k", []string{},
		"Filter EBS volumes by tags key. `Key,Environment`")
	ebsCmd.Flags().StringSliceVarP(&ebsF.AvailabilityZones, flagAvailabilityZones, "z", []string{},
		listHelp("Filter EBS volumes by availability zones, appended to the current region",
			common.AvailabilityZoneLetters(), "a,b"))
	ebsCmd.Flags().StringSliceVarP(&ebsF.Statuses, "statuses", "s", []string{},
		listHelp("Filter EBS volumes by status", volumeStateNames(), "available,in-use"))
	ebsCmd.Flags().StringSliceVarP(&ebsF.VolumeTypes, "volume-types", "T", []string{},
		listHelp("Filter EBS volumes by volume type", volumeTypeNames(), "gp3,io2"))
	ebsCmd.Flags().StringSliceVarP(&ebsF.InstanceIDs, "instance-ids", "I", []string{},
		"Filter EBS volumes by attached instance IDs. `i-1230456078901,i-1230456078902`")
	ebsCmd.Flags().StringSliceVarP(&ebsF.Encrypted, "encrypted", "e", []string{},
		listHelp("Filter EBS volumes by encryption", trueFalse(), "true"))
	ebsCmd.Flags().String(flagSort, "id", sortHelp(ebsEngine, "EBS volumes", "id"))
	ebsCmd.Flags().Bool(flagNoInstanceName, false,
		"Skip the instance name lookup to speed up the EBS volume search.")
}

func ebsInitViper() error {
	return bindFlags(ebsCmd, map[string]string{
		labelEbsAll:            flagAll,
		labelEbsSort:           flagSort,
		labelEbsNoInstanceName: flagNoInstanceName,
	})
}
