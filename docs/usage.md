# Using awss

How an awss run behaves: which profiles and regions it searches, how filters combine, what the
output looks like, and what happens when a search fails or is slow. Setting awss up is in
[Setting up awss](configuration.md); every command and flag is in the
[command reference](commands/README.md), and the flags every command takes are in
[Global flags](commands/global-flags.md).

- [Profiles and regions](#profiles-and-regions)
- [Filters](#filters)
- [Output](#output)
- [Timeout and concurrency](#timeout-and-concurrency)
- [Errors and the run report](#errors-and-the-run-report)
- [Run stats](#run-stats)
- [Shell completion](#shell-completion)
- [Agent skill](#agent-skill)

## Profiles and regions

A search command runs one search per profile and region, all in parallel: `--profiles a,b
--regions eu-west-1,us-east-1` is four searches, and the output has one result set for each.

- `--profiles` takes profiles of the AWS config file; `--profiles all` expands to the
  `all-profiles` list of the config file, or to every profile of the AWS config file when that
  list is empty (see [The config file](configuration.md#the-config-file)).
- `--regions` takes region names; `--regions all` expands to the `all-regions` list of the config
  file.
- `--profile` and `--region` work too, as in the AWS CLI: they are the same flags.
- Without `--profiles`, awss uses the AWS SDK's default resolution (`AWS_PROFILE`, environment
  credentials, or the `default` profile). Without `--regions`, it uses `AWS_REGION` or
  `AWS_DEFAULT_REGION`, else `us-east-1`. The config file can set both.
- **Global services** answer once per profile, not per region, so these commands ignore
  `--regions`: `org` (exactly one profile: one call lists the whole organization), `cloudfront`,
  `cloudwan` (Network Manager answers in `us-west-2`) and `dx` (in the region of the profile).

## Filters

- A filter takes several values, separated by commas: the values are alternatives
  (`--instance-states running,stopped`).
- Several filters combine with AND: `awss ec2 --names 'web-*' --instance-states running`.
- `--all` lists everything and cannot be combined with a filter. A command that needs a filter or
  `--all` says so.
- The wildcard `*` matches any text in most filters; each command's `--help` says which filters
  take globs. `--regex` makes the patterns of `s3`, `s3obj`, `rds`, `rds-cluster` and `cloudfront`
  Go regular expressions instead.
- Tags take the form `Key=Value1:Value2,AnotherKey=Value`: every key must match, and the values of
  one key are alternatives.

## Output

`--output` picks the format:

- **`table`** (the default): one table per profile and region, with its errors. To keep the table
  narrow, some columns hold two or three values on separate lines, such as an ID with its name
  under it; the header cell names each line. A column that only some flag fills is hidden when it
  is empty in every row.
- **`json`**: one JSON object per profile and region, one per line, with `profile`, `region`,
  `errors` (when there are any) and the rows in `data`. JSON has one field per value, and some
  fields that the table does not show.
- **`json-pretty`**: the same, indented.

Every command's `--help` ends with a **Fields** section: one line per field of the rows, with its
JSON name, its table column (or "JSON only"), its sort field and what it means. The
[command reference](commands/README.md) has the same table for each command.

- `--sort` orders the rows by one of the command's sort fields.
- `--show-empty` also prints the profiles and regions that found nothing.
- `--show-tags` adds the tags of each resource to the table; `--show-tags-keys Name,Environment`
  shows only those keys (and implies `--show-tags`). Some services need one AWS call per resource
  for its tags, so their commands fetch tags only with these flags; their `--help` says so.

With `jq`, `--output json` answers most questions in one line:

```bash
awss rds --all --output json | jq -r '.data[] | [.id, .endpoint] | @tsv'
```

## Timeout and concurrency

- `--timeout` (default `5m`) bounds the whole run. A profile and region still searching at the
  deadline is printed with the error `search timed out after <duration>` and no rows, since its
  rows could be incomplete; the profiles and regions that finished are printed as usual, and the
  command still exits 0. Use a duration with a unit (`90s`, `5m`); `0` disables the timeout. Set
  it in the config file with `timeout:`.
- `--concurrency` (default `32`) caps the profile and region searches that run at once; the
  others wait for a free slot without calling AWS. `--profiles all --regions all` over 150
  profiles is about 2,550 searches: the cap bounds the open connections, the credential lookups
  and the finished result sets waiting in memory to be printed. A search still waiting at the
  `--timeout` deadline is not started and is printed with the error
  `search did not start before the <duration> timeout`; raise `--timeout` or `--concurrency`.
  The value must be 1 or more. Set it in the config file with `concurrency:`.

## Errors and the run report

A failing profile or region (an expired SSO session, `AccessDenied`, a timeout) records its error
in its own result set, and the run goes on: the other profiles and regions are printed as usual.

When at least one search failed, awss prints one line on stderr after the results:

```text
awss: 3 of 2,550 searches failed (2 errors, 1 timed out); see the result sets marked with errors
```

"Errors" counts the result sets with an error; "timed out" counts the ones that hit `--timeout`,
including those that did not start. A clean run prints nothing extra. The line goes to stderr, so
`--output json` on stdout still parses with `jq`, and the command still exits 0.

An ID that is not in a profile or region is not an error. When `ec2`, `eni`, `ebs`, `vpc` or
`subnet` search by ID (`--ids`), awss drops the IDs AWS reports as not found
(`InvalidInstanceID.NotFound`, ...) and asks again for the rest, so a set where none of them
exist is counted as empty.

## Run stats

`--stats` (or `stats: true` in the config file) adds a summary on stderr after the results:

```text
awss stats
  elapsed        1.97s
  peak memory    146 MB
  profiles       150   regions 17   searches 2,550 (concurrency 32)
  searches       2,512 with results, 35 empty, 2 failed, 1 timed out
  resources      48,213
  API calls      2,904 (61 retries, 12 throttled)
```

- **peak memory** is the most memory the OS charged the process (`getrusage` max RSS), on Linux
  and macOS; `n/a` elsewhere.
- **searches** counts each profile and region once: `failed` has an error, `timed out` hit
  `--timeout`.
- **resources** is the rows found by the searches that did not time out.
- **API calls** counts every AWS operation called, one per call (each page of a paginated
  search is a call); **retries** are the attempts beyond the first, and **throttled** the attempts
  AWS answered with a throttling error.

## Shell completion

`awss completion zsh|bash|fish|powershell` prints a completion script. Besides commands and flag
names, it completes the values of these flags, one item after another in a comma list:

| Flag | Values |
| --- | --- |
| `--sort` | the sort fields of that command |
| `--output` | `json`, `json-pretty`, `table` |
| `--profiles`, `--org-profile` | the profiles of the AWS config file, and `all` for `--profiles` |
| `--regions` | the `all-regions` list of the config file (or its default), and `all` |
| `--config` | the config names in `~/.awss/`, or YAML file names for a path |
| `-z` / `--availability-zones` | the zone letters `a` to `f` |
| `ec2 --instance-states` | the EC2 instance states, such as `running`, `stopped` |
| `ebs --statuses`, `ebs --volume-types` | the EBS volume states and types |
| `vpc --states`, `subnet --states` | the VPC and subnet states |
| `ebs --encrypted`, `vpc --default`, `subnet --default-for-az`, `subnet --public-ip-on-launch` | `true`, `false` |
| `org --statuses` | the account statuses |

The other flags take free text (IDs, names, tags, CIDRs, numbers), and `<TAB>` after them offers
nothing rather than file names. Completion never calls AWS.

```bash
# zsh: load it in every new shell
echo 'source <(awss completion zsh)' >> ~/.zshrc

# bash (needs the bash-completion package)
echo 'source <(awss completion bash)' >> ~/.bashrc
```

Then `awss rds --sort <TAB>` lists `az class cluster engine id status version vpc`.

The search commands take no arguments, only flags, and the shell lists flag names once a `-` is
typed. So `awss ec2 <TAB>` offers no file names. In bash and zsh it shows a hint instead:
`ec2 takes no arguments; type - and press TAB to see its flags`. Set `AWSS_ACTIVE_HELP=0` to
hide the hint, or `COBRA_ACTIVE_HELP=0` to hide it for every Cobra-based tool.

## Agent skill

`awss skill` prints an agent skill: a `SKILL.md` file in the Agent Skills format that teaches an
LLM in an agent harness (Claude Code, GitHub Copilot, Antigravity...) how to use awss. It tells
the LLM to read `awss <command> --help` before using a flag, to use `--output json` with `jq`, to
check the errors of every profile and region, how to choose `--config`, `--profiles` and
`--regions` (and to ask, or say so before an org-wide search), and never to add `--apply` to a
cleanup on its own. It lists the commands of the installed binary and maps common questions
(which route an IP takes, who owns an IP) to commands.

`--dir <path>` writes it to `<path>/awss/SKILL.md` instead, creating the folders and replacing an
older copy:

```bash
awss skill --dir ~/.claude/skills           # Claude Code (GitHub Copilot reads this folder too)
awss skill --dir ~/.gemini/config/skills    # Antigravity
```

The skill matches the binary that wrote it: run the command again after upgrading awss. It needs
no config file and no AWS credentials. See [`awss skill`](commands/skill.md).
