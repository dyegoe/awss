# The README GIF

`demo.gif`, at the top of the [README](../../README.md), shows real awss output. It is recorded
against [Moto](https://github.com/getmoto/moto), a local AWS emulator, never against real
accounts: three fake accounts (`dev`, `prod`, `network`) in two regions, with VPCs, subnets,
instances, a transit gateway, S3 buckets and an RDS instance.

Record it again when the output of the commands it shows changes.

## What is here

| File | What it is |
| --- | --- |
| `seed.sh` | Resets Moto and creates the demo resources; writes `aws-config` |
| `seed-aws-config` | The AWS config `seed.sh` starts from: Moto's dummy keys and one role per account |
| `aws-config` | Written by `seed.sh`, not committed: the temporary keys of each account, for awss |
| `awss.yaml` | The awss config of the demo: `all-profiles`, `all-regions` and the account names |
| `env.sh` | Points awss and the AWS CLI at the demo (`source docs/demo/env.sh`) |
| `demo.tape` | The VHS script: what is typed, the terminal size and the theme |
| `demo.gif` | The result |

## Record it

You need docker or podman, the AWS CLI, Go, `jq`, Chrome or Chromium, and:

- [VHS](https://github.com/charmbracelet/vhs): `go install github.com/charmbracelet/vhs@v0.10.0`
- [ttyd](https://github.com/tsl0922/ttyd), which VHS runs: the binary of its
  [releases](https://github.com/tsl0922/ttyd/releases) (1.7.7), on your `PATH`

From the repository root:

```bash
# 1. Start Moto on 127.0.0.1:5000 (podman works the same)
docker run -d --rm --name awss-moto -p 127.0.0.1:5000:5000 docker.io/motoserver/moto:5.2.5

# 2. Create the demo resources and docs/demo/aws-config
docs/demo/seed.sh

# 3. Record: the tape builds awss into docs/demo/bin and writes docs/demo/demo.gif
vhs docs/demo/demo.tape

# 4. Stop Moto: everything it held is gone
docker stop awss-moto
```

To try a command by hand instead, after step 2:

```bash
go build -o docs/demo/bin/awss . && export PATH="$PWD/docs/demo/bin:$PATH"
source docs/demo/env.sh
awss vpc --all --profiles all --regions all
```

The IDs change on every seed, and the result sets come in a different order on every run, since
the searches run in parallel.

## How the accounts work

Moto files each resource under the account of the keys that created it. `seed.sh` assumes one
role per account with Moto's dummy keys (`seed-aws-config`), writes the temporary keys of each role
to `aws-config`, and creates the resources with them. awss reads `aws-config` directly: the AWS
SDK for Go sends the AssumeRole call of a `role_arn` profile to AWS, not to the profile's
`endpoint_url`, so a role profile would not reach Moto.

## What Moto can show

Tried with Moto 5.2.5 and the seeded resources (2026-11-29):

| Command | On Moto |
| --- | --- |
| `ec2`, `eni`, `ebs`, `vpc`, `subnet` | Works, a different result per account and region |
| `s3` | Works; Moto leaves the bucket region and ARN empty |
| `rds` | Works |
| `tgw attachments` | Works |
| `tgw routes` | Fails: Moto answers `SearchTransitGatewayRoutes` with an internal error |
| `cleanup default-vpc` | Fails: Moto ignores the DryRun of `DeleteVpc` and answers `DependencyViolation`, which awss reports as an error (nothing is deleted) |
| `org`, `cloudfront`, `cloudwan`, `dx` | Not seeded: the GIF does not show them |

The [AWS Emulator](https://github.com/aws/aws-emulator) was the other candidate. It keeps one
account and one region per running emulator, so showing several accounts and regions would need
one emulator per region, and its packages need a system install; Moto runs in one container and
keeps accounts and regions apart.
