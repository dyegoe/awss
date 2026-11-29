# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),

## [0.24.1](https://github.com/dyegoe/awss/compare/v0.24.0...v0.24.1) (2026-11-29)


### Bug Fixes

* find the latest release in the README install steps ([#300](https://github.com/dyegoe/awss/issues/300)) ([#301](https://github.com/dyegoe/awss/issues/301)) ([161c6d5](https://github.com/dyegoe/awss/commit/161c6d5620bee463a03c666ad6d5346e9596d2c7))

## [0.24.0](https://github.com/dyegoe/awss/compare/v0.23.0...v0.24.0) (2026-11-29)


### Features

* **cmd:** add awss skill, an agent skill for LLMs ([#281](https://github.com/dyegoe/awss/issues/281)) ([#286](https://github.com/dyegoe/awss/issues/286)) ([f143484](https://github.com/dyegoe/awss/commit/f143484d05c3ecd0a7ff12bf87de0b15544d4f1e))
* **cmd:** end every --help with a Fields section ([#280](https://github.com/dyegoe/awss/issues/280)) ([#285](https://github.com/dyegoe/awss/issues/285)) ([6121a84](https://github.com/dyegoe/awss/commit/6121a84cb8805f65978f4bb4bf91c009d4743aa6))


### Bug Fixes

* **cmd:** print each flag's example once in --help ([#279](https://github.com/dyegoe/awss/issues/279)) ([#283](https://github.com/dyegoe/awss/issues/283)) ([4eeb137](https://github.com/dyegoe/awss/commit/4eeb137450798ee956888b2377c62e673b499879))

## [0.23.0](https://github.com/dyegoe/awss/compare/v0.22.2...v0.23.0) (2026-11-18)


### Features

* **search/tgw:** add --propagations to tgw attachments ([#263](https://github.com/dyegoe/awss/issues/263)) ([#266](https://github.com/dyegoe/awss/issues/266)) ([f2c3904](https://github.com/dyegoe/awss/commit/f2c3904bedc4913c1b1006c0d15f360909a8ed15))
* **search/tgw:** add tgw attachments with the associated route table ([#259](https://github.com/dyegoe/awss/issues/259)) ([#262](https://github.com/dyegoe/awss/issues/262)) ([118fe13](https://github.com/dyegoe/awss/commit/118fe13ca45b5384ded2aacb54724e8729af4d6b))
* **search/tgw:** show the associated route table of each attachment ([#258](https://github.com/dyegoe/awss/issues/258)) ([#260](https://github.com/dyegoe/awss/issues/260)) ([c4d7023](https://github.com/dyegoe/awss/commit/c4d7023f5b136677909300ba3aa6589b4e22ddb9))

## [0.22.2](https://github.com/dyegoe/awss/compare/v0.22.1...v0.22.2) (2026-11-17)


### Bug Fixes

* **search/cloudwan:** sort cloudwan bgp --sort installed by yes, no, none ([#255](https://github.com/dyegoe/awss/issues/255)) ([#256](https://github.com/dyegoe/awss/issues/256)) ([ac7560e](https://github.com/dyegoe/awss/commit/ac7560e51081fe7b9579db764468087eeeeef2e1))

## [0.22.1](https://github.com/dyegoe/awss/compare/v0.22.0...v0.22.1) (2026-11-17)


### Bug Fixes

* **search:** stack IDs and names so the network tables fit the terminal ([#250](https://github.com/dyegoe/awss/issues/250)) ([#251](https://github.com/dyegoe/awss/issues/251)) ([1f1646d](https://github.com/dyegoe/awss/commit/1f1646d58705eefd12eb8416cf0feb379640085d))

## [0.22.0](https://github.com/dyegoe/awss/compare/v0.21.0...v0.22.0) (2026-11-17)


### Features

* **search/cloudwan:** add awss cloudwan bgp, the BGP routes before the policies ([#243](https://github.com/dyegoe/awss/issues/243)) ([a15c9fc](https://github.com/dyegoe/awss/commit/a15c9fc620426b771433c244c4cceb76bc3f5d7b))
* **search/cloudwan:** add awss cloudwan routes and attachments ([#237](https://github.com/dyegoe/awss/issues/237)) ([#241](https://github.com/dyegoe/awss/issues/241)) ([344566a](https://github.com/dyegoe/awss/commit/344566af20623e5a98d637ca04d671b4b754e642))
* **search/cloudwan:** installed column in cloudwan bgp, CIDR-aware sort, short next hop names ([#244](https://github.com/dyegoe/awss/issues/244)) ([#245](https://github.com/dyegoe/awss/issues/245)) ([be8395c](https://github.com/dyegoe/awss/commit/be8395cd061b91f1b30d3cd07f24ecfb8e9be395))
* **search/dxgw:** add awss dx gateways, the Direct Connect gateways and their allowed prefixes ([#246](https://github.com/dyegoe/awss/issues/246)) ([d4d5c2a](https://github.com/dyegoe/awss/commit/d4d5c2ae2268f56ccabcd815b096c5c4ade19923))
* **search/tgw:** add awss tgw routes, find a CIDR in the Transit Gateway route tables ([#240](https://github.com/dyegoe/awss/issues/240)) ([#247](https://github.com/dyegoe/awss/issues/247)) ([6f6e913](https://github.com/dyegoe/awss/commit/6f6e913a65c821f7a43026d43dd6b39638070674))

## [0.21.0](https://github.com/dyegoe/awss/compare/v0.20.0...v0.21.0) (2026-11-04)


### Features

* **cleanup/defaultvpc:** add awss cleanup default-vpc, all or nothing, a preview unless --apply ([#230](https://github.com/dyegoe/awss/issues/230)) ([#231](https://github.com/dyegoe/awss/issues/231)) ([cc0efe7](https://github.com/dyegoe/awss/commit/cc0efe7a3ddd0cc1325dfdc1035434e0c8b8eb2e))
* **cleanup/dhcpoptions:** add awss cleanup dhcp-options, delete the DHCP options sets no VPC uses ([#232](https://github.com/dyegoe/awss/issues/232)) ([#234](https://github.com/dyegoe/awss/issues/234)) ([05a9603](https://github.com/dyegoe/awss/commit/05a9603b24d35895182f28b39235517fe12f114e))
* **cmd:** named config files with --config &lt;name&gt; and AWSS_CONFIG ([#235](https://github.com/dyegoe/awss/issues/235)) ([#236](https://github.com/dyegoe/awss/issues/236)) ([b2b5215](https://github.com/dyegoe/awss/commit/b2b52156b61e82b4e05e7ed14742203e9c6f0a3f))

## [0.20.0](https://github.com/dyegoe/awss/compare/v0.19.0...v0.20.0) (2026-11-01)


### Features

* **cmd:** complete the values of every flag, and no file names for free-text flags ([#227](https://github.com/dyegoe/awss/issues/227)) ([#228](https://github.com/dyegoe/awss/issues/228)) ([6ebd4a1](https://github.com/dyegoe/awss/commit/6ebd4a101ea64dd213965f9b70d0b513e32044a8))
* **cmd:** no file completion and an Active Help hint after a search command ([#225](https://github.com/dyegoe/awss/issues/225)) ([#226](https://github.com/dyegoe/awss/issues/226)) ([4313539](https://github.com/dyegoe/awss/commit/4313539c6269a1f762e275246e725733db4dd552))

## [0.19.0](https://github.com/dyegoe/awss/compare/v0.18.0...v0.19.0) (2026-10-29)


### Features

* **cmd:** complete the values of --sort, --output and org --statuses ([#222](https://github.com/dyegoe/awss/issues/222)) ([#223](https://github.com/dyegoe/awss/issues/223)) ([67cdfe6](https://github.com/dyegoe/awss/commit/67cdfe6eb8b23f480b7f697af764bb5c6e5ee111))

## [0.18.0](https://github.com/dyegoe/awss/compare/v0.17.0...v0.18.0) (2026-10-29)


### Features

* **cmd:** accept --profile and --region as --profiles and --regions ([#215](https://github.com/dyegoe/awss/issues/215)) ([#216](https://github.com/dyegoe/awss/issues/216)) ([cc43e01](https://github.com/dyegoe/awss/commit/cc43e01a2139682ac2d70d55333849711e2a5389))
* **search/cloudfront:** search CloudFront distributions ([#218](https://github.com/dyegoe/awss/issues/218)) ([#219](https://github.com/dyegoe/awss/issues/219)) ([7c9ea72](https://github.com/dyegoe/awss/commit/7c9ea726973b22e594eb836a4839e63a8fd4f7a6))

## [0.17.0](https://github.com/dyegoe/awss/compare/v0.16.1...v0.17.0) (2026-10-29)


### Features

* **search/ebs:** add volume creation date to the JSON output ([#207](https://github.com/dyegoe/awss/issues/207)) ([#211](https://github.com/dyegoe/awss/issues/211)) ([583424a](https://github.com/dyegoe/awss/commit/583424a404c2c7fa7c28fd2ba2434fdb00e0d329))
* **search/ec2:** add an estimated creation date to the JSON output ([#208](https://github.com/dyegoe/awss/issues/208)) ([#212](https://github.com/dyegoe/awss/issues/212)) ([07ffb3b](https://github.com/dyegoe/awss/commit/07ffb3b660d4f7ea8e0551652dcf4d8d1559d4e3))
* **search/rds:** add creation date and license model to the JSON output ([#205](https://github.com/dyegoe/awss/issues/205)) ([#209](https://github.com/dyegoe/awss/issues/209)) ([a224f00](https://github.com/dyegoe/awss/commit/a224f009dfa4072a8ccf3692f7529e3ca5da52b7))
* **search/rdscluster:** add creation date to the JSON output ([#206](https://github.com/dyegoe/awss/issues/206)) ([#210](https://github.com/dyegoe/awss/issues/210)) ([2aff7db](https://github.com/dyegoe/awss/commit/2aff7db6d8bd288fee4f49edbf96a1ea12af87cd))

## [0.16.1](https://github.com/dyegoe/awss/compare/v0.16.0...v0.16.1) (2026-10-13)


### Bug Fixes

* **search:** drop IDs AWS reports as not found and ask again ([#200](https://github.com/dyegoe/awss/issues/200)) ([#203](https://github.com/dyegoe/awss/issues/203)) ([885a076](https://github.com/dyegoe/awss/commit/885a0764efe066cc5fd4f485c52661bbee650406))

## [0.16.0](https://github.com/dyegoe/awss/compare/v0.15.0...v0.16.0) (2026-10-10)


### Features

* **search/org:** list the accounts of the AWS Organization, and --org-profile account names ([#186](https://github.com/dyegoe/awss/issues/186)) ([#195](https://github.com/dyegoe/awss/issues/195)) ([21ed3fe](https://github.com/dyegoe/awss/commit/21ed3fe9993843041bc4c742348985e539358e67))
* **search/rdscluster:** search RDS DB clusters ([#188](https://github.com/dyegoe/awss/issues/188)) ([#197](https://github.com/dyegoe/awss/issues/197)) ([6bbc0dc](https://github.com/dyegoe/awss/commit/6bbc0dc154eab46f4cfd079fce578ee645b7eddb))
* **search/rds:** search RDS DB instances ([#187](https://github.com/dyegoe/awss/issues/187)) ([#196](https://github.com/dyegoe/awss/issues/196)) ([60b5a46](https://github.com/dyegoe/awss/commit/60b5a460145899935c4500976d4efeaec3d86ae3))
* **search:** report failed searches after every run, and run stats with --stats ([#185](https://github.com/dyegoe/awss/issues/185)) ([#194](https://github.com/dyegoe/awss/issues/194)) ([9046c68](https://github.com/dyegoe/awss/commit/9046c689299f46601b84c62b8573f440641962bb))
* **search:** show account names from the accounts map next to the Owner ID ([#184](https://github.com/dyegoe/awss/issues/184)) ([#193](https://github.com/dyegoe/awss/issues/193)) ([0c8d4f9](https://github.com/dyegoe/awss/commit/0c8d4f9f114f503550ddae763d6e61da8fdaa422))


### Bug Fixes

* **common:** skip EC2 tags with a nil key and use the SDK's string helpers ([#183](https://github.com/dyegoe/awss/issues/183)) ([#191](https://github.com/dyegoe/awss/issues/191)) ([55921b1](https://github.com/dyegoe/awss/commit/55921b1af2e2487f71dd2349271c3d7a0bfe89e2))

## [0.15.0](https://github.com/dyegoe/awss/compare/v0.14.0...v0.15.0) (2026-10-08)


### Features

* **search/s3obj:** accept bucket glob patterns, capped by --max-buckets ([#152](https://github.com/dyegoe/awss/issues/152)) ([#179](https://github.com/dyegoe/awss/issues/179)) ([398c422](https://github.com/dyegoe/awss/commit/398c4228507356fe472c723aee88e8aace58c6d0))
* **search:** add --timeout so a stalled profile or region cannot block the run ([#142](https://github.com/dyegoe/awss/issues/142)) ([#164](https://github.com/dyegoe/awss/issues/164)) ([d747ef6](https://github.com/dyegoe/awss/commit/d747ef64f9d9ae86e71977ad162f77b09005adad))
* **search:** bound the profile x region fan-out with --concurrency ([#178](https://github.com/dyegoe/awss/issues/178)) ([#182](https://github.com/dyegoe/awss/issues/182)) ([93aa986](https://github.com/dyegoe/awss/commit/93aa986714a03a22974b5f7ba50b3e06179c6b14))


### Bug Fixes

* **cmd:** report an unreadable --config path instead of panicking ([#174](https://github.com/dyegoe/awss/issues/174)) ([ae170ea](https://github.com/dyegoe/awss/commit/ae170eaf70e283fbbc904b9a7708e618e5780b44))
* **common:** read profiles from AWS_CONFIG_FILE like the AWS SDK ([#168](https://github.com/dyegoe/awss/issues/168)) ([dbef9c3](https://github.com/dyegoe/awss/commit/dbef9c34d875edb99425e2f975e01a65138d9a66))
* **search:** remove the WhoAmI pre-authentication step ([#143](https://github.com/dyegoe/awss/issues/143)) ([#166](https://github.com/dyegoe/awss/issues/166)) ([f7ce7be](https://github.com/dyegoe/awss/commit/f7ce7bea6e7372deb4670a0976acb62a3f08be47))

## [0.14.0](https://github.com/dyegoe/awss/compare/v0.13.0...v0.14.0) (2026-10-06)


### Features

* **search/ec2:** match --cidrs by IP range, including secondary ENIs ([#128](https://github.com/dyegoe/awss/issues/128)) ([#139](https://github.com/dyegoe/awss/issues/139)) ([58a05c1](https://github.com/dyegoe/awss/commit/58a05c17417615adba6a0a36bc674cc8da5712ae))
* **search/eni:** show and filter ENIs by owner account ([#135](https://github.com/dyegoe/awss/issues/135)) ([278ab8e](https://github.com/dyegoe/awss/commit/278ab8ee2980ea66f3f1debbaaf9f003c382615e))
* **search/eni:** show and filter ENIs by owner account ([#135](https://github.com/dyegoe/awss/issues/135)) ([9e37a64](https://github.com/dyegoe/awss/commit/9e37a6485907d802c09d8ca729ef4ae88e1fcc29))
* **search/s3:** show bucket tags with --show-tags ([#127](https://github.com/dyegoe/awss/issues/127)) ([#138](https://github.com/dyegoe/awss/issues/138)) ([687156c](https://github.com/dyegoe/awss/commit/687156c9ba37ed878ce40f8c5bc7229fb92be4e4))

## [0.13.0](https://github.com/dyegoe/awss/compare/v0.12.0...v0.13.0) (2026-10-05)


### Features

* **cmd:** add all-profiles config key to scope --profiles all ([#131](https://github.com/dyegoe/awss/issues/131)) ([#133](https://github.com/dyegoe/awss/issues/133)) ([0b2fc4a](https://github.com/dyegoe/awss/commit/0b2fc4a23ae13f98533a8f6e37d0ad2d56096cad))


### Bug Fixes

* **search:** do not abort the run when pre-authentication fails ([#130](https://github.com/dyegoe/awss/issues/130)) ([#132](https://github.com/dyegoe/awss/issues/132)) ([b11ed22](https://github.com/dyegoe/awss/commit/b11ed224121a750be64fe3b6342f78930069afb2))

## [0.12.0](https://github.com/dyegoe/awss/compare/v0.11.0...v0.12.0) (2026-09-09)


### Features

* **search/ec2:** add --cidrs to search instances by subnet or VPC CIDR ([#82](https://github.com/dyegoe/awss/issues/82)) ([#123](https://github.com/dyegoe/awss/issues/123)) ([c62c571](https://github.com/dyegoe/awss/commit/c62c571495aa59be83e642cec6be28d60d20d9d0))
* **search/ec2:** show attached volumes and add --volume-ids filter ([#72](https://github.com/dyegoe/awss/issues/72)) ([#117](https://github.com/dyegoe/awss/issues/117)) ([b02b888](https://github.com/dyegoe/awss/commit/b02b888c0a9c99b276d0f7dafbf5e9981c75ba21))
* **search/s3:** add S3 bucket search command ([#23](https://github.com/dyegoe/awss/issues/23)) ([#124](https://github.com/dyegoe/awss/issues/124)) ([3a202f7](https://github.com/dyegoe/awss/commit/3a202f702734c5c87c71efda507ebf7856087266))
* **search/s3obj:** add S3 object search command ([#23](https://github.com/dyegoe/awss/issues/23)) ([#125](https://github.com/dyegoe/awss/issues/125)) ([74b38c9](https://github.com/dyegoe/awss/commit/74b38c95ef94bd03c75d54a01954244ca9a59ca3))
* **search/subnet:** add subnet search command ([#79](https://github.com/dyegoe/awss/issues/79)) ([#122](https://github.com/dyegoe/awss/issues/122)) ([35cad04](https://github.com/dyegoe/awss/commit/35cad0450076e5db5fc24a1dbc6b669778a48dbb))
* **search/vpc:** add VPC search command ([#78](https://github.com/dyegoe/awss/issues/78)) ([#121](https://github.com/dyegoe/awss/issues/121)) ([fc67b71](https://github.com/dyegoe/awss/commit/fc67b71b2ca82c7101f6243eb1a69ace5efaae8d))

## [0.11.0](https://github.com/dyegoe/awss/compare/v0.10.0...v0.11.0) (2026-08-28)


### Features

* **common:** add --show-tags-keys to restrict tags shown in table output ([#114](https://github.com/dyegoe/awss/issues/114)) ([da2eb09](https://github.com/dyegoe/awss/commit/da2eb0907af2fb730858cbb839678754c72602d8)), closes [#51](https://github.com/dyegoe/awss/issues/51)

## [0.10.0](https://github.com/dyegoe/awss/compare/v0.9.0...v0.10.0) (2026-08-27)


### Features

* **release:** adopt commitizen for conventional commits and semver bumps ([#107](https://github.com/dyegoe/awss/issues/107)) ([652a136](https://github.com/dyegoe/awss/commit/652a1367d7ae317dd6383782e3880bcdb5dc0fbe))

## [v0.9.0] - 2026-08-15

<!-- markdownlint-disable MD024 -->
### Changed

- `--profiles` and `--regions` are now optional. When omitted, credentials resolve via the AWS SDK's own chain (`AWS_PROFILE`, static `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` env vars, or the `default` profile) instead of requiring `~/.aws/config` to exist, and the region falls back to `AWS_REGION`/`AWS_DEFAULT_REGION` before `us-east-1`. [#106](https://github.com/dyegoe/awss/pull/106)

<!-- markdownlint-disable MD024 -->
### Fixed

- `GetAwsProfiles` now matches the bare `[default]` section used by real `~/.aws/config` files, so explicit `--profiles default` works against a normal config file. [#106](https://github.com/dyegoe/awss/pull/106)

## [v0.8.0] - 2026-03-28

<!-- markdownlint-disable MD024 -->
### Added

- Initial support for EBS volumes search with the new `ebs` command, dedicated filters, and sort fields. [#73](https://github.com/dyegoe/awss/issues/73) [#104](https://github.com/dyegoe/awss/pull/104)
- `--all` flag support for EC2, ENI, and EBS commands to run searches without filters. [#101](https://github.com/dyegoe/awss/pull/101) [#104](https://github.com/dyegoe/awss/pull/104)
- `--no-instance-name` flag to skip instance name lookup on ENI and EBS searches for faster execution. [#77](https://github.com/dyegoe/awss/issues/77) [#103](https://github.com/dyegoe/awss/pull/103) [#104](https://github.com/dyegoe/awss/pull/104)
- CI smoke test to verify `--version` is correctly injected at build time. [#96](https://github.com/dyegoe/awss/issues/96) [#102](https://github.com/dyegoe/awss/pull/102)

<!-- markdownlint-disable MD024 -->
### Changed

- Refactored command execution to a shared `runSearch` flow and consolidated filter validation behavior.
- Refactored resource result structs to use shared `common.BaseResults` and context-aware `Search(ctx context.Context)` implementations. [#100](https://github.com/dyegoe/awss/pull/100)
- Improved ENI and EBS instance name resolution by batching lookups instead of per-item calls. [#100](https://github.com/dyegoe/awss/pull/100) [#104](https://github.com/dyegoe/awss/pull/104)
- Updated CI and local checks to `golangci-lint` v2 and simplified pre-commit hooks/workflows. [#98](https://github.com/dyegoe/awss/issues/98) [#99](https://github.com/dyegoe/awss/issues/99) [#100](https://github.com/dyegoe/awss/pull/100) [#103](https://github.com/dyegoe/awss/pull/103)
- Updated project documentation and contribution guidance, including new code style, fix plan, and code review docs. [#98](https://github.com/dyegoe/awss/issues/98) [#100](https://github.com/dyegoe/awss/pull/100)

<!-- markdownlint-disable MD024 -->
### Fixed

- Release version mismatch risk by injecting `cmd.version` through `-ldflags` and validating it in CI. [#96](https://github.com/dyegoe/awss/issues/96) [#102](https://github.com/dyegoe/awss/pull/102)
- EBS search scalability by switching to paginated volume listing for large result sets. [#104](https://github.com/dyegoe/awss/pull/104)
- `StructToFilters` now accepts pointer-to-struct values and returns errors for non-struct inputs. [#104](https://github.com/dyegoe/awss/pull/104)

## [v0.7.3] - 2023-06-15

<!-- markdownlint-disable MD024 -->
### Added

- Initial tests for several packages. [#65](https://github.com/dyegoe/awss/issues/65)
- Tests to github actions. [#65](https://github.com/dyegoe/awss/issues/65)
- Pre-commit and improve github action [#84](https://github.com/dyegoe/awss/issues/84)

<!-- markdownlint-disable MD024 -->
### Changed

- Refactor a few functions to make them more testable. [#65](https://github.com/dyegoe/awss/issues/65)
- Refactor a few functions to make them less nested. [#65](https://github.com/dyegoe/awss/issues/65)
- Refactor a few functions to handle empty values. [#65](https://github.com/dyegoe/awss/issues/65)
- Outputs are now constants. [#83](https://github.com/dyegoe/awss/issues/83)
- Upgrade dependencies. [#75](https://github.com/dyegoe/awss/issues/75)
- Change ubuntu version to 22.04 in github actions. [#68](https://github.com/dyegoe/awss/issues/68)
- Stop looking up for `config.yaml` on the current directoy [#91](https://github.com/dyegoe/awss/issues/91)

<!-- markdownlint-disable MD024 -->
### Fixed

- Function order, since the filter were applied before all checks. [#81](https://github.com/dyegoe/awss/issues/81)
- Struct description for `cmd/ec2.go`. [#80](https://github.com/dyegoe/awss/issues/80)
- If there is no config directory `~/.awss` or file, the command does not through an error and runs with the embedded default configuration.
- Fix tests. The filters were not being compared correctly.
- Fix version on `cmd/root.go`. [#95](https://github.com/dyegoe/awss/issues/95)

## [v0.7.2] - 2022-12-12

<!-- markdownlint-disable MD024 -->
### Fixed

- Tags weren't being parsed correctly during Cobra command execution. [#63](https://github.com/dyegoe/awss/issues/63)
  - Add `common.ParseTags(tags string)` to parse tags from the command line during `RunE` execution.

## [v0.7.1] - 2022-12-11

<!-- markdownlint-disable MD024 -->
### Fixed

- Add workaround `common.WhoAmI(profile, region string)` to stop to spam Okta authentication when using `--profiles all` and/or `--all-regions`. [#60](https://github.com/dyegoe/awss/issues/60)

## [v0.7.0] - 2022-12-10

<!-- markdownlint-disable MD024 -->
### Added

- ENI support. You can now search for ENIs by id, tag, instance id, availability zone, private ips and public ips. [#20](https://github.com/dyegoe/awss/issues/20)
  - It is implemented without sorting support.

## [v0.6.0] - 2022-12-10

Although this is a minor version, it is a major change. The code was refactored to be more readable and maintainable. It is possible to add new features more easily. There is no binaries for this release. You can build it from source. Changes are carried over the next releases.

<!-- markdownlint-disable MD024 -->
### Changed

- General refactoring. The code is now more readable and maintainable. [#40](https://github.com/dyegoe/awss/issues/40)
- `--output json:pretty` is now `--output json-pretty`
- Configuration `show-empty` is now `show.empty`

<!-- markdownlint-disable MD024 -->  
### Removed

- Config short flag `-c`. Use `--config` instead.
- Table styles support. `--output table:style`.
- Configuration to define key/value and list separators. It uses the default only. `": "` and `"\n`.
- `--show-tags` as a flag from subcommands. Use `--show-tags` as a persistent flag instead.

<!-- markdownlint-disable MD024 -->
### Added

- `--show-tags` as a persistent flag. It will show column Tag on any table output if it exists.
- `show.tags` to the configuration file.
- `--tag-key` as a new filter for ec2 instances. It will filter instances by tag key.

## [v0.5.7] - 2022-12-02

<!-- markdownlint-disable MD024 -->
### Fixed

- Fix private and public ip filters. They were stricted to the primary ip. Now it is possible to search for any attached IP.

## [v0.5.6] - 2022-11-25

<!-- markdownlint-disable MD024 -->
### Changed

- Change function `mapToString` to accept 2 additional parameters: `kvSep` and `listSep` to allow customizing the separator between key and value and the separator between key-value pairs.
- Rename config file option from `sort_by` to `sort` to be consistent with the command line option.
- Rename config file option from `show_empty` to `show-empty` to be consistent with the command line option.
- Rename config file option from `all_regions` to `all-regions` to be consistent with the other options.
- Move config file option from `table_style` to `table.style`.
- Tags are now sorted by default when using `--output table`.

<!-- markdownlint-disable MD024 -->
### Added

- Add viper config for the `mapToString` parameters. You may add `separators.kv` and `separators.list` to the config file.

## [v0.5.5] - 2022-11-13

<!-- markdownlint-disable MD024 -->
### Fixed

- Fix `json:pretty` output format that was printing a single line output plus pretty json

## [v0.5.4] - 2022-11-13

<!-- markdownlint-disable MD024 -->
### Added

- Add EC2 sorting. You can sort the results by instance id, name, type, state, az, private ip and public ip. `--sort` flag.
  - You can change the default sorting field in the configuration file. `ec2.sort_by` field.
- Add EC2 `--show-tags` flag to show the tags in the output. (default: false)
  - You can change the default `--show-tags` value in the configuration file. `ec2.show_tags` field.

<!-- markdownlint-disable MD024 -->
### Changed

- Added `header` tag to the struct fields to be able to change the header name in the output table.

## [v0.5.3] - 2022-11-13

<!-- markdownlint-disable MD024 -->
### Added

- Support for different table styles. `--output table:ascii` or `--output table:unicode` (default)
- You can set default table style in the config file. `table_style: uc`

<!-- markdownlint-disable MD024 -->
### Changed

- `--output json-pretty` is now `--output json:pretty`

## [v0.5.2] - 2022-11-10

<!-- markdownlint-disable MD024 -->
### Changed

- `-z` or `--availability-zones` accepts **only** letters to represent the availability zone. It will be append to the current region. For example, if you are searching in `us-east-1` and you want to search in `us-east-1a` you can use `-z a`.

## [v0.5.1] - 2022-10-24

<!-- markdownlint-disable MD024 -->
### Changed

- Move print function to a dedicated goroutine and add communication from search to print function via a channel
- Move error to struct field

<!-- markdownlint-disable MD024 -->
### Fixed

- Fix the bug where results are overlapping when using multiple threads
- Fix function comments

## [v0.5.0] - 2022-10-24

<!-- markdownlint-disable MD024 -->
### Added

- `CHANGELOG.md` file
- `spf13/viper` dependency and enable configuration file support
- `--config` flag to specify a config file

<!-- markdownlint-disable MD024 -->
### Changed

- Package `cmd` to `commands`
- Main cobra.Command `rootCmd` to `awssCmd`
- Include configuration on `README.md`
- `--profile` flag is deprecated, use `--profiles` instead.
- `--region` flag is depracated, use `--regions` instead.
- To simplify, `--show-empty-results` flag is now `--show-empty`

## [v0.4.0] - 2022-10-18

<!-- markdownlint-disable MD024 -->
### Added

- Support for new filters
  - by instance types
  - by availability zones
  - by instance states
- Support for search using more than one filter at a time

## [v0.3.0] - 2022-10-15

<!-- markdownlint-disable MD024 -->
### Added

- Paralellism using goroutines
- `--show-empty-results` option to show empty results in the output
- Function `printResults`

<!-- markdownlint-disable MD024 -->
### Changed

- Updated `README.md`
- Use `os.Exit(1)` instead of `panic()` when an error occurs
- General refactoring on print funcitions
- General refactoring on error handling

<!-- markdownlint-disable MD024 -->
### Removed

- `Errors` field from `instances` struct

## [v0.2.4] - 2022-10-08

<!-- markdownlint-disable MD024 -->
### Removed

- `LICENSE` and `README.md` from the package.

## [v0.2.3] - 2022-10-08

<!-- markdownlint-disable MD024 -->
### Added

- Initial release
- Search AWS ec2 instances
  - by name
  - by tag
  - by instance id
  - by private ip
  - by public ip
