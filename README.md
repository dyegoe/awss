# awss

Search AWS resources across many accounts and regions at once.

![awss searching three accounts in two regions, finding who has an IP, and printing JSON for jq](docs/demo/demo.gif)

awss (AWS Search) runs one search per AWS profile and region, all in parallel, and prints the
results as one table, or as JSON for `jq`. It answers questions such as *which instance has this
IP?* or *which route does traffic to this CIDR take?* across a whole AWS Organization in seconds,
without opening the console account by account.

## Why awss

- **Every account and region in one command.** `--profiles all --regions all` searches about
  2,500 profile × region pairs in parallel; a failing account reports its own error and the rest
  are printed.
- **One output for everything.** The same table and the same JSON shape for EC2, ENIs, EBS, VPCs,
  subnets, S3, RDS, Organizations and CloudFront, with account names next to account IDs.
- **Network troubleshooting.** Find a CIDR in the route tables of AWS Cloud WAN and Transit
  Gateway, see the BGP routes before the routing policies, and what Direct Connect advertises to
  the data centres.
- **Safe cleanup.** `awss cleanup` deletes the default VPCs and the DHCP options sets no VPC uses,
  and only shows its plan unless you add `--apply`.
- **Made for LLMs too.** `awss skill` teaches an AI agent (Claude Code, GitHub Copilot,
  Antigravity) to use awss, and every `--help` lists the result fields and worked examples.

## Install

Download the archive for your platform (Linux and macOS, amd64 and arm64) from the
[releases](https://github.com/dyegoe/awss/releases) page, check it against the release's
checksums, and put `awss` on your `PATH`. The steps, for the latest release:

```bash
# The latest release, and your platform: OS linux or darwin, ARCH amd64 or arm64
VERSION=$(basename "$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://github.com/dyegoe/awss/releases/latest)")
OS=linux ARCH=amd64

base="https://github.com/dyegoe/awss/releases/download/${VERSION}"
curl -fsSLO "${base}/awss-${VERSION}-${OS}-${ARCH}.tar.gz"
curl -fsSLO "${base}/awss-${VERSION}-checksums.txt"

# Check the archive: it prints OK. On macOS, use shasum -a 256 -c - instead of sha256sum -c -
grep "awss-${VERSION}-${OS}-${ARCH}.tar.gz" "awss-${VERSION}-checksums.txt" | sha256sum -c -

tar -xzf "awss-${VERSION}-${OS}-${ARCH}.tar.gz" awss
sudo mv awss /usr/local/bin/
```

Releases up to v0.16.0 have a `.md5` file per archive instead of the checksums file.

Or install with Go (`awss --version` then reports `dev`):

```bash
go install github.com/dyegoe/awss@latest
```

Or build from source, which injects the version from the git tag:

```bash
git clone https://github.com/dyegoe/awss.git
cd awss
make build
cp awss /usr/local/bin
```

## Quick start

awss uses your AWS CLI profiles and never logs in: log in first (`aws sso login`, or your
credential helper such as Granted). Then search:

```bash
# Every VPC of one profile in two regions
awss vpc --all --profiles dev --regions eu-west-1,us-east-1

# The same, for every profile of ~/.aws/config, as JSON
awss vpc --all --profiles all --regions all --output json
```

[Setting up awss](docs/configuration.md) covers the IAM permissions and the config file
(`~/.awss/config.yaml`), which sets your default profiles, regions and account names.

## Examples

```bash
# Who has the IP 10.20.1.5, in any account and region?
awss eni --private-ips 10.20.1.5 --profiles all --regions all

# Which route does traffic to 10.20.1.5 take in the prod segment of Cloud WAN?
awss cloudwan routes --profile network --cidrs 10.20.1.5 --match longest --segments prod

# Cloud WAN sends it to a Transit Gateway route table: which VPC holds it?
awss tgw routes --profile network --regions eu-central-1 --cidrs 10.20.1.5 --match longest

# Every PostgreSQL 13 instance, everywhere
awss rds --engines postgres --engine-versions '13*' --profiles all --regions all

# What would deleting the default VPCs of one account remove, and what blocks it? (changes nothing)
awss cleanup default-vpc --profiles sandbox --regions all
```

Every command's `--help` has more examples, and ends with the fields of its result.

## Commands

| Area | Command | What it finds |
| --- | --- | --- |
| Compute | [`awss ec2`](docs/commands/ec2.md) | EC2 instances, by name, tag, state, IP, volume or CIDR |
| | [`awss eni`](docs/commands/eni.md) | Network interfaces: who owns an IP, in a shared VPC too |
| | [`awss ebs`](docs/commands/ebs.md) | EBS volumes, attached or not |
| Network | [`awss vpc`](docs/commands/vpc.md) | VPCs, by CIDR block, name or owner |
| | [`awss subnet`](docs/commands/subnet.md) | Subnets, with their free IPs |
| Storage | [`awss s3`](docs/commands/s3.md) | S3 buckets, by name pattern |
| | [`awss s3obj`](docs/commands/s3obj.md) | Objects (keys) inside buckets, by key pattern |
| Databases | [`awss rds`](docs/commands/rds.md) | RDS DB instances, by engine and version |
| | [`awss rds-cluster`](docs/commands/rds-cluster.md) | Aurora and Multi-AZ DB clusters |
| Accounts | [`awss org`](docs/commands/org.md) | The accounts of the AWS Organization |
| Edge | [`awss cloudfront`](docs/commands/cloudfront.md) | CloudFront distributions, by domain or origin |
| Routing | [`awss cloudwan routes`](docs/commands/cloudwan-routes.md) | A CIDR in the Cloud WAN route tables, and where it points |
| | [`awss cloudwan bgp`](docs/commands/cloudwan-bgp.md) | The BGP routes before the routing policies, and whether each was installed |
| | [`awss cloudwan attachments`](docs/commands/cloudwan-attachments.md) | What is attached to which Cloud WAN segment |
| | [`awss dx gateways`](docs/commands/dx-gateways.md) | Direct Connect gateways and the prefixes they advertise |
| | [`awss tgw routes`](docs/commands/tgw-routes.md) | A CIDR in the Transit Gateway route tables, and its attachment |
| | [`awss tgw attachments`](docs/commands/tgw-attachments.md) | Transit Gateway attachments, with their route tables |
| Cleanup | [`awss cleanup default-vpc`](docs/commands/cleanup-default-vpc.md) | Deletes the default VPCs with no workload (a plan unless `--apply`) |
| | [`awss cleanup dhcp-options`](docs/commands/cleanup-dhcp-options.md) | Deletes the DHCP options sets no VPC uses (a plan unless `--apply`) |
| Agents | [`awss skill`](docs/commands/skill.md) | Prints the agent skill for LLMs |

## Documentation

- [Setting up awss](docs/configuration.md): requirements, IAM permissions, the config file,
  several config files, account names.
- [Using awss](docs/usage.md): profiles and regions, filters, output, timeouts, errors, run stats,
  shell completion, the agent skill.
- [Command reference](docs/commands/README.md): every command, with its flags, examples and
  fields, and the [global flags](docs/commands/global-flags.md).

## Contributing

Contributions are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md), and
[the docs for contributors](docs/README.md#contributing).

## License

[Apache 2.0](LICENSE)
