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
	searchEC2 "github.com/dyegoe/awss/search/ec2"

	"github.com/spf13/cobra"
)

const (
	labelEc2All  = "ec2.all"
	labelEc2Sort = "ec2.sort"
)

// ec2Filters represents the filters for the ec2 command.
//
// The filters are used to filter the results.
// common.StructToFilters is used to convert the struct to a map[string][]string.
// The AWS filter names must be present in the struct tag `filter:"filter-name"`.
type ec2Filters struct {
	IDs               []string `filter:"instance-id"`
	Names             []string `filter:"tag:Name"`
	Tags              []string `filter:"tag"`
	TagsKey           []string `filter:"tag-key"`
	InstanceTypes     []string `filter:"instance-type"`
	InstanceStates    []string `filter:"instance-state-name"`
	AvailabilityZones []string `filter:"availability-zone"`
	PrivateIPs        []net.IP `filter:"network-interface.addresses.private-ip-address"`
	PublicIPs         []net.IP `filter:"network-interface.addresses.association.public-ip"`
	VolumeIDs         []string `filter:"block-device-mapping.volume-id"`

	// CIDRs is a pseudo-filter: search/ec2 resolves it per region into the subnets that
	// overlap the ranges, then keeps the instances with a private IP inside them.
	CIDRs []string `filter:"cidr"`
}

var ec2F = ec2Filters{}

// ec2Cmd represents the ec2 command
var ec2Cmd = &cobra.Command{
	Use:   "ec2",
	Short: "Search for EC2 instances.",
	Long: `
Search for EC2 instances.
` + filtersHelp("EC2 instances", ec2FilterFlags) + `
You can use multiple values for each filter, separated by comma. Example: --names 'Name1,Name2'

--cidrs finds the instances that have a private IP inside an IPv4 range, on any of their network
interfaces (primary or secondary). The range can be a subnet, a VPC CIDR block (primary or
secondary) or any other range, larger or smaller than a subnet. Example: --cidrs 100.64.0.0/16

You can use multiple filters at the same time: they combine with AND.

Use --all to search for all EC2 instances without any filter. This flag cannot be combined with other filters.

(You can use the wildcard '*' to search for all values in a filter, except --cidrs)

--cidrs also counts the secondary IPs of an interface; it takes no wildcard and no IPv6. In a VPC
with the CIDR blocks 10.121.224.0/20 and 100.64.0.0/16, --cidrs 100.64.0.0/16 returns only the
instances with an interface in the 100.64.0.0/16 subnets, not every instance of the VPC. The
Private IP column still shows the primary interface's address; the ENIs column lists every one.
Per profile and region, awss lists the subnets that overlap the range, searches the instances
with an interface in them (in their VPCs instead when more than 200 subnets overlap), then keeps
the instances with a private IP inside the range. If no subnet overlaps, the region reports an
error and returns no instance.

The output also lists the EBS volumes attached to each instance. EC2 has no creation time, so the
JSON created is an estimate: the attach time of the primary network interface, attached at launch
and never detached, else the attach time of the root volume, which changes if the root volume is
replaced. launched is the last start: it changes on every stop and start.
`,
	Example: `  # Every instance of two profiles in three regions
  awss ec2 --all --profiles default,dev --regions eu-central-1,us-east-1,sa-east-1

  # The running web servers of production, with their Name and Environment tags
  awss ec2 --names 'web-*' --tags Environment=prod --instance-states running \
    --show-tags-keys Name,Environment

  # Several values per filter and several filters: values are alternatives, filters combine with AND
  awss ec2 --names '*' --tags 'Key=Value1:Value2,Environment=Production' \
    --instance-types t2.micro,t2.small --availability-zones a,b --instance-states running,stopped

  # The instance an EBS volume is attached to
  awss ec2 --volume-ids vol-1234567890abcdef0

  # The running instances with a private IP in a range: a subnet, a VPC CIDR block or any range
  awss ec2 --cidrs 100.64.0.0/16 --instance-states running

  # Every instance of every profile and region as JSON, with the run stats on stderr
  awss ec2 --all --profiles all --regions all --output json --stats > instances.json`,
	Args: cobra.NoArgs,
	RunE: ec2RunE,
}

// ec2FilterFlags lists all EC2 filter flag names for mutual exclusivity with --all.
var ec2FilterFlags = []string{
	flagIDs, flagNames, flagTags, flagTagsKey, "instance-types",
	flagAvailabilityZones, "instance-states", "private-ips", "public-ips", "volume-ids", flagCIDRs,
}

func ec2RunE(cmd *cobra.Command, _ []string) error {
	if _, err := common.ParseIPv4CIDRs(ec2F.CIDRs); err != nil {
		return err
	}
	return runSearch(cmd, &cmdSpec{
		allLabel:    labelEc2All,
		sortLabel:   labelEc2Sort,
		filterFlags: ec2FilterFlags,
	}, ec2F.AvailabilityZones, ec2F.Tags, ec2F)
}

// ec2Engine is what the ec2 command runs over every profile and region.
var ec2Engine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		return searchEC2.New(profile, region, filters, opts.SortField)
	},
	SortFields:     searchEC2.GetSortFields,
	SortFieldNames: searchEC2.SortFieldNames,
}

// ec2Subcommand is the ec2 command: the engine it runs, the values of its fixed-list flags, and how
// it registers and binds its flags.
var ec2Subcommand = &subcommand{
	cmd:       ec2Cmd,
	engine:    ec2Engine,
	lists:     flagValues{"instance-states": instanceStateNames},
	initFlags: ec2InitFlags,
	initViper: ec2InitViper,
}

func ec2InitFlags() {
	rootCmd.AddCommand(ec2Cmd)

	ec2Cmd.Flags().BoolP(flagAll, "a", false,
		"Search for all EC2 instances without any filter. Cannot be combined with other filters.")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.IDs, flagIDs, "i", []string{},
		"Filter EC2 instances by ids. `i-1230456078901,i-1230456078902`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.Names, flagNames, "n", []string{},
		"Filter EC2 instances by names. It searches using the 'tag:Name'. `instance-1,instance-2`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.Tags, flagTags, "t", []string{},
		"Filter EC2 instances by tags. `'Key=Value1:Value2,Environment=Production'`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.TagsKey, flagTagsKey, "k", []string{},
		"Filter EC2 instances by tags key. `Key,Environment`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.InstanceTypes, "instance-types", "T", []string{},
		"Filter EC2 instances by instance type. `t2.micro,t2.small`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.AvailabilityZones, flagAvailabilityZones, "z", []string{},
		listHelp("Filter EC2 instances by availability zones, appended to the current region",
			common.AvailabilityZoneLetters(), "a,b"))
	ec2Cmd.Flags().StringSliceVarP(&ec2F.InstanceStates, "instance-states", "s", []string{},
		listHelp("Filter EC2 instances by instance state", instanceStateNames(), "running,stopped"))
	ec2Cmd.Flags().IPSliceVarP(&ec2F.PrivateIPs, "private-ips", "p", []net.IP{},
		"Filter EC2 instances by private IPs. `172.16.0.1,172.17.1.254`")
	ec2Cmd.Flags().IPSliceVarP(&ec2F.PublicIPs, "public-ips", "P", []net.IP{},
		"Filter EC2 instances by public IPs. `52.28.19.20,52.30.31.32`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.VolumeIDs, "volume-ids", "v", []string{},
		"Filter EC2 instances by attached EBS volume IDs. `vol-1230456078901,vol-1230456078902`")
	ec2Cmd.Flags().StringSliceVarP(&ec2F.CIDRs, flagCIDRs, "c", []string{},
		"Filter EC2 instances by IPv4 range: any private IP of any ENI inside it. `100.64.0.0/16`")
	ec2Cmd.Flags().String(flagSort, "name", sortHelp(ec2Engine, "EC2 instances", "name"))
}

func ec2InitViper() error {
	return bindFlags(ec2Cmd, map[string]string{
		labelEc2All:  flagAll,
		labelEc2Sort: flagSort,
	})
}
