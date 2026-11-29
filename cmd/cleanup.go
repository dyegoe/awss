/*
Copyright © 2026 Dyego Alexandre Eugenio github@dyego.com.br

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
	"time"

	"github.com/dyegoe/awss/cleanup/defaultvpc"
	"github.com/dyegoe/awss/cleanup/dhcpoptions"
	"github.com/dyegoe/awss/common"
	"github.com/dyegoe/awss/search"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	flagApply      = "apply"
	flagConfirmAll = "confirm-all"
)

// cleanupCmd groups the commands that delete resources. They only report a plan unless --apply
// is given.
var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Delete unused resources. Preview by default; --apply deletes.",
	Long: `
Delete unused resources.

Unlike the search commands, the cleanup commands change your AWS accounts.
Every cleanup command only shows its plan unless --apply is given.
`,
	Args: cobra.NoArgs,
}

// defaultVpcCmd deletes the default VPCs.
var defaultVpcCmd = &cobra.Command{
	Use:   "default-vpc",
	Short: "Delete the default VPCs and their network plumbing, skipping the VPCs with workloads.",
	Long: `
Delete the default VPC of each profile and region, with the network plumbing inside it.

Without --apply it only shows the plan: nothing changes.

Deleted: VPC endpoints, NAT gateways (their Elastic IPs are released: permanent), peering
connections, the Transit Gateway attachment (the Transit Gateway stays), detached ENIs of the
account, security groups, subnets, route tables, network ACLs, internet gateways, egress-only
internet gateways, flow logs (the stored logs stay), then the VPC. VPN gateways are detached
only: the gateway and its VPN connections stay.

All or nothing: any other network interface in the VPC (EC2, RDS, Lambda, load balancers, EFS,
ECS, ElastiCache...) blocks it, and nothing in that VPC is touched. The Details column names the
blockers. A region without a default VPC shows nothing (--show-empty shows it).

Statuses: deletable, blocked, denied (the role may not delete), deleted, failed (run again to
resume).

--apply with --profiles all or --regions all needs --confirm-all too.
Deleting waits for NAT gateways and endpoints: raise --timeout for large runs, e.g. --timeout 30m.

The rule: what exists only because of the VPC is deleted; anything that runs or holds data blocks;
for what lives outside the VPC, only its link to the VPC is removed. In detail:
  NAT gateways        deleted, then their Elastic IPs are released. An IP AWS manages (a NAT
                      gateway created without an Elastic IP) is not: AWS frees it with the
                      gateway, and the plan says managed by AWS.
  Peering             deleted; a request the VPC was asked to accept is rejected. Routes to it on
                      the other side stop working.
  Security groups     all but the default one; the rules that reference them are revoked first.
  Route tables, ACLs  all but the main route table and the default network ACL.
  Internet gateways   detached, then deleted.
Also blocking: a detached ENI managed by AWS (Lambda leftovers: AWS removes it by itself, retry
later), and a VPC owned by another account, which is never touched.

Each profile and region with a default VPC prints one row: VPC ID, CIDR, status and details.
blocked names every blocker, such as EC2 instance i-0abc (eni-1) or RDSNetworkInterface (eni-2).
denied means a DryRun of ec2:DeleteVpc says the role may not delete VPCs. A failed row shows the
step and the AWS error (Code: message) on two lines; --output json has the full error, with its
request ID.

A run that stops partway (an error, the timeout, an instance launched during the run) leaves what
it deleted deleted. Run it again: it starts from what is left, and a resource already gone counts
as done. That includes the Elastic IP of a NAT gateway a previous run deleted: AWS lists a deleted
NAT gateway for about an hour, and the IP is released if it still exists, is managed by the account
and is associated with nothing else; a release AWS refuses because the deleted gateway still holds
the IP is tried again. A deleted default VPC can be recreated with aws ec2 create-default-vpc.

--confirm-all goes only with --apply, and only when the profiles or regions are all, also when the
config file sets them. Both flags are command-line only: the config file cannot turn deleting on.
`,
	Example: `  # The plan for one account, every region: what would be deleted, and what blocks
  awss cleanup default-vpc --profiles sandbox --regions all

  # Delete in one region
  awss cleanup default-vpc --profiles sandbox --regions eu-west-1 --apply

  # Delete in every region of one account: --regions all needs --confirm-all
  awss cleanup default-vpc --profiles sandbox --regions all --apply --confirm-all --timeout 30m

  # Every profile and region; deleting waits for NAT gateways and endpoints, so raise --timeout
  awss cleanup default-vpc --profiles all --regions all --apply --confirm-all --timeout 30m

  # The blocked VPCs only, as JSON
  awss cleanup default-vpc --profiles all --regions all --output json \
    | jq 'select(.data[0].status == "blocked")'`,
	Args: cobra.NoArgs,
	RunE: cleanupRunE,
}

// dhcpOptionsCmd deletes the DHCP options sets no VPC uses.
var dhcpOptionsCmd = &cobra.Command{
	Use:   "dhcp-options",
	Short: "Delete the DHCP options sets that no VPC uses.",
	Long: `
Delete the DHCP options sets of each profile and region that no VPC uses.

Without --apply it only lists them: nothing changes.

A DHCP options set is only used by being associated with a VPC, so a set no VPC of the account
names is unused, and deleting it changes nothing for anything running. Deleting a VPC, for
example with awss cleanup default-vpc, leaves its set behind: run this after it.

Only the sets of the account are listed: a shared VPC uses its owner's set. The Options column
shows each set's configuration, so a set someone created on purpose stands out from the AWS
default (domain-name <region>.compute.internal, domain-name-servers AmazonProvidedDNS). A region
with no unused set shows nothing (--show-empty shows it).

Statuses: deletable, denied (the role may not delete), deleted, failed.

--apply with --profiles all or --regions all needs --confirm-all too.

--show-tags adds the tags of each set; the JSON options maps each option to its values. failed shows
the AWS error (Code: message), such as DependencyViolation if a VPC started using the set during
the run. A set already gone counts as deleted.
`,
	Example: `  # The unused sets of one account, every region
  awss cleanup dhcp-options --profiles sandbox --regions all

  # Delete them in one region
  awss cleanup dhcp-options --profiles sandbox --regions eu-west-1 --apply

  # After cleanup default-vpc: delete them in every region
  awss cleanup dhcp-options --profiles sandbox --regions all --apply --confirm-all`,
	Args: cobra.NoArgs,
	RunE: cleanupRunE,
}

// cleanupRunE is the RunE of every cleanup command: it checks the safety flags and runs the
// cleanup named after the command over every profile and region.
func cleanupRunE(cmd *cobra.Command, _ []string) error {
	apply, err := cmd.Flags().GetBool(flagApply)
	if err != nil {
		return fmt.Errorf("reading the --%s flag: %w", flagApply, err)
	}
	confirm, err := cmd.Flags().GetBool(flagConfirmAll)
	if err != nil {
		return fmt.Errorf("reading the --%s flag: %w", flagConfirmAll, err)
	}
	everywhere := viper.GetBool(labelProfilesAllAsked) || viper.GetBool(labelRegionsAllAsked)
	if err := checkApply(apply, confirm, everywhere); err != nil {
		return err
	}

	start := time.Now()
	summary, err := executeSearch(
		engineOf(cmd),
		viper.GetStringSlice(labelProfiles),
		viper.GetStringSlice(labelRegions),
		map[string][]string{},
		&search.Options{
			Output:      viper.GetString(labelOutput),
			ShowEmpty:   viper.GetBool(labelShowEmpty),
			ShowTags:    viper.GetBool(labelShowTags) || len(viper.GetStringSlice(labelTagsKeys)) > 0,
			TagsKeys:    viper.GetStringSlice(labelTagsKeys),
			Concurrency: viper.GetInt(labelConcurrency),
			Timeout:     viper.GetDuration(labelTimeout),
			Apply:       apply,
		},
	)
	if err != nil {
		return err
	}
	finishRun(cmd, start, &summary)
	return nil
}

// checkApply refuses --apply over every profile or every region (everywhere) without
// --confirm-all, and --confirm-all where it means nothing.
func checkApply(apply, confirm, everywhere bool) error {
	switch {
	case confirm && !apply:
		return fmt.Errorf("--%s only goes with --%s", flagConfirmAll, flagApply)
	case confirm && !everywhere:
		return fmt.Errorf("--%s only goes with --profiles all or --regions all", flagConfirmAll)
	case apply && everywhere && !confirm:
		return fmt.Errorf("--%s with --profiles all or --regions all deletes in every profile or region: "+
			"add --%s to confirm", flagApply, flagConfirmAll)
	}
	return nil
}

// addCleanupCommand adds cmd to the cleanup group, and the group to the root, with the safety
// flags of every cleanup command.
//
// setup runs again in tests, so a command added by the previous run is removed first; removing
// one that is not there does nothing. The flags are not bound to viper on purpose: a config file
// must never turn on deleting.
func addCleanupCommand(cmd *cobra.Command) {
	rootCmd.RemoveCommand(cleanupCmd)
	rootCmd.AddCommand(cleanupCmd)
	cleanupCmd.RemoveCommand(cmd)
	cleanupCmd.AddCommand(cmd)

	cmd.Flags().Bool(flagApply, false,
		"Delete what the plan lists. Without it, nothing changes.")
	cmd.Flags().Bool(flagConfirmAll, false,
		"Confirm --apply with --profiles all or --regions all, which deletes in every profile or region.")
}

// cleanupInitViper binds nothing: the flags of a cleanup command are read from the command only.
func cleanupInitViper() error { return nil }

// defaultVpcEngine is what the cleanup default-vpc command runs over every profile and region.
var defaultVpcEngine = &search.Engine{
	New: func(profile, region string, _ map[string][]string, opts *search.Options) common.Results {
		return defaultvpc.New(profile, region, opts.Apply)
	},
	SortFields:     defaultvpc.GetSortFields,
	SortFieldNames: defaultvpc.SortFieldNames,
}

// defaultVpcSubcommand is the default-vpc command: the engine it runs and how it registers and
// binds its flags.
//
// It deletes only with --apply (Options.Apply); otherwise it reports the plan.
var defaultVpcSubcommand = &subcommand{
	cmd:       defaultVpcCmd,
	engine:    defaultVpcEngine,
	initFlags: defaultVpcInitFlags,
	initViper: cleanupInitViper,
}

// defaultVpcInitFlags registers the default-vpc command.
func defaultVpcInitFlags() { addCleanupCommand(defaultVpcCmd) }

// dhcpOptionsEngine is what the cleanup dhcp-options command runs over every profile and region.
var dhcpOptionsEngine = &search.Engine{
	New: func(profile, region string, _ map[string][]string, opts *search.Options) common.Results {
		return dhcpoptions.New(profile, region, opts.Apply)
	},
	SortFields:     dhcpoptions.GetSortFields,
	SortFieldNames: dhcpoptions.SortFieldNames,
}

// dhcpOptionsSubcommand is the dhcp-options command: the engine it runs and how it registers and
// binds its flags.
//
// It deletes only with --apply (Options.Apply); otherwise it reports the unused sets.
var dhcpOptionsSubcommand = &subcommand{
	cmd:       dhcpOptionsCmd,
	engine:    dhcpOptionsEngine,
	initFlags: dhcpOptionsInitFlags,
	initViper: cleanupInitViper,
}

// dhcpOptionsInitFlags registers the dhcp-options command.
func dhcpOptionsInitFlags() { addCleanupCommand(dhcpOptionsCmd) }
