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
	"github.com/dyegoe/awss/common"
	"github.com/dyegoe/awss/search"
	searchTGW "github.com/dyegoe/awss/search/tgw"

	"github.com/spf13/cobra"
)

const (
	labelTGWRoutesSort              = "tgw.routes.sort"
	labelTGWAttachmentsSort         = "tgw.attachments.sort"
	labelTGWAttachmentsPropagations = "tgw.attachments.propagations"
)

// tgwRoutesFilters represents the filters of the tgw routes command, keyed by the search/tgw
// FilterKey constants.
type tgwRoutesFilters struct {
	CIDRs             []string `filter:"cidr"`
	Match             []string `filter:"match"`
	RouteTableIDs     []string `filter:"route-table-id"`
	RouteTableNames   []string `filter:"route-table-name"`
	TransitGatewayIDs []string `filter:"transit-gateway-id"`
	Types             []string `filter:"type"`
	States            []string `filter:"state"`
	AttachmentTypes   []string `filter:"attachment-type"`
	AttachmentIDs     []string `filter:"attachment-id"`
	ResourceIDs       []string `filter:"resource-id"`
}

var tgwRoutesF = tgwRoutesFilters{}

// tgwRoutesFilterFlags lists the tgw routes filter flag names: without any, the command lists
// every route.
var tgwRoutesFilterFlags = []string{
	flagCIDRs, flagMatch, "route-table-ids", "route-table-names", "transit-gateway-ids", flagTypes, flagStates,
	"attachment-types", "attachment-ids", "resource-ids",
}

// tgwAttachmentsFilters represents the filters of the tgw attachments command, keyed by the
// search/tgw FilterKey constants.
type tgwAttachmentsFilters struct {
	IDs                     []string `filter:"attachment-id"`
	Names                   []string `filter:"attachment-name"`
	Types                   []string `filter:"attachment-type"`
	ResourceIDs             []string `filter:"resource-id"`
	States                  []string `filter:"attachment-state"`
	TransitGatewayIDs       []string `filter:"transit-gateway-id"`
	AssociatedRouteTableIDs []string `filter:"associated-route-table-id"`
	PropagatedRouteTableIDs []string `filter:"propagated-route-table-id"`
}

var tgwAttachmentsF = tgwAttachmentsFilters{}

// tgwAttachmentsFilterFlags lists the tgw attachments filter flag names: without any, the command
// lists every attachment.
var tgwAttachmentsFilterFlags = []string{
	flagIDs, flagNames, flagTypes, "resource-ids", flagStates, "transit-gateway-ids", "associated-route-table-ids",
	"propagated-route-table-ids",
}

// tgwCmd groups the AWS Transit Gateway searches.
var tgwCmd = &cobra.Command{
	Use:   "tgw",
	Short: "Search AWS Transit Gateways: the routes of their route tables, and their attachments.",
	Long: `
Search AWS Transit Gateways.

Run them with a profile of the account that owns the transit gateways, usually the network
account: an account a transit gateway is shared with (AWS RAM) does not see its route tables.
A transit gateway is regional, so these commands search every profile and region, as ec2 does.
`,
	Args: cobra.NoArgs,
}

// tgwRoutesCmd searches the routes of the Transit Gateway route tables.
var tgwRoutesCmd = &cobra.Command{
	Use:   "routes",
	Short: "Find a CIDR in the Transit Gateway route tables, and which attachment it points to.",
	Long: `
Find which Transit Gateway route tables have a route to a CIDR, and which attachment it points
to: a VPC, a VPN, a Direct Connect gateway, a peering (such as Cloud WAN) or a Connect
attachment, or nowhere (blackhole).

One row per attachment of each route: a route with several attachments (ECMP) is several rows.
Associated RT is the route table the attachment is associated with: the table that routes the
traffic coming back from it, where to look for the return route.

  --cidrs            CIDRs or IP addresses to find; a bare IP is its /32. Without --cidrs, every
                     route of the selected route tables is listed.
  --match            how a route must relate to each CIDR:
                       any          (default) exact, subnet-of and supernet-of together
                       exact        the route of exactly that CIDR
                       longest      the most specific route covering it: the one traffic takes
                       subnet-of    routes inside the CIDR
                       supernet-of  routes covering the CIDR
  --transit-gateway-ids                      pick route tables, filtered by AWS.
  --route-table-ids, --route-table-names     pick route tables by ID, or by Name tag (globs).
  --types, --states, --attachment-types, --attachment-ids, --resource-ids   filtered by AWS.

A route of Cloud WAN to a Transit Gateway route table (awss cloudwan routes, target type
transit-gateway-route-table) continues here: search that route table for the CIDR.

Is there a return route? Search the source and the destination at once: the route traffic takes
to each, in every route table (add --route-table-ids for the source's table and the Associated RT
of the destination's attachment). Behind a firewall attachment, the Associated RT is the inspection
table: follow each hop.

The Associated RT is only one hop. A Direct Connect or VPN attachment may have none: its return
traffic follows the routes the other side advertises. Behind a Cloud WAN peering, the return path
is in awss cloudwan routes.

An account a transit gateway is shared with does not see its route tables, so its result set is
empty. Calls: one DescribeTransitGatewayRouteTables call, then one SearchTransitGatewayRoutes call
per route table, per CIDR and per match mode (any is three, longest is two: exact and supernet-of,
of which awss keeps the most specific route), then one DescribeTransitGatewayAttachments call for
the names and owners. When AWS says a route table has more routes than it returned, the result set
reports it: narrow the search with --cidrs.

--sort cidr sorts by address, and rows equal on the sort field stay in route table order: route
table, then CIDR.
`,
	Example: `  # Cloud WAN sends 10.20.1.5 to tgw-rtb-0123 at eu-central-1: which VPC holds it?
  awss tgw routes --profile network --regions eu-central-1 --route-table-ids tgw-rtb-0123 \
    --cidrs 10.20.1.5 --match longest

  # The route points to an attachment whose Associated RT is tgw-rtb-0456: is there a return route
  # to the source 10.60.3.7?
  awss tgw routes --profile network --regions eu-central-1 --route-table-ids tgw-rtb-0456 \
    --cidrs 10.60.3.7 --match longest

  # Forward (to 10.20.1.5) and return (to 10.60.3.7) at once, in every route table
  awss tgw routes --profile network --regions eu-central-1 --cidrs 10.60.3.7,10.20.1.5 --match longest

  # Only the two tables that matter: the source's, and the Associated RT of the destination's
  # attachment
  awss tgw routes --profile network --regions eu-central-1 --cidrs 10.60.3.7,10.20.1.5 --match longest \
    --route-table-ids tgw-rtb-0123,tgw-rtb-0456

  # Is the data centre prefix learned over Direct Connect in every route table?
  awss tgw routes --profile network --regions all --cidrs 10.50.0.0/16 --attachment-types dx

  # Every route to one VPC
  awss tgw routes --profile network --resource-ids vpc-0123456789abcdef0

  # The blackholes of every route table
  awss tgw routes --profile network --states blackhole`,
	Args: cobra.NoArgs,
	RunE: tgwRoutesRunE,
}

// checked returns the filters searchTGW.CheckFlags validates before any AWS call.
func (f *tgwRoutesFilters) checked() map[string][]string {
	return map[string][]string{
		searchTGW.FilterKeyCIDR: f.CIDRs, searchTGW.FilterKeyMatch: f.Match,
		searchTGW.FilterKeyRouteTableName: f.RouteTableNames, searchTGW.FilterKeyType: f.Types,
		searchTGW.FilterKeyState: f.States, searchTGW.FilterKeyAttachmentType: f.AttachmentTypes,
	}
}

// tgwAttachmentsCmd lists the Transit Gateway attachments.
var tgwAttachmentsCmd = &cobra.Command{
	Use:   "attachments",
	Short: "List the Transit Gateway attachments, and the route table each one is associated with.",
	Long: `
List the Transit Gateway attachments: which VPC, VPN, Direct Connect gateway, peering (such as
Cloud WAN) or Connect attachment is attached to which transit gateway, and the route table it is
associated with (Associated RT): the table that routes the traffic coming from it.

Associated RT is shown in any association state; the JSON association_state says whether it is
associated, or associating / disassociating while it changes.

--propagations adds Propagated RTs: the route tables the attachment propagates its routes to, the
state appended when it is not enabled. It explains why a route table has, or lacks, a propagated
route to the attachment. AWS reads them one attachment or one route table at a time, so it costs
one call per attachment or per route table, whichever is fewer.

  --ids, --types, --resource-ids, --transit-gateway-ids, --associated-route-table-ids
                     filtered by AWS. --types takes dx for direct-connect-gateway.
  --names, --states  matched by awss; --names takes globs.
  --propagated-route-table-ids   matched by awss, in any propagation state; turns --propagations on.

Propagated RTs shows one route table per line, as <id> (<name>), with the state added when it is
not enabled, such as tgw-rtb-0123 (dev, disabled); the column is hidden when no attachment
propagates. tgw routes shows an Associated RT only once associated.

Unlike tgw routes, an account a transit gateway is shared with sees the attachments of its own
resources and their Associated RT, without the route table name. Calls: one
DescribeTransitGatewayAttachments call, then one DescribeTransitGatewayRouteTables call for the
route table names when an attachment is associated. A failed propagation call is reported and the
rows are kept.
`,
	Example: `  # The attachment of a VPC, and the route table it is associated with
  awss tgw attachments --profile network --regions eu-central-1 --resource-ids vpc-0123456789abcdef0

  # Everything associated with one route table
  awss tgw attachments --profile network --regions eu-central-1 --associated-route-table-ids tgw-rtb-0123

  # The peerings waiting for acceptance
  awss tgw attachments --profile network --types peering --states pending-acceptance

  # Why does a route table have, or lack, a propagated route to this VPC? The route tables its
  # attachment propagates to
  awss tgw attachments --profile network --regions eu-central-1 --resource-ids vpc-0123456789abcdef0 \
    --propagations

  # Everything that propagates to one route table
  awss tgw attachments --profile network --regions eu-central-1 --propagated-route-table-ids tgw-rtb-0123`,
	Args: cobra.NoArgs,
	RunE: tgwAttachmentsRunE,
}

func tgwAttachmentsRunE(cmd *cobra.Command, _ []string) error {
	f := &tgwAttachmentsF
	if err := searchTGW.CheckAttachmentFlags(map[string][]string{
		searchTGW.FilterKeyAttachmentName: f.Names, searchTGW.FilterKeyAttachmentType: f.Types,
		searchTGW.FilterKeyAttachmentState: f.States,
	}); err != nil {
		return err
	}
	return runSearch(cmd, &cmdSpec{
		sortLabel: labelTGWAttachmentsSort, filterFlags: tgwAttachmentsFilterFlags, optionalFilters: true,
		propagationsLabel: labelTGWAttachmentsPropagations,
	}, nil, nil, tgwAttachmentsF)
}

func tgwRoutesRunE(cmd *cobra.Command, _ []string) error {
	if err := searchTGW.CheckFlags(tgwRoutesF.checked()); err != nil {
		return err
	}
	return runSearch(cmd, &cmdSpec{
		sortLabel: labelTGWRoutesSort, filterFlags: tgwRoutesFilterFlags, optionalFilters: true,
	}, nil, nil, tgwRoutesF)
}

// addTGWCommand adds cmd to the tgw group, and the group to the root. setup runs again in tests,
// so a command added by the previous run is removed first.
func addTGWCommand(cmd *cobra.Command) {
	rootCmd.RemoveCommand(tgwCmd)
	rootCmd.AddCommand(tgwCmd)
	tgwCmd.RemoveCommand(cmd)
	tgwCmd.AddCommand(cmd)
}

// tgwRoutesEngine is what the tgw routes command runs over every profile and region.
var tgwRoutesEngine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		r := searchTGW.New(profile, region, filters, opts.SortField)
		r.AccountNames = opts.AccountNames
		return r
	},
	SortFields:     searchTGW.GetSortFields,
	SortFieldNames: searchTGW.SortFieldNames,
	AccountNames:   true,
}

// tgwRoutesSubcommand is the tgw routes command: the engine it runs, the values of its fixed-list
// flags, and how it registers and binds its flags.
//
// A transit gateway is regional: the search runs per profile and region.
var tgwRoutesSubcommand = &subcommand{
	cmd:    tgwRoutesCmd,
	engine: tgwRoutesEngine,
	lists: flagValues{
		flagMatch: searchTGW.MatchNames, flagTypes: searchTGW.TypeNames, flagStates: searchTGW.StateNames,
		"attachment-types": tgwAttachmentTypes,
	},
	initFlags: tgwRoutesInitFlags,
	initViper: tgwRoutesInitViper,
}

func tgwRoutesInitFlags() {
	addTGWCommand(tgwRoutesCmd)
	f, fl := &tgwRoutesF, tgwRoutesCmd.Flags()

	fl.StringSliceVarP(&f.CIDRs, flagCIDRs, "c", []string{},
		"CIDRs or IP addresses to find; a bare IP is its /32. `10.20.0.0/16,10.30.1.5`")
	fl.StringSliceVarP(&f.Match, flagMatch, "m", []string{},
		listHelp("How a route must relate to each CIDR (default any)", searchTGW.MatchNames(), "longest"))
	fl.StringSliceVar(&f.RouteTableIDs, "route-table-ids", []string{},
		"Search these route tables only, exact. `tgw-rtb-0123`")
	fl.StringSliceVar(&f.RouteTableNames, "route-table-names", []string{},
		"Search the route tables with these Name tags only (globs). `'prod-*'`")
	fl.StringSliceVar(&f.TransitGatewayIDs, "transit-gateway-ids", []string{},
		"Search the route tables of these transit gateways only, exact. `tgw-0123`")
	fl.StringSliceVarP(&f.Types, flagTypes, "T", []string{},
		listHelp("Keep the routes of these types", searchTGW.TypeNames(), "static"))
	fl.StringSliceVar(&f.States, flagStates, []string{},
		listHelp("Keep the routes in these states", searchTGW.StateNames(), "blackhole"))
	fl.StringSliceVar(&f.AttachmentTypes, "attachment-types", []string{},
		listHelp("Keep the routes to attachments of these types (dx is short for direct-connect-gateway)",
			tgwAttachmentTypes(), "vpc"))
	fl.StringSliceVar(&f.AttachmentIDs, "attachment-ids", []string{},
		"Keep the routes to these attachments, exact. `tgw-attach-0123`")
	fl.StringSliceVar(&f.ResourceIDs, "resource-ids", []string{},
		"Keep the routes to the attachments of these resources, such as VPCs, exact. `vpc-0123`")
	fl.String(flagSort, "route-table", sortHelp(tgwRoutesEngine, "routes", "route-table"))
}

// tgwAttachmentTypes returns the attachment types of --attachment-types and their short names.
func tgwAttachmentTypes() []string {
	return append(searchTGW.AttachmentTypeNames(), searchTGW.AttachmentAliasNames()...)
}

func tgwRoutesInitViper() error {
	return bindFlags(tgwRoutesCmd, map[string]string{labelTGWRoutesSort: flagSort})
}

// tgwAttachmentsEngine is what the tgw attachments command runs over every profile and region.
var tgwAttachmentsEngine = &search.Engine{
	New: func(profile, region string, filters map[string][]string, opts *search.Options) common.Results {
		r := searchTGW.NewAttachments(profile, region, filters, opts.SortField)
		r.AccountNames = opts.AccountNames
		r.Propagations = opts.Propagations
		return r
	},
	SortFields:     searchTGW.GetAttachmentSortFields,
	SortFieldNames: searchTGW.AttachmentSortFieldNames,
	AccountNames:   true,
}

// tgwAttachmentsSubcommand is the tgw attachments command: the engine it runs, the values of its
// fixed-list flags, and how it registers and binds its flags.
//
// Regional like tgw routes: the search runs per profile and region.
var tgwAttachmentsSubcommand = &subcommand{
	cmd:       tgwAttachmentsCmd,
	engine:    tgwAttachmentsEngine,
	lists:     flagValues{flagTypes: tgwAttachmentTypes, flagStates: searchTGW.AttachmentStateNames},
	initFlags: tgwAttachmentsInitFlags,
	initViper: tgwAttachmentsInitViper,
}

func tgwAttachmentsInitFlags() {
	addTGWCommand(tgwAttachmentsCmd)
	f, fl := &tgwAttachmentsF, tgwAttachmentsCmd.Flags()

	fl.StringSliceVarP(&f.IDs, flagIDs, "i", []string{},
		"Filter attachments by ID, exact. `tgw-attach-0123`")
	fl.StringSliceVarP(&f.Names, flagNames, "n", []string{},
		"Filter attachments by Name tag (globs). `'prod-*'`")
	fl.StringSliceVarP(&f.Types, flagTypes, "T", []string{},
		listHelp("Filter attachments by resource type (dx is short for direct-connect-gateway)",
			tgwAttachmentTypes(), "vpc"))
	fl.StringSliceVar(&f.ResourceIDs, "resource-ids", []string{},
		"Filter attachments by resource, such as a VPC ID, exact. `vpc-0123`")
	fl.StringSliceVar(&f.States, flagStates, []string{},
		listHelp("Filter attachments by state", searchTGW.AttachmentStateNames(), "available"))
	fl.StringSliceVar(&f.TransitGatewayIDs, "transit-gateway-ids", []string{},
		"List the attachments of these transit gateways only, exact. `tgw-0123`")
	fl.StringSliceVar(&f.AssociatedRouteTableIDs, "associated-route-table-ids", []string{},
		"Filter attachments by the route table they are associated with, exact. `tgw-rtb-0123`")
	fl.StringSliceVar(&f.PropagatedRouteTableIDs, "propagated-route-table-ids", []string{},
		"Filter attachments by a route table they propagate to, exact; implies --propagations. `tgw-rtb-0123`")
	fl.Bool("propagations", false,
		"Add the route tables each attachment propagates to: one call per attachment or per route table")
	fl.String(flagSort, "name", sortHelp(tgwAttachmentsEngine, "attachments", "name"))
}

func tgwAttachmentsInitViper() error {
	return bindFlags(tgwAttachmentsCmd, map[string]string{
		labelTGWAttachmentsSort: flagSort, labelTGWAttachmentsPropagations: "propagations",
	})
}
