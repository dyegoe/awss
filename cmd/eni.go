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
	"net"

	"github.com/dyegoe/awss/common"
	"github.com/dyegoe/awss/search"
	searchENI "github.com/dyegoe/awss/search/eni"

	"github.com/spf13/cobra"
)

const (
	labelEniAll            = "eni.all"
	labelEniSort           = "eni.sort"
	labelEniNoInstanceName = "eni.no-instance-name"
)

// eniFilters represents the filters for the eni command.
//
// The filters are used to filter the results.
// common.StructToFilters is used to convert the struct to a map[string][]string.
// The AWS filter names must be present in the struct tag `filter:"filter-name"`.
type eniFilters struct {
	IDs               []string `filter:"network-interface-id"`
	Tags              []string `filter:"tag"`
	TagsKey           []string `filter:"tag-key"`
	InstanceIDs       []string `filter:"attachment.instance-id"`
	AvailabilityZones []string `filter:"availability-zone"`
	PrivateIPs        []net.IP `filter:"addresses.private-ip-address"`
	PublicIPs         []net.IP `filter:"association.public-ip"`
	OwnerIDs          []string `filter:"owner-id"`
}

var eniF = eniFilters{}

// eniCmd represents the eni command
var eniCmd = &cobra.Command{
	Use:   "eni",
	Short: "Search for ENIs (Elastic Network Interfaces).",
	Long: `
Search for ENIs (Elastic Network Interfaces).
` + filtersHelp("ENIs", eniFilterFlags) + `
You can use multiple values for each filter, separated by comma. Example: --ids eni-1230456078901,eni-1230456078902

You can use multiple filters at the same time: they combine with AND.

Use --all to search for all ENIs without any filter. This flag cannot be combined with other filters.

(You can use the wildcard '*' to search for all values in a filter)

The Owner column names the account of each ENI, which tells the ENIs of other accounts apart in a
shared VPC. The instance names of ENIs owned by another account stay empty: look them up with that
account's profile. --no-instance-name skips the instance name lookup, for faster results.
`,
	Example: `  # The network interfaces of two instances, in two availability zones
  awss eni --instance-ids i-1234567890abcdef0,i-0fedcba0987654321 --availability-zones a,b

  # Which interface has this private IP, in every profile and region?
  awss eni --private-ips 10.20.1.5 --profiles all --regions all

  # Every interface, without the instance name lookup: faster
  awss eni --all --no-instance-name`,
	Args: cobra.NoArgs,
	RunE: eniRunE,
}

func eniRunE(cmd *cobra.Command, _ []string) error {
	return runSearch(cmd, &cmdSpec{
		allLabel:            labelEniAll,
		sortLabel:           labelEniSort,
		noInstanceNameLabel: labelEniNoInstanceName,
		filterFlags:         eniFilterFlags,
	}, eniF.AvailabilityZones, eniF.Tags, eniF)
}

// eniFilterFlags lists all ENI filter flag names for mutual exclusivity with --all.
var eniFilterFlags = []string{
	flagIDs, flagTags, flagTagsKey, "instance-ids",
	flagAvailabilityZones, "private-ips", "public-ips", "owner-ids",
}

// eniEngine is what the eni command runs over every profile and region.
var eniEngine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		r := searchENI.New(profile, region, filters, opts.SortField, opts.NoInstanceName)
		r.AccountNames = opts.AccountNames
		return r
	},
	SortFields:     searchENI.GetSortFields,
	SortFieldNames: searchENI.SortFieldNames,
	AccountNames:   true,
}

// eniSubcommand is the eni command: the engine it runs and how it registers and binds its flags.
var eniSubcommand = &subcommand{
	cmd:       eniCmd,
	engine:    eniEngine,
	initFlags: eniInitFlags,
	initViper: eniInitViper,
}

func eniInitFlags() {
	rootCmd.AddCommand(eniCmd)

	eniCmd.Flags().BoolP(flagAll, "a", false,
		"Search for all ENIs without any filter. Cannot be combined with other filters.")
	eniCmd.Flags().StringSliceVarP(&eniF.IDs, flagIDs, "i", []string{},
		"Filter ENIs by ids. `eni-1230456078901,eni-1230456078902`")
	eniCmd.Flags().StringSliceVarP(&eniF.Tags, flagTags, "t", []string{},
		"Filter ENIs by tags. `'Key=Value1:Value2,Environment=Production'`")
	eniCmd.Flags().StringSliceVarP(&eniF.TagsKey, flagTagsKey, "k", []string{},
		"Filter ENIs by tags key. `Key,Environment`")
	eniCmd.Flags().StringSliceVarP(&eniF.InstanceIDs, "instance-ids", "I", []string{},
		"Filter ENIs by instance IDs. `i-1230456078901,i-1230456078902`")
	eniCmd.Flags().StringSliceVarP(&eniF.AvailabilityZones, flagAvailabilityZones, "z", []string{},
		listHelp("Filter ENIs by availability zones, appended to the current region",
			common.AvailabilityZoneLetters(), "a,b"))
	eniCmd.Flags().IPSliceVarP(&eniF.PrivateIPs, "private-ips", "p", []net.IP{},
		"Filter ENIs by private IPs. `172.16.0.1,172.17.1.254`")
	eniCmd.Flags().IPSliceVarP(&eniF.PublicIPs, "public-ips", "P", []net.IP{},
		"Filter ENIs by public IPs. `52.28.19.20,52.30.31.32`")
	eniCmd.Flags().StringSliceVarP(&eniF.OwnerIDs, "owner-ids", "o", []string{},
		"Filter ENIs by owner account IDs. `123456789012`")
	eniCmd.Flags().String(flagSort, "id", sortHelp(eniEngine, "ENIs", "id"))
	eniCmd.Flags().Bool(flagNoInstanceName, false,
		"Skip the instance name lookup to speed up the ENI search.")
}

func eniInitViper() error {
	return bindFlags(eniCmd, map[string]string{
		labelEniAll:            flagAll,
		labelEniSort:           flagSort,
		labelEniNoInstanceName: flagNoInstanceName,
	})
}
