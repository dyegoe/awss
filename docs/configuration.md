# Setting up awss

What awss needs before the first search, its config file, and how it names accounts. How a run
behaves is in [Using awss](usage.md); every command and flag is in the
[command reference](commands/README.md).

- [Requirements](#requirements)
- [IAM permissions](#iam-permissions)
- [The config file](#the-config-file)
- [Several config files](#several-config-files)
- [Account names](#account-names)

## Requirements

- **AWS credentials.** awss uses the AWS SDK's standard resolution: named profiles from the AWS
  config file (`--profiles`), `AWS_PROFILE`, or `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`. The
  AWS config file is `AWS_CONFIG_FILE` when set, `~/.aws/config` otherwise, as for the AWS CLI;
  awss validates `--profiles` and expands `--profiles all` from that same file.
- **A valid session for every profile you search.** awss never logs in: run `aws sso login`, or
  your credential helper (for example Granted), before searching. A profile without a valid
  session reports its own error in its result set; the other profiles are searched as usual.
- **Read-only IAM permissions** for the commands you use (below). The search commands never
  change anything; only `awss cleanup ... --apply` deletes.

## IAM permissions

Each command needs only its own actions. An action marked *optional* is called only with the flag
named next to it.

| Command | IAM actions |
| --- | --- |
| `ec2` | `ec2:DescribeInstances`; `ec2:DescribeSubnets` with `--cidrs` |
| `eni` | `ec2:DescribeNetworkInterfaces`; `ec2:DescribeInstances` for the instance names (not with `--no-instance-name`) |
| `ebs` | `ec2:DescribeVolumes`; `ec2:DescribeInstances` for the instance names (not with `--no-instance-name`) |
| `vpc` | `ec2:DescribeVpcs` |
| `subnet` | `ec2:DescribeSubnets` |
| `s3` | `s3:ListAllMyBuckets`; `s3:GetBucketTagging` with `--show-tags` or `--show-tags-keys` |
| `s3obj` | `s3:ListAllMyBuckets`, `s3:ListBucket` |
| `rds` | `rds:DescribeDBInstances` |
| `rds-cluster` | `rds:DescribeDBClusters`, `rds:DescribeDBSubnetGroups` |
| `org` | `organizations:ListAccounts`; `organizations:ListTagsForResource` with `--show-tags` or `--show-tags-keys` |
| `cloudfront` | `cloudfront:ListDistributions`; `cloudfront:ListTagsForResource` with `--tags`, `--show-tags` or `--show-tags-keys` |
| `cloudwan routes` | `networkmanager:ListCoreNetworks`, `networkmanager:GetCoreNetwork`, `networkmanager:ListAttachments`, `networkmanager:GetNetworkRoutes` |
| `cloudwan bgp` | the actions of `cloudwan routes`, and `networkmanager:ListCoreNetworkRoutingInformation` |
| `cloudwan attachments` | `networkmanager:ListCoreNetworks`, `networkmanager:ListAttachments` |
| `dx gateways` | `directconnect:DescribeDirectConnectGateways`, `directconnect:DescribeDirectConnectGatewayAssociations`, `directconnect:DescribeDirectConnectGatewayAttachments` |
| `tgw routes` | `ec2:DescribeTransitGatewayRouteTables`, `ec2:SearchTransitGatewayRoutes`, `ec2:DescribeTransitGatewayAttachments` |
| `tgw attachments` | `ec2:DescribeTransitGatewayAttachments`, `ec2:DescribeTransitGatewayRouteTables` (route table names); `ec2:GetTransitGatewayAttachmentPropagations` or `ec2:GetTransitGatewayRouteTablePropagations` with `--propagations` |
| `--org-profile` (any command) | `organizations:ListAccounts`, for the profile it names |

A policy for every search command:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ec2:DescribeInstances",
        "ec2:DescribeNetworkInterfaces",
        "ec2:DescribeVolumes",
        "ec2:DescribeVpcs",
        "ec2:DescribeSubnets",
        "ec2:DescribeTransitGatewayRouteTables",
        "ec2:DescribeTransitGatewayAttachments",
        "ec2:SearchTransitGatewayRoutes",
        "ec2:GetTransitGatewayAttachmentPropagations",
        "ec2:GetTransitGatewayRouteTablePropagations",
        "s3:ListAllMyBuckets",
        "s3:ListBucket",
        "s3:GetBucketTagging",
        "rds:DescribeDBInstances",
        "rds:DescribeDBClusters",
        "rds:DescribeDBSubnetGroups",
        "organizations:ListAccounts",
        "organizations:ListTagsForResource",
        "cloudfront:ListDistributions",
        "cloudfront:ListTagsForResource",
        "networkmanager:ListCoreNetworks",
        "networkmanager:GetCoreNetwork",
        "networkmanager:GetNetworkRoutes",
        "networkmanager:ListCoreNetworkRoutingInformation",
        "networkmanager:ListAttachments",
        "directconnect:DescribeDirectConnectGateways",
        "directconnect:DescribeDirectConnectGatewayAssociations",
        "directconnect:DescribeDirectConnectGatewayAttachments"
      ],
      "Resource": "*"
    }
  ]
}
```

### The cleanup commands

They change your accounts, so they need more. A plan (without `--apply`) needs only reads:

- `cleanup default-vpc`: `ec2:Describe*` and `sts:GetCallerIdentity`.
- `cleanup dhcp-options`: `ec2:DescribeDhcpOptions`, `ec2:DescribeVpcs` and `sts:GetCallerIdentity`.

`--apply` also needs the delete actions:

- `cleanup default-vpc`: `ec2:DeleteVpcEndpoints`, `ec2:DeleteNatGateway`, `ec2:ReleaseAddress`,
  `ec2:DeleteVpcPeeringConnection`, `ec2:RejectVpcPeeringConnection`,
  `ec2:DeleteTransitGatewayVpcAttachment`, `ec2:DetachVpnGateway`, `ec2:DeleteNetworkInterface`,
  `ec2:RevokeSecurityGroupIngress`, `ec2:RevokeSecurityGroupEgress`, `ec2:DeleteSecurityGroup`,
  `ec2:DeleteSubnet`, `ec2:DisassociateRouteTable`, `ec2:DeleteRouteTable`,
  `ec2:DeleteNetworkAcl`, `ec2:DetachInternetGateway`, `ec2:DeleteInternetGateway`,
  `ec2:DeleteEgressOnlyInternetGateway`, `ec2:DeleteFlowLogs` and `ec2:DeleteVpc`.
- `cleanup dhcp-options`: `ec2:DeleteDhcpOptions`.

A plan checks with a DryRun whether the role may delete: a role that may not shows the status
`denied` instead of `deletable`.

## The config file

The config file sets defaults, so you do not repeat the same flags. It is `~/.awss/config.yaml`
unless `--config` or the `AWSS_CONFIG` variable names another (see
[Several config files](#several-config-files)). It may be missing: every key has a default.

Every key mirrors a flag, and the flag wins when both are set. The keys and their defaults:

```yaml
profiles:
  - default
all-profiles: []      # what --profiles all expands to; empty means every profile in the AWS config file
regions:
  - us-east-1
all-regions:          # what --regions all expands to
  - eu-central-1
  - eu-north-1
  - eu-west-1
  - eu-west-2
  - eu-west-3
  - us-east-1
  - us-east-2
  - us-west-1
  - us-west-2
  - ca-central-1
  - sa-east-1
  - ap-south-1
  - ap-southeast-1
  - ap-southeast-2
  - ap-northeast-3
  - ap-northeast-2
  - ap-northeast-1
output: table         # --output: table, json or json-pretty
timeout: 5m           # --timeout; a duration with a unit (90s, 5m), 0 disables it
concurrency: 32       # --concurrency; profile and region searches running at once, 1 or more
stats: false          # --stats; print the run stats on stderr after the results
accounts: {}          # account ID -> name for the Owner column; see Account names
org-profile: ""       # --org-profile; profile that lists the organization's account names (opt-in)
show:
  empty: false        # --show-empty
  tags: false         # --show-tags
  tags.keys: []       # --show-tags-keys; non-empty implies show.tags

# Per command: the --sort default and the command's other settings
ec2:
  sort: name
eni:
  sort: id
  no-instance-name: false
ebs:
  sort: id
  no-instance-name: false
vpc:
  sort: name
subnet:
  sort: name
s3:
  sort: name
  regex: false
s3obj:
  sort: key
  regex: false
  max-keys: 10000
  max-buckets: 20
rds:
  sort: id
  regex: false
rds-cluster:
  sort: id
  regex: false
org:
  sort: name
cloudfront:
  sort: id
  regex: false
cloudwan:
  routes:
    sort: segment
  bgp:
    sort: segment
  attachments:
    sort: segment
dx:
  gateways:
    sort: gateway
tgw:
  routes:
    sort: route-table
  attachments:
    sort: name
    propagations: false
```

- **`all-regions`** is the list `--regions all` expands to.
- **`all-profiles`** is the list `--profiles all` expands to. When it is empty or missing,
  `--profiles all` uses every `[default]` and `[profile ...]` section of the AWS config file
  (`AWS_CONFIG_FILE`, or `~/.aws/config`). Set it when that file holds profiles you do not want to
  search, such as several privilege variants per account or MFA source profiles. Each entry must
  exist in the AWS config file.
- Each command with `--all` also has an `all` key (`ec2.all`, `vpc.all`, ...), left out above:
  it mirrors `--all`.
- The flags that delete (`cleanup --apply`, `--confirm-all`) have no key: the config file can
  never turn deleting on.

## Several config files

When the accounts are split, for example by permission level (admin, regular user) and by
landing zone (legacy, LZ2), keep one config file per combination in `~/.awss/`. Each has its own
`all-profiles`, `accounts` and defaults, so `--profiles all` stays inside one landing zone and one
permission level.

```text
~/.awss/config.yaml             # the default
~/.awss/devops-lz2.yaml
~/.awss/devops-legacy.yaml
~/.awss/godpowers-lz2.yaml
```

Pick one by **name**: a `--config` value with no `/` and no `.yaml` or `.yml` extension is read as
`~/.awss/<name>.yaml`. Any other value is a path.

```bash
awss --config devops-lz2 vpc --all --profiles all     # ~/.awss/devops-lz2.yaml
awss --config ./team.yaml vpc --all                   # a path

# Every awss command of this shell session uses devops-lz2; --config still wins
export AWSS_CONFIG=devops-lz2
awss vpc --all --profiles all
```

- `AWSS_CONFIG` takes a name or a path too. A leading `~/` is the home directory, also inside the
  variable.
- A config asked for by name or path must exist: a missing name fails and lists the configs
  available, so a mistyped `AWSS_CONFIG` never falls back to the default silently. Only the
  default `~/.awss/config.yaml` may be missing.
- `--config <TAB>` completes the names in `~/.awss/`, and YAML file names once the value looks
  like a path (it has a `/`, or starts with `.` or `~`).

## Account names

`vpc`, `subnet`, `eni`, `cloudwan routes`, `cloudwan bgp`, `cloudwan attachments`, `dx gateways`,
`tgw routes` and `tgw attachments` show the owner name (JSON `owner_name`, sort field
`owner-name`) next to **Owner ID**, in its own **Owner** column or on the line under the ID. It
matters in a shared VPC, where the owner is usually a network account.

The names come from the `accounts` map of the config file, from account ID to name, with no AWS
call:

```yaml
accounts:
  "123456789012": network-prd
  "012345678901": Shared-Services
```

- Quote the IDs: an unquoted ID is read as a number and loses its leading zeros (awss restores
  them, since account IDs have 12 digits).
- An entry that is not an account ID, or has no name, is skipped with a warning on stderr. An ID
  listed twice is a YAML error: the config file does not load.
- An account not in the map leaves **Owner** empty. Profile names of the AWS config file are not
  used: a profile name such as `admins-network-prd` names a role in an account, not the account.

**Names from AWS Organizations (opt-in).** `--org-profile <profile>`, or `org-profile:` in the
config file, makes the commands that show the owner name call `organizations:ListAccounts` once
per run with that profile and name every account of the organization:

```bash
awss subnet --all --profiles member-account --org-profile org-management
```

- The `accounts` map wins: the organization only names the accounts the map does not.
- It is off by default: it adds a call and needs a permission most users do not have.
- If the call fails, the run goes on with the names of the `accounts` map, and one warning goes to
  stderr. The search results are unaffected. The call is bounded by `--timeout`.
