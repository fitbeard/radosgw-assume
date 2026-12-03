# Changelog

## [3.0.0](https://github.com/fitbeard/radosgw-assume/compare/v2.1.1...v3.0.0) (2026-12-03)


### ⚠ BREAKING CHANGES

* require profile selection through flag ([#76](https://github.com/fitbeard/radosgw-assume/issues/76))

### Features

* add authenticated shell command ([#80](https://github.com/fitbeard/radosgw-assume/issues/80)) ([0b7f8c8](https://github.com/fitbeard/radosgw-assume/commit/0b7f8c843b68ce32a104e100e2824c50b53c03e7))
* add AWS credential_process command ([#87](https://github.com/fitbeard/radosgw-assume/issues/87)) ([1a3bd1b](https://github.com/fitbeard/radosgw-assume/commit/1a3bd1bbf2e40cfa3ea4116c2c00e75bfa87e9d8))
* add bash, zsh, and fish shell completions with dynamic profiles ([#169](https://github.com/fitbeard/radosgw-assume/issues/169)) ([d9563e4](https://github.com/fitbeard/radosgw-assume/commit/d9563e4aceb16f1fc9000ff5cfa37327fc9f5a5b))
* add brew release ([4ab6fc3](https://github.com/fitbeard/radosgw-assume/commit/4ab6fc3486fd58644c7dc583e82ca0e015f41860))
* add configurable browser callback port and auth timeout ([#160](https://github.com/fitbeard/radosgw-assume/issues/160)) ([53b86d3](https://github.com/fitbeard/radosgw-assume/commit/53b86d3e2fb9f3edc2e4731c95d3a1b6b71518c7))
* add core performance baselines ([#110](https://github.com/fitbeard/radosgw-assume/issues/110)) ([39b10aa](https://github.com/fitbeard/radosgw-assume/commit/39b10aafb715d5f9d15b37609fec1385795c4465))
* add credential cache management ([#90](https://github.com/fitbeard/radosgw-assume/issues/90)) ([a9cd597](https://github.com/fitbeard/radosgw-assume/commit/a9cd597f19a86a02d5ed26da080e0c5b4efbc05a))
* add custom role_session_name option ([bcab432](https://github.com/fitbeard/radosgw-assume/commit/bcab4323298628b5cd9e0aff67aa2887012625dd))
* add doctor command for preflight diagnostics ([#167](https://github.com/fitbeard/radosgw-assume/issues/167)) ([fcc26ef](https://github.com/fitbeard/radosgw-assume/commit/fcc26ef1977485eb75895eba8eae19330e52cdf9))
* Add documentation and examples ([bb58272](https://github.com/fitbeard/radosgw-assume/commit/bb58272d3f2348126c512c19a2bad00f9e9ce465))
* Add documentation and examples ([6a34c62](https://github.com/fitbeard/radosgw-assume/commit/6a34c62f5949f77c8990a57ff8556421ab172ecd))
* add exec command ([#79](https://github.com/fitbeard/radosgw-assume/issues/79)) ([08d7ea4](https://github.com/fitbeard/radosgw-assume/commit/08d7ea4fb59b40183d3cb092996ec92f928a7fac))
* add kubernetes examples ([483afe5](https://github.com/fitbeard/radosgw-assume/commit/483afe5249db0e00b5a15b02094ae60d1abfdf43))
* add kubernetes examples ([211b6db](https://github.com/fitbeard/radosgw-assume/commit/211b6dbc2391542750647f39fbd65e413b11ddc4))
* add multi-shell and structured export formats (posix, fish, dotenv, json) ([#166](https://github.com/fitbeard/radosgw-assume/issues/166)) ([c4225c7](https://github.com/fitbeard/radosgw-assume/commit/c4225c7ed1ca7507abf40bc3e471baaad607f2e6))
* add opt-in QR code display for device authentication ([#161](https://github.com/fitbeard/radosgw-assume/issues/161)) ([3b35bef](https://github.com/fitbeard/radosgw-assume/commit/3b35befe809570e4b170defe38a1f2dc0115a88b))
* add per-profile cache clear and TTL details in cache status ([#164](https://github.com/fitbeard/radosgw-assume/issues/164)) ([0830975](https://github.com/fitbeard/radosgw-assume/commit/08309754c6fd07a6b46fa70fe2c8389499a53c60))
* add status command to inspect active shell session ([#168](https://github.com/fitbeard/radosgw-assume/issues/168)) ([f657cf4](https://github.com/fitbeard/radosgw-assume/commit/f657cf470e4271fa4b9beb1fd0ee00e1cbbb4fd3))
* cache credential_process credentials securely ([#88](https://github.com/fitbeard/radosgw-assume/issues/88)) ([2c328a8](https://github.com/fitbeard/radosgw-assume/commit/2c328a8482aea4cf11c5ffbb43d2af5f23b04e90))
* centralize HTTP client construction ([#82](https://github.com/fitbeard/radosgw-assume/issues/82)) ([25901c4](https://github.com/fitbeard/radosgw-assume/commit/25901c4120d230a8fdd984ca3b98021d494e1587))
* cleanup and switch to golang 1.26 ([#62](https://github.com/fitbeard/radosgw-assume/issues/62)) ([a663df8](https://github.com/fitbeard/radosgw-assume/commit/a663df8f33131ca4e71627a27c929b64d4c5da9e))
* consolidate OIDC token handling ([#83](https://github.com/fitbeard/radosgw-assume/issues/83)) ([1d8d741](https://github.com/fitbeard/radosgw-assume/commit/1d8d741624113c2043ba451b42349c2448cd8fc6))
* discover OIDC provider endpoints ([#84](https://github.com/fitbeard/radosgw-assume/issues/84)) ([309e3ee](https://github.com/fitbeard/radosgw-assume/commit/309e3ee62e1921737e527c8b67031c6e38001354))
* improve error handling messages ([#13](https://github.com/fitbeard/radosgw-assume/issues/13)) ([1bc42b5](https://github.com/fitbeard/radosgw-assume/commit/1bc42b52c63682494e4907af06a3077e2222bbee))
* make AWS config loading deterministic ([#71](https://github.com/fitbeard/radosgw-assume/issues/71)) ([ac06ffd](https://github.com/fitbeard/radosgw-assume/commit/ac06ffd68da2f3052cefaf9d9b0870759f490b6e))
* make browser authentication flow testable ([#68](https://github.com/fitbeard/radosgw-assume/issues/68)) ([7c1d8f4](https://github.com/fitbeard/radosgw-assume/commit/7c1d8f406d5943c80617bd7eb1a1fd903502eb52))
* make device authentication flow testable ([#69](https://github.com/fitbeard/radosgw-assume/issues/69)) ([024876e](https://github.com/fitbeard/radosgw-assume/commit/024876eebf7022598712bd29a658fca4526775a8))
* package and install shell completions via GoReleaser and Homebrew ([#174](https://github.com/fitbeard/radosgw-assume/issues/174)) ([011b79f](https://github.com/fitbeard/radosgw-assume/commit/011b79f268413bbb4722817e9985b3119d6e6783))
* require profile selection through flag ([#76](https://github.com/fitbeard/radosgw-assume/issues/76)) ([646aae8](https://github.com/fitbeard/radosgw-assume/commit/646aae846fc1f3b21875f2c42914014da6c02a17))
* send User-Agent header on OIDC and STS HTTP requests ([#156](https://github.com/fitbeard/radosgw-assume/issues/156)) ([ba3e974](https://github.com/fitbeard/radosgw-assume/commit/ba3e974c713dca1ef46a4e0686cdbd5b1c3b1a2e))
* separate authenticated shell components ([#97](https://github.com/fitbeard/radosgw-assume/issues/97)) ([68d52b6](https://github.com/fitbeard/radosgw-assume/commit/68d52b613d6d402adf692e3243cbd1a2930be7e3))
* separate browser authentication components ([#95](https://github.com/fitbeard/radosgw-assume/issues/95)) ([51ca6a6](https://github.com/fitbeard/radosgw-assume/commit/51ca6a6bdf0cc2c390e238986f8347f490cbbdb0))
* separate CLI action execution ([#94](https://github.com/fitbeard/radosgw-assume/issues/94)) ([3c093cf](https://github.com/fitbeard/radosgw-assume/commit/3c093cf3e720c26e9416be1bb1936fa2f406a6b8))
* separate configuration loading and resolution ([#99](https://github.com/fitbeard/radosgw-assume/issues/99)) ([3280dd9](https://github.com/fitbeard/radosgw-assume/commit/3280dd9e8873e544c88108ee1421e9457eacb69e))
* separate credential cache components ([#98](https://github.com/fitbeard/radosgw-assume/issues/98)) ([2568227](https://github.com/fitbeard/radosgw-assume/commit/2568227b532d50c8cde1a5b183aabedf4fa9da2e))
* separate credential orchestration components ([#100](https://github.com/fitbeard/radosgw-assume/issues/100)) ([c51265e](https://github.com/fitbeard/radosgw-assume/commit/c51265e5676437da886600aae792afd37dba6359))
* separate device authentication components ([#102](https://github.com/fitbeard/radosgw-assume/issues/102)) ([978bc8c](https://github.com/fitbeard/radosgw-assume/commit/978bc8c65a16461604908bbf38f2a94e52a508b5))
* separate device authentication components ([#103](https://github.com/fitbeard/radosgw-assume/issues/103)) ([4864418](https://github.com/fitbeard/radosgw-assume/commit/4864418122810510dbf39019a1c375a19cae2f5b))
* separate OIDC authentication helpers ([#96](https://github.com/fitbeard/radosgw-assume/issues/96)) ([5a411ac](https://github.com/fitbeard/radosgw-assume/commit/5a411ac6dadf26bd2b27149a7f64606ee824a73f))
* separate STS request and error handling ([#101](https://github.com/fitbeard/radosgw-assume/issues/101)) ([ad25cfc](https://github.com/fitbeard/radosgw-assume/commit/ad25cfcb205c132a5ea5020e1d37af52ac3d72b4))
* share credential cache across exec, shell, and export modes ([#165](https://github.com/fitbeard/radosgw-assume/issues/165)) ([93345e5](https://github.com/fitbeard/radosgw-assume/commit/93345e55c77ede0f745a8f4164bba55a8bfd593e))
* show profile metadata and warm cache TTL in interactive selector ([#170](https://github.com/fitbeard/radosgw-assume/issues/170)) ([ced1456](https://github.com/fitbeard/radosgw-assume/commit/ced1456600278d580f3015e17b3f28f4840bfe3b))
* simplify browser authentication orchestration ([#108](https://github.com/fitbeard/radosgw-assume/issues/108)) ([26dd4b7](https://github.com/fitbeard/radosgw-assume/commit/26dd4b7d30ebd24d36c4319ff30f0780b41f90ff))
* support --flag=value syntax, -V/--version, and version --help ([#155](https://github.com/fitbeard/radosgw-assume/issues/155)) ([ed3ec38](https://github.com/fitbeard/radosgw-assume/commit/ed3ec384d555fa49cc62c555b196f50b7d0691b4))
* support AWS_CONFIG_FILE and --config flag ([#152](https://github.com/fitbeard/radosgw-assume/issues/152)) ([e17d467](https://github.com/fitbeard/radosgw-assume/commit/e17d4673f704dd284aa670e6ab6fc384707a8bdf))
* support custom CA bundles via ca_bundle and AWS_CA_BUNDLE ([#153](https://github.com/fitbeard/radosgw-assume/issues/153)) ([3a40e3a](https://github.com/fitbeard/radosgw-assume/commit/3a40e3aee457c789275c1310fd28a552f24ff8c3))
* support OIDC token files for token authentication ([#159](https://github.com/fitbeard/radosgw-assume/issues/159)) ([4d6a5a6](https://github.com/fitbeard/radosgw-assume/commit/4d6a5a63d2763eb475baf4c36cab90ceb3191e62))
* support per-profile and environment session duration ([#163](https://github.com/fitbeard/radosgw-assume/issues/163)) ([8a791bc](https://github.com/fitbeard/radosgw-assume/commit/8a791bc41d60326492193d8c927264091e712fae))
* support selectable OIDC token type (access_token or id_token) ([#162](https://github.com/fitbeard/radosgw-assume/issues/162)) ([c2d5111](https://github.com/fitbeard/radosgw-assume/commit/c2d5111d08ec32a24be606f34fd295ddf4a0bb99))
* update release-please config ([#25](https://github.com/fitbeard/radosgw-assume/issues/25)) ([6e74d4b](https://github.com/fitbeard/radosgw-assume/commit/6e74d4bcdb231edf1b3005664878e915d6d67a2a))
* use typed credential request options ([#107](https://github.com/fitbeard/radosgw-assume/issues/107)) ([142fffe](https://github.com/fitbeard/radosgw-assume/commit/142fffef8cc47692c3a6e604c2d62d6d1de18ba3))
* use typed OIDC authentication options ([#105](https://github.com/fitbeard/radosgw-assume/issues/105)) ([8c27c28](https://github.com/fitbeard/radosgw-assume/commit/8c27c287664153c3cd1744f55022fd2f57ca556f))
* use typed STS assume-role options ([#106](https://github.com/fitbeard/radosgw-assume/issues/106)) ([1dbdae2](https://github.com/fitbeard/radosgw-assume/commit/1dbdae24075085fed4ab4791d5e0746e4f82acf3))


### Bug Fixes

* bound OIDC and STS request durations ([#65](https://github.com/fitbeard/radosgw-assume/issues/65)) ([6a5bdd2](https://github.com/fitbeard/radosgw-assume/commit/6a5bdd2ad4bb3f29a4dc2bd65bebd95adf7cc297))
* clean up orphaned cache locks and keep cache inspection read-only ([#148](https://github.com/fitbeard/radosgw-assume/issues/148)) ([0286622](https://github.com/fitbeard/radosgw-assume/commit/0286622540430af42225498f10e93216e28d22ee))
* close device polling responses promptly and set PKCE method for device auth ([#63](https://github.com/fitbeard/radosgw-assume/issues/63)) ([7cebbe2](https://github.com/fitbeard/radosgw-assume/commit/7cebbe2fd1b2a2f5c90ffd71b1f24ad2782f2a53))
* correct setup docs examples and get_token.py validation ([#151](https://github.com/fitbeard/radosgw-assume/issues/151)) ([d3c2dee](https://github.com/fitbeard/radosgw-assume/commit/d3c2dee35c2273f58d7a069757769d48b168144f))
* emit postflight_steps in the Homebrew cask ([#131](https://github.com/fitbeard/radosgw-assume/issues/131)) ([b7bb704](https://github.com/fitbeard/radosgw-assume/commit/b7bb704f94a697f4cbfceefc1e28435188be99fc))
* filter un-assumable profiles and sort discovered profiles ([#154](https://github.com/fitbeard/radosgw-assume/issues/154)) ([0e4efc6](https://github.com/fitbeard/radosgw-assume/commit/0e4efc6634d16d39ede6c0fb7b1d2a074bd328f7))
* fix zsh completion autoloading when installed as _radosgw-assume on fpath ([#176](https://github.com/fitbeard/radosgw-assume/issues/176)) ([7bd3b7a](https://github.com/fitbeard/radosgw-assume/commit/7bd3b7aadeded87c0f62b94627ac4e2dfba93b67))
* harden browser callback lifecycle ([#64](https://github.com/fitbeard/radosgw-assume/issues/64)) ([5054241](https://github.com/fitbeard/radosgw-assume/commit/50542416fa3d777b5214d5cfffdca7362460e822))
* harden network error handling ([#78](https://github.com/fitbeard/radosgw-assume/issues/78)) ([c7839fd](https://github.com/fitbeard/radosgw-assume/commit/c7839fd145ffc3408c877d58c97695f32c44f270))
* harden OIDC response handling ([#77](https://github.com/fitbeard/radosgw-assume/issues/77)) ([180bc6d](https://github.com/fitbeard/radosgw-assume/commit/180bc6db4c7f20b1f9758f3b31cfeee2e7926c6a))
* harden source profile resolution ([#75](https://github.com/fitbeard/radosgw-assume/issues/75)) ([ac40c6e](https://github.com/fitbeard/radosgw-assume/commit/ac40c6eed6173f12fdf9802872d74dbd547684af))
* harden Unix browser launcher and remove unused Windows branch ([#158](https://github.com/fitbeard/radosgw-assume/issues/158)) ([19e602b](https://github.com/fitbeard/radosgw-assume/commit/19e602b40ea63f36872de2b23ceeab3220329ca3))
* honor context cancellation while waiting for cache locks ([#149](https://github.com/fitbeard/radosgw-assume/issues/149)) ([79983b0](https://github.com/fitbeard/radosgw-assume/commit/79983b09c50edf98b2634cd1b2a9127f02a57ec3))
* honor inherited role_session_name from source_profile ([#143](https://github.com/fitbeard/radosgw-assume/issues/143)) ([8270d44](https://github.com/fitbeard/radosgw-assume/commit/8270d44adbea7144a191f7bb64f121caf78c7310))
* honor OIDC device authorization expiry ([#91](https://github.com/fitbeard/radosgw-assume/issues/91)) ([7023795](https://github.com/fitbeard/radosgw-assume/commit/7023795c485a2fa8be9e48c7012f8184b5d2838b))
* improve secure random string generation ([#81](https://github.com/fitbeard/radosgw-assume/issues/81)) ([d93ee78](https://github.com/fitbeard/radosgw-assume/commit/d93ee78d951293aaf821bc76d57a7d5b0dda408b))
* listen on both IPv4 and IPv6 loopback for browser callback ([#146](https://github.com/fitbeard/radosgw-assume/issues/146)) ([3f0d61c](https://github.com/fitbeard/radosgw-assume/commit/3f0d61cb33c59e0e61c8833dbbcfaed9efd4f7b4))
* make progress indicator shutdown idempotent ([#70](https://github.com/fitbeard/radosgw-assume/issues/70)) ([3fe03c4](https://github.com/fitbeard/radosgw-assume/commit/3fe03c4d84055222c8dc69bfa5610c8286958a70))
* naming pattern ([f6ea0f4](https://github.com/fitbeard/radosgw-assume/commit/f6ea0f48c97bc0265f7206f6a0f16734f22eb62c))
* prevent accidental credential output to terminal ([#109](https://github.com/fitbeard/radosgw-assume/issues/109)) ([c5d6221](https://github.com/fitbeard/radosgw-assume/commit/c5d6221c14dd6329546b0cda5c7e8d57339ade95))
* propagate context through authentication requests ([#93](https://github.com/fitbeard/radosgw-assume/issues/93)) ([a2e306c](https://github.com/fitbeard/radosgw-assume/commit/a2e306c5bbade5abba0b384190ffff638a7e3e81))
* remove duplicated code ([#12](https://github.com/fitbeard/radosgw-assume/issues/12)) ([daf134e](https://github.com/fitbeard/radosgw-assume/commit/daf134e272d9019c051d54033a21c936e41993a6))
* remove obsolete configuration APIs ([#85](https://github.com/fitbeard/radosgw-assume/issues/85)) ([044f322](https://github.com/fitbeard/radosgw-assume/commit/044f3221c50ea8f298a8b25d13fbc7c1f8848079))
* remove the quarantine bit from the binary on MacOS ([#35](https://github.com/fitbeard/radosgw-assume/issues/35)) ([55595c3](https://github.com/fitbeard/radosgw-assume/commit/55595c34410310f6d34d751d3e18d57f4cb78542))
* route source_profile verbose output to configured writer ([#150](https://github.com/fitbeard/radosgw-assume/issues/150)) ([9c81dbe](https://github.com/fitbeard/radosgw-assume/commit/9c81dbeb9e35ea8f491c6326cca63bc78fe3bec8))
* separate command argument parsing ([#92](https://github.com/fitbeard/radosgw-assume/issues/92)) ([8ef91de](https://github.com/fitbeard/radosgw-assume/commit/8ef91dec1e0dc03d78201e16cd35bb82754d1fa0))
* soften terminal credential export notice ([#120](https://github.com/fitbeard/radosgw-assume/issues/120)) ([cdd477d](https://github.com/fitbeard/radosgw-assume/commit/cdd477d75566dd7dc6394ea52dec37a1177c366e))
* support interactive exports through source ([#86](https://github.com/fitbeard/radosgw-assume/issues/86)) ([3180c44](https://github.com/fitbeard/radosgw-assume/commit/3180c4463cd8c22541480ef6d65ac61c46486fa8))
* temporary fix for Homebrew cask release ([#117](https://github.com/fitbeard/radosgw-assume/issues/117)) ([450f171](https://github.com/fitbeard/radosgw-assume/commit/450f1710b8efc91c2b601c03ecb473abe8b4fda5))
* validate configuration values consistently ([#104](https://github.com/fitbeard/radosgw-assume/issues/104)) ([0aa6536](https://github.com/fitbeard/radosgw-assume/commit/0aa65361f4dccd1cc7da388f8b244d093ce0bb46))
* validate OAuth state in browser callback handler ([#145](https://github.com/fitbeard/radosgw-assume/issues/145)) ([6073691](https://github.com/fitbeard/radosgw-assume/commit/60736914b8472fa6ce15674b2f31c2160b1545f3))
* validate role_session_name from config and environment ([#144](https://github.com/fitbeard/radosgw-assume/issues/144)) ([09f5624](https://github.com/fitbeard/radosgw-assume/commit/09f5624e58ce43ab145e68f8fe4637fbb7930681))
* validate STS credential responses ([#74](https://github.com/fitbeard/radosgw-assume/issues/74)) ([6c68118](https://github.com/fitbeard/radosgw-assume/commit/6c681188043d08c1791fee9e04b2d541fe47af50))
* wrap fish_prompt for authenticated Fish shells ([#147](https://github.com/fitbeard/radosgw-assume/issues/147)) ([bf937b7](https://github.com/fitbeard/radosgw-assume/commit/bf937b71f2899a3561c7ea217766948446fc03f1))


### Documentation

* add README ([3acaeb4](https://github.com/fitbeard/radosgw-assume/commit/3acaeb407eb3976b35e307465338e6cfe68527c7))
* fix AWS config keys in README ([#72](https://github.com/fitbeard/radosgw-assume/issues/72)) ([ea57a1f](https://github.com/fitbeard/radosgw-assume/commit/ea57a1f55bd4b7fd1e87ca982cec78d2e87bcaff))
* remove filler content and fix inaccuracies across README and guides ([#171](https://github.com/fitbeard/radosgw-assume/issues/171)) ([30f70cd](https://github.com/fitbeard/radosgw-assume/commit/30f70cdb99886f98a9a79b31df1be171685d7779))


### Miscellaneous

* **ci:** enable race detector and go vet in test workflow ([#157](https://github.com/fitbeard/radosgw-assume/issues/157)) ([6dd19d2](https://github.com/fitbeard/radosgw-assume/commit/6dd19d2c74836f7c49bb23790a1fcd3706618755))
* clean docs ([#15](https://github.com/fitbeard/radosgw-assume/issues/15)) ([ad1c5b4](https://github.com/fitbeard/radosgw-assume/commit/ad1c5b4c324c1f3f372b449546499c7d64cf8962))
* **deps:** Bump actions/checkout from 6 to 7 ([#51](https://github.com/fitbeard/radosgw-assume/issues/51)) ([7b5499b](https://github.com/fitbeard/radosgw-assume/commit/7b5499bc80aad0ce0f315fc71ccd18ed30bd8406))
* **deps:** Bump actions/setup-go from 6 to 7 ([#55](https://github.com/fitbeard/radosgw-assume/issues/55)) ([1adc1da](https://github.com/fitbeard/radosgw-assume/commit/1adc1dafe026946b3aee90b43c31c49162ebba25))
* **deps:** Bump charm.land/lipgloss/v2 from 2.0.1 to 2.0.6 ([#89](https://github.com/fitbeard/radosgw-assume/issues/89)) ([3125d34](https://github.com/fitbeard/radosgw-assume/commit/3125d34feb366e53d43eae68398ba503b284a430))
* **deps:** Bump charm.land/lipgloss/v2 from 2.0.6 to 2.1.0 ([#136](https://github.com/fitbeard/radosgw-assume/issues/136)) ([e629e33](https://github.com/fitbeard/radosgw-assume/commit/e629e335260f61e41323a095b3d654440eb87ab8))
* **deps:** Bump charm.land/lipgloss/v2 from 2.1.0 to 2.1.1 ([#140](https://github.com/fitbeard/radosgw-assume/issues/140)) ([f0ee2f3](https://github.com/fitbeard/radosgw-assume/commit/f0ee2f3faeb8325fa45a23d0c19cc5928f2a677e))
* **deps:** Bump github.com/aws/aws-sdk-go-v2 from 1.41.0 to 1.41.1 ([#9](https://github.com/fitbeard/radosgw-assume/issues/9)) ([7985402](https://github.com/fitbeard/radosgw-assume/commit/7985402d7e5d1c825ec383ad226f55a61c05f25a))
* **deps:** Bump github.com/aws/aws-sdk-go-v2 from 1.41.2 to 1.41.3 ([#24](https://github.com/fitbeard/radosgw-assume/issues/24)) ([ca646bf](https://github.com/fitbeard/radosgw-assume/commit/ca646bf4a58768d838e317b6fd5b8ec00f74d4c2))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#19](https://github.com/fitbeard/radosgw-assume/issues/19)) ([3cce704](https://github.com/fitbeard/radosgw-assume/commit/3cce7040b16f1a3740c3382b6752a84375ae854f))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#22](https://github.com/fitbeard/radosgw-assume/issues/22)) ([5346d77](https://github.com/fitbeard/radosgw-assume/commit/5346d77b7c2334c83a4796a830e3db2111fe3bfb))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#28](https://github.com/fitbeard/radosgw-assume/issues/28)) ([6eeedba](https://github.com/fitbeard/radosgw-assume/commit/6eeedba646596537dced0e822acf84109cf84a26))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#54](https://github.com/fitbeard/radosgw-assume/issues/54)) ([437fbfc](https://github.com/fitbeard/radosgw-assume/commit/437fbfc92fe8e6cae883f821311ada5b8dc0e8c6))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#8](https://github.com/fitbeard/radosgw-assume/issues/8)) ([06f1e86](https://github.com/fitbeard/radosgw-assume/commit/06f1e86b0465edae2332ce38030d3a338b10178c))
* **deps:** Bump github.com/aws/smithy-go from 1.24.2 to 1.24.3 ([#31](https://github.com/fitbeard/radosgw-assume/issues/31)) ([2f0cf95](https://github.com/fitbeard/radosgw-assume/commit/2f0cf95406a806e225f07ccb991fc0c276a99279))
* **deps:** Bump github.com/aws/smithy-go from 1.25.0 to 1.25.1 ([#39](https://github.com/fitbeard/radosgw-assume/issues/39)) ([1c01a48](https://github.com/fitbeard/radosgw-assume/commit/1c01a48bfd3db6f23805b0084fa576f25e36966a))
* **deps:** Bump github.com/aws/smithy-go from 1.27.1 to 1.27.2 ([#47](https://github.com/fitbeard/radosgw-assume/issues/47)) ([5059e06](https://github.com/fitbeard/radosgw-assume/commit/5059e067b01a14fb8324bcf0ff16f8fe88e26d7b))
* **deps:** Bump github.com/aws/smithy-go from 1.27.3 to 1.27.4 ([#56](https://github.com/fitbeard/radosgw-assume/issues/56)) ([55af1c4](https://github.com/fitbeard/radosgw-assume/commit/55af1c48dff2bcaafe7b558ff13d2fcf50170bf7))
* **deps:** Bump github.com/aws/smithy-go from 1.27.4 to 1.27.6 ([#58](https://github.com/fitbeard/radosgw-assume/issues/58)) ([7ef4cdf](https://github.com/fitbeard/radosgw-assume/commit/7ef4cdfb1d6a76c04a982a408048cdbec88b80b0))
* **deps:** Bump github.com/aws/smithy-go from 1.27.8 to 1.28.1 ([#114](https://github.com/fitbeard/radosgw-assume/issues/114)) ([8e7d789](https://github.com/fitbeard/radosgw-assume/commit/8e7d7893d1277f9b1d8c6efda60aaca609054018))
* **deps:** Bump github.com/aws/smithy-go from 1.28.1 to 1.28.5 ([#126](https://github.com/fitbeard/radosgw-assume/issues/126)) ([253bd88](https://github.com/fitbeard/radosgw-assume/commit/253bd885a2525f0290b65a26c49f94e5267c6b65))
* **deps:** Bump github.com/aws/smithy-go from 1.28.5 to 1.28.7 ([#130](https://github.com/fitbeard/radosgw-assume/issues/130)) ([765f4e0](https://github.com/fitbeard/radosgw-assume/commit/765f4e03c964b7f4f4e340e714a54d270e87b32f))
* **deps:** Bump github.com/aws/smithy-go from 1.28.9 to 1.28.11 ([#142](https://github.com/fitbeard/radosgw-assume/issues/142)) ([291de5a](https://github.com/fitbeard/radosgw-assume/commit/291de5a2eda9d6337faeecf55f2e97db33b64cfe))
* **deps:** Bump golang.org/x/sys from 0.47.0 to 0.48.0 ([#116](https://github.com/fitbeard/radosgw-assume/issues/116)) ([8ace350](https://github.com/fitbeard/radosgw-assume/commit/8ace3501585aa9ab668e29642ef8b7eb1d2fda5e))
* **deps:** Bump golang.org/x/sys from 0.48.0 to 0.49.0 ([#124](https://github.com/fitbeard/radosgw-assume/issues/124)) ([ee50995](https://github.com/fitbeard/radosgw-assume/commit/ee509957450b2040640eb410dee66c3206d21518))
* **deps:** Bump golang.org/x/sys from 0.49.0 to 0.50.0 ([#137](https://github.com/fitbeard/radosgw-assume/issues/137)) ([c6d59c6](https://github.com/fitbeard/radosgw-assume/commit/c6d59c6af8e2e8d594f31370e27b25664477f497))
* **deps:** Bump googleapis/release-please-action from 4 to 5 ([#40](https://github.com/fitbeard/radosgw-assume/issues/40)) ([7d187eb](https://github.com/fitbeard/radosgw-assume/commit/7d187ebf5338444ab5e41ae53a9a091a1715c8b1))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.0 to 1.67.1 ([#7](https://github.com/fitbeard/radosgw-assume/issues/7)) ([5452bfd](https://github.com/fitbeard/radosgw-assume/commit/5452bfdb804ed27f4f45a00bccd50138f85015c6))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.1 to 1.67.2 ([#42](https://github.com/fitbeard/radosgw-assume/issues/42)) ([c9aca5d](https://github.com/fitbeard/radosgw-assume/commit/c9aca5d19dc6fa0ac04943dab158eaa2cc4a4231))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.2 to 1.67.3 ([#49](https://github.com/fitbeard/radosgw-assume/issues/49)) ([12a1b0c](https://github.com/fitbeard/radosgw-assume/commit/12a1b0c35f66bb9b57659a371fb0dc6ba4476c3b))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.3 to 1.68.0 ([#138](https://github.com/fitbeard/radosgw-assume/issues/138)) ([6c1cde4](https://github.com/fitbeard/radosgw-assume/commit/6c1cde44c9259a87652d83f96cf2675282b5f7fd))
* **deps:** Bump goreleaser/goreleaser-action from 6 to 7 ([#18](https://github.com/fitbeard/radosgw-assume/issues/18)) ([b06475b](https://github.com/fitbeard/radosgw-assume/commit/b06475bbd8d7cb979ca4646cf328d8231fa2eea9))
* **deps:** Bump the aws-sdk group across 1 directory with 2 updates ([#133](https://github.com/fitbeard/radosgw-assume/issues/133)) ([2588c13](https://github.com/fitbeard/radosgw-assume/commit/2588c1387e35cad77805c86190ac4c1af7fe3b81))
* **deps:** Bump the aws-sdk group across 1 directory with 2 updates ([#141](https://github.com/fitbeard/radosgw-assume/issues/141)) ([026300b](https://github.com/fitbeard/radosgw-assume/commit/026300b2b75fa7179e0c8fe4d835c4d501e670ed))
* **deps:** Bump the aws-sdk group with 2 updates ([#112](https://github.com/fitbeard/radosgw-assume/issues/112)) ([0cc788e](https://github.com/fitbeard/radosgw-assume/commit/0cc788e105929247a8eebcf04504310bde5d9d26))
* **deps:** Bump the aws-sdk group with 2 updates ([#119](https://github.com/fitbeard/radosgw-assume/issues/119)) ([2c0ba9e](https://github.com/fitbeard/radosgw-assume/commit/2c0ba9e7478d5cd03a983e8e5d5861a78866f76b))
* **deps:** Bump the aws-sdk group with 2 updates ([#123](https://github.com/fitbeard/radosgw-assume/issues/123)) ([dd804a4](https://github.com/fitbeard/radosgw-assume/commit/dd804a46bea6ae85a4ddcc3b3b06996253c0853a))
* **deps:** Bump the aws-sdk group with 2 updates ([#128](https://github.com/fitbeard/radosgw-assume/issues/128)) ([bd6c109](https://github.com/fitbeard/radosgw-assume/commit/bd6c10994dc6c515ce8af3414cd22b9cf5e9720c))
* **deps:** Bump the aws-sdk group with 2 updates ([#33](https://github.com/fitbeard/radosgw-assume/issues/33)) ([ab395c9](https://github.com/fitbeard/radosgw-assume/commit/ab395c9df9109028eb0f6be1e4df357eef35c196))
* **deps:** Bump the aws-sdk group with 2 updates ([#37](https://github.com/fitbeard/radosgw-assume/issues/37)) ([6fb6df5](https://github.com/fitbeard/radosgw-assume/commit/6fb6df5ca53a9e94c1619bc02c9aa9914d010267))
* **deps:** Bump the aws-sdk group with 2 updates ([#41](https://github.com/fitbeard/radosgw-assume/issues/41)) ([8f17a92](https://github.com/fitbeard/radosgw-assume/commit/8f17a922f01bd48fb858bf67ddcba89b57ea3a8f))
* **deps:** Bump the aws-sdk group with 2 updates ([#44](https://github.com/fitbeard/radosgw-assume/issues/44)) ([48f6af7](https://github.com/fitbeard/radosgw-assume/commit/48f6af7e4df7f04668153be74731969a7b97ae76))
* **deps:** Bump the aws-sdk group with 2 updates ([#46](https://github.com/fitbeard/radosgw-assume/issues/46)) ([1a42159](https://github.com/fitbeard/radosgw-assume/commit/1a42159ad3fcf821c8f3d3958e3fd304e9bbce01))
* **deps:** Bump the aws-sdk group with 2 updates ([#48](https://github.com/fitbeard/radosgw-assume/issues/48)) ([cda87a4](https://github.com/fitbeard/radosgw-assume/commit/cda87a4710c6f24a4f120e17fad792b30fa1665f))
* **deps:** Bump the aws-sdk group with 2 updates ([#53](https://github.com/fitbeard/radosgw-assume/issues/53)) ([a110a4c](https://github.com/fitbeard/radosgw-assume/commit/a110a4cd3fcc6a0d2952150a77a71b7d5021fb18))
* **deps:** Bump the aws-sdk group with 2 updates ([#57](https://github.com/fitbeard/radosgw-assume/issues/57)) ([fa5d301](https://github.com/fitbeard/radosgw-assume/commit/fa5d301154ff6a86425cc56a4ee07d3018186b5f))
* improve release please config ([#10](https://github.com/fitbeard/radosgw-assume/issues/10)) ([8c3ea7e](https://github.com/fitbeard/radosgw-assume/commit/8c3ea7e84194a2e345dab870f1c4df0cc071df8b))
* **main:** release 1.0.0 ([38f3883](https://github.com/fitbeard/radosgw-assume/commit/38f38838c1307d7df26dc84ac602010f5fa5545d))
* **main:** release 1.0.0 ([2503063](https://github.com/fitbeard/radosgw-assume/commit/2503063f3d3354ae940d104316d6d453c7259ab4))
* **main:** release 1.1.0 ([#11](https://github.com/fitbeard/radosgw-assume/issues/11)) ([6805912](https://github.com/fitbeard/radosgw-assume/commit/68059126092baba4dfc420043623fec8ad8b6b56))
* **main:** release 1.2.0 ([#14](https://github.com/fitbeard/radosgw-assume/issues/14)) ([23a60c7](https://github.com/fitbeard/radosgw-assume/commit/23a60c7ca8f653d35980e307b8dd59b437b30809))
* **main:** release 1.3.0 ([#16](https://github.com/fitbeard/radosgw-assume/issues/16)) ([b82280f](https://github.com/fitbeard/radosgw-assume/commit/b82280fcdde27ecb096199639988126b2a1ec2a5))
* **main:** release 1.4.0 ([#26](https://github.com/fitbeard/radosgw-assume/issues/26)) ([aa3a628](https://github.com/fitbeard/radosgw-assume/commit/aa3a628fc048ce49060c6bf395d81dc99ab784ce))
* **main:** release 1.4.1 ([#34](https://github.com/fitbeard/radosgw-assume/issues/34)) ([24ccdec](https://github.com/fitbeard/radosgw-assume/commit/24ccdecf92ce3847af4e2c2466e6580dc693518f))
* **main:** release 1.4.2 ([#36](https://github.com/fitbeard/radosgw-assume/issues/36)) ([7f08cfa](https://github.com/fitbeard/radosgw-assume/commit/7f08cfa39d89b3b019ec5e65786f60b684e4e48e))
* **main:** release 1.4.3 ([#43](https://github.com/fitbeard/radosgw-assume/issues/43)) ([ef143b0](https://github.com/fitbeard/radosgw-assume/commit/ef143b0dad251ead661a0d3010209cefc7702810))
* **main:** release 1.4.4 ([#50](https://github.com/fitbeard/radosgw-assume/issues/50)) ([8883f08](https://github.com/fitbeard/radosgw-assume/commit/8883f08f5130569c43590e467e0c28e44d98d616))
* **main:** release 1.5.0 ([#59](https://github.com/fitbeard/radosgw-assume/issues/59)) ([0aa074a](https://github.com/fitbeard/radosgw-assume/commit/0aa074af4418a13bfed7e3a5e181733e0fbaa1c4))
* **main:** release 2.0.0 ([#73](https://github.com/fitbeard/radosgw-assume/issues/73)) ([8852e62](https://github.com/fitbeard/radosgw-assume/commit/8852e621011afc20f688361ff01495a826f0108c))
* **main:** release 2.0.1 ([#111](https://github.com/fitbeard/radosgw-assume/issues/111)) ([82505a7](https://github.com/fitbeard/radosgw-assume/commit/82505a73136037abdecfe71bce3e11b8ba090464))
* **main:** release 2.0.2 ([#118](https://github.com/fitbeard/radosgw-assume/issues/118)) ([a01b310](https://github.com/fitbeard/radosgw-assume/commit/a01b3106e320dc5e9fd8be0e463b6b581c49f6b9))
* **main:** release 2.0.3 ([#121](https://github.com/fitbeard/radosgw-assume/issues/121)) ([6f8b438](https://github.com/fitbeard/radosgw-assume/commit/6f8b43892f5e60cf89a8af84abd0d1e1e36a575a))
* **main:** release 2.0.4 ([#127](https://github.com/fitbeard/radosgw-assume/issues/127)) ([ba8b38a](https://github.com/fitbeard/radosgw-assume/commit/ba8b38a18d78b49a5bf32207081833b07a4e5c14))
* **main:** release 2.0.5 ([#132](https://github.com/fitbeard/radosgw-assume/issues/132)) ([0e507cb](https://github.com/fitbeard/radosgw-assume/commit/0e507cbc31255084c1a00ce91b98d164265e24b7))
* **main:** release 2.1.0 ([#139](https://github.com/fitbeard/radosgw-assume/issues/139)) ([8cebc12](https://github.com/fitbeard/radosgw-assume/commit/8cebc122e0f7a0588c76d4d5797b725350dde4da))
* **main:** release 2.1.1 ([#175](https://github.com/fitbeard/radosgw-assume/issues/175)) ([573f7d8](https://github.com/fitbeard/radosgw-assume/commit/573f7d853cfbff456eb0c8f8b535e197cfa2280d))
* migrate Homebrew tap to fitbeard/homebrew-tap ([#173](https://github.com/fitbeard/radosgw-assume/issues/173)) ([8c9c38b](https://github.com/fitbeard/radosgw-assume/commit/8c9c38b72f1dcefdbddcfaad9e91a3316ae0c984))
* update README ([#17](https://github.com/fitbeard/radosgw-assume/issues/17)) ([fda3c5c](https://github.com/fitbeard/radosgw-assume/commit/fda3c5ce55a23da08f233105c38bce04ddaeb299))
* update release configuration ([#32](https://github.com/fitbeard/radosgw-assume/issues/32)) ([cc3ea36](https://github.com/fitbeard/radosgw-assume/commit/cc3ea36d2c81370a4ea3973b4f416603b9f78a7e))

## [2.1.1](https://github.com/fitbeard/radosgw-assume/compare/v2.1.0...v2.1.1) (2026-12-03)


### Bug Fixes

* fix zsh completion autoloading when installed as _radosgw-assume on fpath ([#176](https://github.com/fitbeard/radosgw-assume/issues/176)) ([7bd3b7a](https://github.com/fitbeard/radosgw-assume/commit/7bd3b7aadeded87c0f62b94627ac4e2dfba93b67))

## [2.1.0](https://github.com/fitbeard/radosgw-assume/compare/v2.0.5...v2.1.0) (2026-12-03)


### Features

* add bash, zsh, and fish shell completions with dynamic profiles ([#169](https://github.com/fitbeard/radosgw-assume/issues/169)) ([d9563e4](https://github.com/fitbeard/radosgw-assume/commit/d9563e4aceb16f1fc9000ff5cfa37327fc9f5a5b))
* add configurable browser callback port and auth timeout ([#160](https://github.com/fitbeard/radosgw-assume/issues/160)) ([53b86d3](https://github.com/fitbeard/radosgw-assume/commit/53b86d3e2fb9f3edc2e4731c95d3a1b6b71518c7))
* add doctor command for preflight diagnostics ([#167](https://github.com/fitbeard/radosgw-assume/issues/167)) ([fcc26ef](https://github.com/fitbeard/radosgw-assume/commit/fcc26ef1977485eb75895eba8eae19330e52cdf9))
* add multi-shell and structured export formats (posix, fish, dotenv, json) ([#166](https://github.com/fitbeard/radosgw-assume/issues/166)) ([c4225c7](https://github.com/fitbeard/radosgw-assume/commit/c4225c7ed1ca7507abf40bc3e471baaad607f2e6))
* add opt-in QR code display for device authentication ([#161](https://github.com/fitbeard/radosgw-assume/issues/161)) ([3b35bef](https://github.com/fitbeard/radosgw-assume/commit/3b35befe809570e4b170defe38a1f2dc0115a88b))
* add per-profile cache clear and TTL details in cache status ([#164](https://github.com/fitbeard/radosgw-assume/issues/164)) ([0830975](https://github.com/fitbeard/radosgw-assume/commit/08309754c6fd07a6b46fa70fe2c8389499a53c60))
* add status command to inspect active shell session ([#168](https://github.com/fitbeard/radosgw-assume/issues/168)) ([f657cf4](https://github.com/fitbeard/radosgw-assume/commit/f657cf470e4271fa4b9beb1fd0ee00e1cbbb4fd3))
* package and install shell completions via GoReleaser and Homebrew ([#174](https://github.com/fitbeard/radosgw-assume/issues/174)) ([011b79f](https://github.com/fitbeard/radosgw-assume/commit/011b79f268413bbb4722817e9985b3119d6e6783))
* send User-Agent header on OIDC and STS HTTP requests ([#156](https://github.com/fitbeard/radosgw-assume/issues/156)) ([ba3e974](https://github.com/fitbeard/radosgw-assume/commit/ba3e974c713dca1ef46a4e0686cdbd5b1c3b1a2e))
* share credential cache across exec, shell, and export modes ([#165](https://github.com/fitbeard/radosgw-assume/issues/165)) ([93345e5](https://github.com/fitbeard/radosgw-assume/commit/93345e55c77ede0f745a8f4164bba55a8bfd593e))
* show profile metadata and warm cache TTL in interactive selector ([#170](https://github.com/fitbeard/radosgw-assume/issues/170)) ([ced1456](https://github.com/fitbeard/radosgw-assume/commit/ced1456600278d580f3015e17b3f28f4840bfe3b))
* support --flag=value syntax, -V/--version, and version --help ([#155](https://github.com/fitbeard/radosgw-assume/issues/155)) ([ed3ec38](https://github.com/fitbeard/radosgw-assume/commit/ed3ec384d555fa49cc62c555b196f50b7d0691b4))
* support AWS_CONFIG_FILE and --config flag ([#152](https://github.com/fitbeard/radosgw-assume/issues/152)) ([e17d467](https://github.com/fitbeard/radosgw-assume/commit/e17d4673f704dd284aa670e6ab6fc384707a8bdf))
* support custom CA bundles via ca_bundle and AWS_CA_BUNDLE ([#153](https://github.com/fitbeard/radosgw-assume/issues/153)) ([3a40e3a](https://github.com/fitbeard/radosgw-assume/commit/3a40e3aee457c789275c1310fd28a552f24ff8c3))
* support OIDC token files for token authentication ([#159](https://github.com/fitbeard/radosgw-assume/issues/159)) ([4d6a5a6](https://github.com/fitbeard/radosgw-assume/commit/4d6a5a63d2763eb475baf4c36cab90ceb3191e62))
* support per-profile and environment session duration ([#163](https://github.com/fitbeard/radosgw-assume/issues/163)) ([8a791bc](https://github.com/fitbeard/radosgw-assume/commit/8a791bc41d60326492193d8c927264091e712fae))
* support selectable OIDC token type (access_token or id_token) ([#162](https://github.com/fitbeard/radosgw-assume/issues/162)) ([c2d5111](https://github.com/fitbeard/radosgw-assume/commit/c2d5111d08ec32a24be606f34fd295ddf4a0bb99))


### Bug Fixes

* clean up orphaned cache locks and keep cache inspection read-only ([#148](https://github.com/fitbeard/radosgw-assume/issues/148)) ([0286622](https://github.com/fitbeard/radosgw-assume/commit/0286622540430af42225498f10e93216e28d22ee))
* correct setup docs examples and get_token.py validation ([#151](https://github.com/fitbeard/radosgw-assume/issues/151)) ([d3c2dee](https://github.com/fitbeard/radosgw-assume/commit/d3c2dee35c2273f58d7a069757769d48b168144f))
* filter un-assumable profiles and sort discovered profiles ([#154](https://github.com/fitbeard/radosgw-assume/issues/154)) ([0e4efc6](https://github.com/fitbeard/radosgw-assume/commit/0e4efc6634d16d39ede6c0fb7b1d2a074bd328f7))
* harden Unix browser launcher and remove unused Windows branch ([#158](https://github.com/fitbeard/radosgw-assume/issues/158)) ([19e602b](https://github.com/fitbeard/radosgw-assume/commit/19e602b40ea63f36872de2b23ceeab3220329ca3))
* honor context cancellation while waiting for cache locks ([#149](https://github.com/fitbeard/radosgw-assume/issues/149)) ([79983b0](https://github.com/fitbeard/radosgw-assume/commit/79983b09c50edf98b2634cd1b2a9127f02a57ec3))
* honor inherited role_session_name from source_profile ([#143](https://github.com/fitbeard/radosgw-assume/issues/143)) ([8270d44](https://github.com/fitbeard/radosgw-assume/commit/8270d44adbea7144a191f7bb64f121caf78c7310))
* listen on both IPv4 and IPv6 loopback for browser callback ([#146](https://github.com/fitbeard/radosgw-assume/issues/146)) ([3f0d61c](https://github.com/fitbeard/radosgw-assume/commit/3f0d61cb33c59e0e61c8833dbbcfaed9efd4f7b4))
* route source_profile verbose output to configured writer ([#150](https://github.com/fitbeard/radosgw-assume/issues/150)) ([9c81dbe](https://github.com/fitbeard/radosgw-assume/commit/9c81dbeb9e35ea8f491c6326cca63bc78fe3bec8))
* validate OAuth state in browser callback handler ([#145](https://github.com/fitbeard/radosgw-assume/issues/145)) ([6073691](https://github.com/fitbeard/radosgw-assume/commit/60736914b8472fa6ce15674b2f31c2160b1545f3))
* validate role_session_name from config and environment ([#144](https://github.com/fitbeard/radosgw-assume/issues/144)) ([09f5624](https://github.com/fitbeard/radosgw-assume/commit/09f5624e58ce43ab145e68f8fe4637fbb7930681))
* wrap fish_prompt for authenticated Fish shells ([#147](https://github.com/fitbeard/radosgw-assume/issues/147)) ([bf937b7](https://github.com/fitbeard/radosgw-assume/commit/bf937b71f2899a3561c7ea217766948446fc03f1))


### Documentation

* remove filler content and fix inaccuracies across README and guides ([#171](https://github.com/fitbeard/radosgw-assume/issues/171)) ([30f70cd](https://github.com/fitbeard/radosgw-assume/commit/30f70cdb99886f98a9a79b31df1be171685d7779))


### Miscellaneous

* **ci:** enable race detector and go vet in test workflow ([#157](https://github.com/fitbeard/radosgw-assume/issues/157)) ([6dd19d2](https://github.com/fitbeard/radosgw-assume/commit/6dd19d2c74836f7c49bb23790a1fcd3706618755))
* **deps:** Bump charm.land/lipgloss/v2 from 2.1.0 to 2.1.1 ([#140](https://github.com/fitbeard/radosgw-assume/issues/140)) ([f0ee2f3](https://github.com/fitbeard/radosgw-assume/commit/f0ee2f3faeb8325fa45a23d0c19cc5928f2a677e))
* **deps:** Bump github.com/aws/smithy-go from 1.28.9 to 1.28.11 ([#142](https://github.com/fitbeard/radosgw-assume/issues/142)) ([291de5a](https://github.com/fitbeard/radosgw-assume/commit/291de5a2eda9d6337faeecf55f2e97db33b64cfe))
* **deps:** Bump the aws-sdk group across 1 directory with 2 updates ([#141](https://github.com/fitbeard/radosgw-assume/issues/141)) ([026300b](https://github.com/fitbeard/radosgw-assume/commit/026300b2b75fa7179e0c8fe4d835c4d501e670ed))
* migrate Homebrew tap to fitbeard/homebrew-tap ([#173](https://github.com/fitbeard/radosgw-assume/issues/173)) ([8c9c38b](https://github.com/fitbeard/radosgw-assume/commit/8c9c38b72f1dcefdbddcfaad9e91a3316ae0c984))

## [2.0.5](https://github.com/fitbeard/radosgw-assume/compare/v2.0.4...v2.0.5) (2026-11-16)


### Miscellaneous

* **deps:** Bump charm.land/lipgloss/v2 from 2.0.6 to 2.1.0 ([#136](https://github.com/fitbeard/radosgw-assume/issues/136)) ([e629e33](https://github.com/fitbeard/radosgw-assume/commit/e629e335260f61e41323a095b3d654440eb87ab8))
* **deps:** Bump golang.org/x/sys from 0.49.0 to 0.50.0 ([#137](https://github.com/fitbeard/radosgw-assume/issues/137)) ([c6d59c6](https://github.com/fitbeard/radosgw-assume/commit/c6d59c6af8e2e8d594f31370e27b25664477f497))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.3 to 1.68.0 ([#138](https://github.com/fitbeard/radosgw-assume/issues/138)) ([6c1cde4](https://github.com/fitbeard/radosgw-assume/commit/6c1cde44c9259a87652d83f96cf2675282b5f7fd))
* **deps:** Bump the aws-sdk group across 1 directory with 2 updates ([#133](https://github.com/fitbeard/radosgw-assume/issues/133)) ([2588c13](https://github.com/fitbeard/radosgw-assume/commit/2588c1387e35cad77805c86190ac4c1af7fe3b81))

## [2.0.4](https://github.com/fitbeard/radosgw-assume/compare/v2.0.3...v2.0.4) (2026-11-02)


### Bug Fixes

* emit postflight_steps in the Homebrew cask ([#131](https://github.com/fitbeard/radosgw-assume/issues/131)) ([b7bb704](https://github.com/fitbeard/radosgw-assume/commit/b7bb704f94a697f4cbfceefc1e28435188be99fc))


### Miscellaneous

* **deps:** Bump github.com/aws/smithy-go from 1.28.5 to 1.28.7 ([#130](https://github.com/fitbeard/radosgw-assume/issues/130)) ([765f4e0](https://github.com/fitbeard/radosgw-assume/commit/765f4e03c964b7f4f4e340e714a54d270e87b32f))
* **deps:** Bump the aws-sdk group with 2 updates ([#128](https://github.com/fitbeard/radosgw-assume/issues/128)) ([bd6c109](https://github.com/fitbeard/radosgw-assume/commit/bd6c10994dc6c515ce8af3414cd22b9cf5e9720c))

## [2.0.3](https://github.com/fitbeard/radosgw-assume/compare/v2.0.2...v2.0.3) (2026-10-22)


### Miscellaneous

* **deps:** Bump github.com/aws/smithy-go from 1.28.1 to 1.28.5 ([#126](https://github.com/fitbeard/radosgw-assume/issues/126)) ([253bd88](https://github.com/fitbeard/radosgw-assume/commit/253bd885a2525f0290b65a26c49f94e5267c6b65))
* **deps:** Bump golang.org/x/sys from 0.48.0 to 0.49.0 ([#124](https://github.com/fitbeard/radosgw-assume/issues/124)) ([ee50995](https://github.com/fitbeard/radosgw-assume/commit/ee509957450b2040640eb410dee66c3206d21518))
* **deps:** Bump the aws-sdk group with 2 updates ([#123](https://github.com/fitbeard/radosgw-assume/issues/123)) ([dd804a4](https://github.com/fitbeard/radosgw-assume/commit/dd804a46bea6ae85a4ddcc3b3b06996253c0853a))

## [2.0.2](https://github.com/fitbeard/radosgw-assume/compare/v2.0.1...v2.0.2) (2026-09-25)


### Bug Fixes

* soften terminal credential export notice ([#120](https://github.com/fitbeard/radosgw-assume/issues/120)) ([cdd477d](https://github.com/fitbeard/radosgw-assume/commit/cdd477d75566dd7dc6394ea52dec37a1177c366e))


### Miscellaneous

* **deps:** Bump the aws-sdk group with 2 updates ([#119](https://github.com/fitbeard/radosgw-assume/issues/119)) ([2c0ba9e](https://github.com/fitbeard/radosgw-assume/commit/2c0ba9e7478d5cd03a983e8e5d5861a78866f76b))

## [2.0.1](https://github.com/fitbeard/radosgw-assume/compare/v2.0.0...v2.0.1) (2026-09-15)


### Bug Fixes

* temporary fix for Homebrew cask release ([#117](https://github.com/fitbeard/radosgw-assume/issues/117)) ([450f171](https://github.com/fitbeard/radosgw-assume/commit/450f1710b8efc91c2b601c03ecb473abe8b4fda5))


### Miscellaneous

* **deps:** Bump github.com/aws/smithy-go from 1.27.8 to 1.28.1 ([#114](https://github.com/fitbeard/radosgw-assume/issues/114)) ([8e7d789](https://github.com/fitbeard/radosgw-assume/commit/8e7d7893d1277f9b1d8c6efda60aaca609054018))
* **deps:** Bump golang.org/x/sys from 0.47.0 to 0.48.0 ([#116](https://github.com/fitbeard/radosgw-assume/issues/116)) ([8ace350](https://github.com/fitbeard/radosgw-assume/commit/8ace3501585aa9ab668e29642ef8b7eb1d2fda5e))
* **deps:** Bump the aws-sdk group with 2 updates ([#112](https://github.com/fitbeard/radosgw-assume/issues/112)) ([0cc788e](https://github.com/fitbeard/radosgw-assume/commit/0cc788e105929247a8eebcf04504310bde5d9d26))

## [2.0.0](https://github.com/fitbeard/radosgw-assume/compare/v1.5.0...v2.0.0) (2026-08-18)


### ⚠ BREAKING CHANGES

* require profile selection through flag ([#76](https://github.com/fitbeard/radosgw-assume/issues/76))

### Features

* add authenticated shell command ([#80](https://github.com/fitbeard/radosgw-assume/issues/80)) ([0b7f8c8](https://github.com/fitbeard/radosgw-assume/commit/0b7f8c843b68ce32a104e100e2824c50b53c03e7))
* add AWS credential_process command ([#87](https://github.com/fitbeard/radosgw-assume/issues/87)) ([1a3bd1b](https://github.com/fitbeard/radosgw-assume/commit/1a3bd1bbf2e40cfa3ea4116c2c00e75bfa87e9d8))
* add core performance baselines ([#110](https://github.com/fitbeard/radosgw-assume/issues/110)) ([39b10aa](https://github.com/fitbeard/radosgw-assume/commit/39b10aafb715d5f9d15b37609fec1385795c4465))
* add credential cache management ([#90](https://github.com/fitbeard/radosgw-assume/issues/90)) ([a9cd597](https://github.com/fitbeard/radosgw-assume/commit/a9cd597f19a86a02d5ed26da080e0c5b4efbc05a))
* add exec command ([#79](https://github.com/fitbeard/radosgw-assume/issues/79)) ([08d7ea4](https://github.com/fitbeard/radosgw-assume/commit/08d7ea4fb59b40183d3cb092996ec92f928a7fac))
* cache credential_process credentials securely ([#88](https://github.com/fitbeard/radosgw-assume/issues/88)) ([2c328a8](https://github.com/fitbeard/radosgw-assume/commit/2c328a8482aea4cf11c5ffbb43d2af5f23b04e90))
* centralize HTTP client construction ([#82](https://github.com/fitbeard/radosgw-assume/issues/82)) ([25901c4](https://github.com/fitbeard/radosgw-assume/commit/25901c4120d230a8fdd984ca3b98021d494e1587))
* consolidate OIDC token handling ([#83](https://github.com/fitbeard/radosgw-assume/issues/83)) ([1d8d741](https://github.com/fitbeard/radosgw-assume/commit/1d8d741624113c2043ba451b42349c2448cd8fc6))
* discover OIDC provider endpoints ([#84](https://github.com/fitbeard/radosgw-assume/issues/84)) ([309e3ee](https://github.com/fitbeard/radosgw-assume/commit/309e3ee62e1921737e527c8b67031c6e38001354))
* require profile selection through flag ([#76](https://github.com/fitbeard/radosgw-assume/issues/76)) ([646aae8](https://github.com/fitbeard/radosgw-assume/commit/646aae846fc1f3b21875f2c42914014da6c02a17))
* separate authenticated shell components ([#97](https://github.com/fitbeard/radosgw-assume/issues/97)) ([68d52b6](https://github.com/fitbeard/radosgw-assume/commit/68d52b613d6d402adf692e3243cbd1a2930be7e3))
* separate browser authentication components ([#95](https://github.com/fitbeard/radosgw-assume/issues/95)) ([51ca6a6](https://github.com/fitbeard/radosgw-assume/commit/51ca6a6bdf0cc2c390e238986f8347f490cbbdb0))
* separate CLI action execution ([#94](https://github.com/fitbeard/radosgw-assume/issues/94)) ([3c093cf](https://github.com/fitbeard/radosgw-assume/commit/3c093cf3e720c26e9416be1bb1936fa2f406a6b8))
* separate configuration loading and resolution ([#99](https://github.com/fitbeard/radosgw-assume/issues/99)) ([3280dd9](https://github.com/fitbeard/radosgw-assume/commit/3280dd9e8873e544c88108ee1421e9457eacb69e))
* separate credential cache components ([#98](https://github.com/fitbeard/radosgw-assume/issues/98)) ([2568227](https://github.com/fitbeard/radosgw-assume/commit/2568227b532d50c8cde1a5b183aabedf4fa9da2e))
* separate credential orchestration components ([#100](https://github.com/fitbeard/radosgw-assume/issues/100)) ([c51265e](https://github.com/fitbeard/radosgw-assume/commit/c51265e5676437da886600aae792afd37dba6359))
* separate device authentication components ([#102](https://github.com/fitbeard/radosgw-assume/issues/102)) ([978bc8c](https://github.com/fitbeard/radosgw-assume/commit/978bc8c65a16461604908bbf38f2a94e52a508b5))
* separate device authentication components ([#103](https://github.com/fitbeard/radosgw-assume/issues/103)) ([4864418](https://github.com/fitbeard/radosgw-assume/commit/4864418122810510dbf39019a1c375a19cae2f5b))
* separate OIDC authentication helpers ([#96](https://github.com/fitbeard/radosgw-assume/issues/96)) ([5a411ac](https://github.com/fitbeard/radosgw-assume/commit/5a411ac6dadf26bd2b27149a7f64606ee824a73f))
* separate STS request and error handling ([#101](https://github.com/fitbeard/radosgw-assume/issues/101)) ([ad25cfc](https://github.com/fitbeard/radosgw-assume/commit/ad25cfcb205c132a5ea5020e1d37af52ac3d72b4))
* simplify browser authentication orchestration ([#108](https://github.com/fitbeard/radosgw-assume/issues/108)) ([26dd4b7](https://github.com/fitbeard/radosgw-assume/commit/26dd4b7d30ebd24d36c4319ff30f0780b41f90ff))
* use typed credential request options ([#107](https://github.com/fitbeard/radosgw-assume/issues/107)) ([142fffe](https://github.com/fitbeard/radosgw-assume/commit/142fffef8cc47692c3a6e604c2d62d6d1de18ba3))
* use typed OIDC authentication options ([#105](https://github.com/fitbeard/radosgw-assume/issues/105)) ([8c27c28](https://github.com/fitbeard/radosgw-assume/commit/8c27c287664153c3cd1744f55022fd2f57ca556f))
* use typed STS assume-role options ([#106](https://github.com/fitbeard/radosgw-assume/issues/106)) ([1dbdae2](https://github.com/fitbeard/radosgw-assume/commit/1dbdae24075085fed4ab4791d5e0746e4f82acf3))


### Bug Fixes

* harden network error handling ([#78](https://github.com/fitbeard/radosgw-assume/issues/78)) ([c7839fd](https://github.com/fitbeard/radosgw-assume/commit/c7839fd145ffc3408c877d58c97695f32c44f270))
* harden OIDC response handling ([#77](https://github.com/fitbeard/radosgw-assume/issues/77)) ([180bc6d](https://github.com/fitbeard/radosgw-assume/commit/180bc6db4c7f20b1f9758f3b31cfeee2e7926c6a))
* harden source profile resolution ([#75](https://github.com/fitbeard/radosgw-assume/issues/75)) ([ac40c6e](https://github.com/fitbeard/radosgw-assume/commit/ac40c6eed6173f12fdf9802872d74dbd547684af))
* honor OIDC device authorization expiry ([#91](https://github.com/fitbeard/radosgw-assume/issues/91)) ([7023795](https://github.com/fitbeard/radosgw-assume/commit/7023795c485a2fa8be9e48c7012f8184b5d2838b))
* improve secure random string generation ([#81](https://github.com/fitbeard/radosgw-assume/issues/81)) ([d93ee78](https://github.com/fitbeard/radosgw-assume/commit/d93ee78d951293aaf821bc76d57a7d5b0dda408b))
* prevent accidental credential output to terminal ([#109](https://github.com/fitbeard/radosgw-assume/issues/109)) ([c5d6221](https://github.com/fitbeard/radosgw-assume/commit/c5d6221c14dd6329546b0cda5c7e8d57339ade95))
* propagate context through authentication requests ([#93](https://github.com/fitbeard/radosgw-assume/issues/93)) ([a2e306c](https://github.com/fitbeard/radosgw-assume/commit/a2e306c5bbade5abba0b384190ffff638a7e3e81))
* remove obsolete configuration APIs ([#85](https://github.com/fitbeard/radosgw-assume/issues/85)) ([044f322](https://github.com/fitbeard/radosgw-assume/commit/044f3221c50ea8f298a8b25d13fbc7c1f8848079))
* separate command argument parsing ([#92](https://github.com/fitbeard/radosgw-assume/issues/92)) ([8ef91de](https://github.com/fitbeard/radosgw-assume/commit/8ef91dec1e0dc03d78201e16cd35bb82754d1fa0))
* support interactive exports through source ([#86](https://github.com/fitbeard/radosgw-assume/issues/86)) ([3180c44](https://github.com/fitbeard/radosgw-assume/commit/3180c4463cd8c22541480ef6d65ac61c46486fa8))
* validate configuration values consistently ([#104](https://github.com/fitbeard/radosgw-assume/issues/104)) ([0aa6536](https://github.com/fitbeard/radosgw-assume/commit/0aa65361f4dccd1cc7da388f8b244d093ce0bb46))
* validate STS credential responses ([#74](https://github.com/fitbeard/radosgw-assume/issues/74)) ([6c68118](https://github.com/fitbeard/radosgw-assume/commit/6c681188043d08c1791fee9e04b2d541fe47af50))


### Miscellaneous

* **deps:** Bump charm.land/lipgloss/v2 from 2.0.1 to 2.0.6 ([#89](https://github.com/fitbeard/radosgw-assume/issues/89)) ([3125d34](https://github.com/fitbeard/radosgw-assume/commit/3125d34feb366e53d43eae68398ba503b284a430))

## [1.5.0](https://github.com/fitbeard/radosgw-assume/compare/v1.4.4...v1.5.0) (2026-08-11)


### Features

* cleanup and switch to golang 1.26 ([#62](https://github.com/fitbeard/radosgw-assume/issues/62)) ([a663df8](https://github.com/fitbeard/radosgw-assume/commit/a663df8f33131ca4e71627a27c929b64d4c5da9e))
* make AWS config loading deterministic ([#71](https://github.com/fitbeard/radosgw-assume/issues/71)) ([ac06ffd](https://github.com/fitbeard/radosgw-assume/commit/ac06ffd68da2f3052cefaf9d9b0870759f490b6e))
* make browser authentication flow testable ([#68](https://github.com/fitbeard/radosgw-assume/issues/68)) ([7c1d8f4](https://github.com/fitbeard/radosgw-assume/commit/7c1d8f406d5943c80617bd7eb1a1fd903502eb52))
* make device authentication flow testable ([#69](https://github.com/fitbeard/radosgw-assume/issues/69)) ([024876e](https://github.com/fitbeard/radosgw-assume/commit/024876eebf7022598712bd29a658fca4526775a8))


### Bug Fixes

* bound OIDC and STS request durations ([#65](https://github.com/fitbeard/radosgw-assume/issues/65)) ([6a5bdd2](https://github.com/fitbeard/radosgw-assume/commit/6a5bdd2ad4bb3f29a4dc2bd65bebd95adf7cc297))
* close device polling responses promptly and set PKCE method for device auth ([#63](https://github.com/fitbeard/radosgw-assume/issues/63)) ([7cebbe2](https://github.com/fitbeard/radosgw-assume/commit/7cebbe2fd1b2a2f5c90ffd71b1f24ad2782f2a53))
* harden browser callback lifecycle ([#64](https://github.com/fitbeard/radosgw-assume/issues/64)) ([5054241](https://github.com/fitbeard/radosgw-assume/commit/50542416fa3d777b5214d5cfffdca7362460e822))
* make progress indicator shutdown idempotent ([#70](https://github.com/fitbeard/radosgw-assume/issues/70)) ([3fe03c4](https://github.com/fitbeard/radosgw-assume/commit/3fe03c4d84055222c8dc69bfa5610c8286958a70))


### Documentation

* fix AWS config keys in README ([#72](https://github.com/fitbeard/radosgw-assume/issues/72)) ([ea57a1f](https://github.com/fitbeard/radosgw-assume/commit/ea57a1f55bd4b7fd1e87ca982cec78d2e87bcaff))

## [1.4.4](https://github.com/fitbeard/radosgw-assume/compare/v1.4.3...v1.4.4) (2026-08-06)


### Miscellaneous

* **deps:** Bump actions/checkout from 6 to 7 ([#51](https://github.com/fitbeard/radosgw-assume/issues/51)) ([7b5499b](https://github.com/fitbeard/radosgw-assume/commit/7b5499bc80aad0ce0f315fc71ccd18ed30bd8406))
* **deps:** Bump actions/setup-go from 6 to 7 ([#55](https://github.com/fitbeard/radosgw-assume/issues/55)) ([1adc1da](https://github.com/fitbeard/radosgw-assume/commit/1adc1dafe026946b3aee90b43c31c49162ebba25))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#54](https://github.com/fitbeard/radosgw-assume/issues/54)) ([437fbfc](https://github.com/fitbeard/radosgw-assume/commit/437fbfc92fe8e6cae883f821311ada5b8dc0e8c6))
* **deps:** Bump github.com/aws/smithy-go from 1.27.3 to 1.27.4 ([#56](https://github.com/fitbeard/radosgw-assume/issues/56)) ([55af1c4](https://github.com/fitbeard/radosgw-assume/commit/55af1c48dff2bcaafe7b558ff13d2fcf50170bf7))
* **deps:** Bump github.com/aws/smithy-go from 1.27.4 to 1.27.6 ([#58](https://github.com/fitbeard/radosgw-assume/issues/58)) ([7ef4cdf](https://github.com/fitbeard/radosgw-assume/commit/7ef4cdfb1d6a76c04a982a408048cdbec88b80b0))
* **deps:** Bump the aws-sdk group with 2 updates ([#53](https://github.com/fitbeard/radosgw-assume/issues/53)) ([a110a4c](https://github.com/fitbeard/radosgw-assume/commit/a110a4cd3fcc6a0d2952150a77a71b7d5021fb18))
* **deps:** Bump the aws-sdk group with 2 updates ([#57](https://github.com/fitbeard/radosgw-assume/issues/57)) ([fa5d301](https://github.com/fitbeard/radosgw-assume/commit/fa5d301154ff6a86425cc56a4ee07d3018186b5f))

## [1.4.3](https://github.com/fitbeard/radosgw-assume/compare/v1.4.2...v1.4.3) (2026-06-17)


### Miscellaneous

* **deps:** Bump github.com/aws/smithy-go from 1.27.1 to 1.27.2 ([#47](https://github.com/fitbeard/radosgw-assume/issues/47)) ([5059e06](https://github.com/fitbeard/radosgw-assume/commit/5059e067b01a14fb8324bcf0ff16f8fe88e26d7b))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.2 to 1.67.3 ([#49](https://github.com/fitbeard/radosgw-assume/issues/49)) ([12a1b0c](https://github.com/fitbeard/radosgw-assume/commit/12a1b0c35f66bb9b57659a371fb0dc6ba4476c3b))
* **deps:** Bump the aws-sdk group with 2 updates ([#44](https://github.com/fitbeard/radosgw-assume/issues/44)) ([48f6af7](https://github.com/fitbeard/radosgw-assume/commit/48f6af7e4df7f04668153be74731969a7b97ae76))
* **deps:** Bump the aws-sdk group with 2 updates ([#46](https://github.com/fitbeard/radosgw-assume/issues/46)) ([1a42159](https://github.com/fitbeard/radosgw-assume/commit/1a42159ad3fcf821c8f3d3958e3fd304e9bbce01))
* **deps:** Bump the aws-sdk group with 2 updates ([#48](https://github.com/fitbeard/radosgw-assume/issues/48)) ([cda87a4](https://github.com/fitbeard/radosgw-assume/commit/cda87a4710c6f24a4f120e17fad792b30fa1665f))

## [1.4.2](https://github.com/fitbeard/radosgw-assume/compare/v1.4.1...v1.4.2) (2026-05-06)


### Miscellaneous

* **deps:** Bump github.com/aws/smithy-go from 1.25.0 to 1.25.1 ([#39](https://github.com/fitbeard/radosgw-assume/issues/39)) ([1c01a48](https://github.com/fitbeard/radosgw-assume/commit/1c01a48bfd3db6f23805b0084fa576f25e36966a))
* **deps:** Bump googleapis/release-please-action from 4 to 5 ([#40](https://github.com/fitbeard/radosgw-assume/issues/40)) ([7d187eb](https://github.com/fitbeard/radosgw-assume/commit/7d187ebf5338444ab5e41ae53a9a091a1715c8b1))
* **deps:** Bump gopkg.in/ini.v1 from 1.67.1 to 1.67.2 ([#42](https://github.com/fitbeard/radosgw-assume/issues/42)) ([c9aca5d](https://github.com/fitbeard/radosgw-assume/commit/c9aca5d19dc6fa0ac04943dab158eaa2cc4a4231))
* **deps:** Bump the aws-sdk group with 2 updates ([#37](https://github.com/fitbeard/radosgw-assume/issues/37)) ([6fb6df5](https://github.com/fitbeard/radosgw-assume/commit/6fb6df5ca53a9e94c1619bc02c9aa9914d010267))
* **deps:** Bump the aws-sdk group with 2 updates ([#41](https://github.com/fitbeard/radosgw-assume/issues/41)) ([8f17a92](https://github.com/fitbeard/radosgw-assume/commit/8f17a922f01bd48fb858bf67ddcba89b57ea3a8f))

## [1.4.1](https://github.com/fitbeard/radosgw-assume/compare/v1.4.0...v1.4.1) (2026-04-14)


### Bug Fixes

* remove the quarantine bit from the binary on MacOS ([#35](https://github.com/fitbeard/radosgw-assume/issues/35)) ([55595c3](https://github.com/fitbeard/radosgw-assume/commit/55595c34410310f6d34d751d3e18d57f4cb78542))

## [1.4.0](https://github.com/fitbeard/radosgw-assume/compare/v1.3.0...v1.4.0) (2026-04-14)


### Features

* update release-please config ([#25](https://github.com/fitbeard/radosgw-assume/issues/25)) ([6e74d4b](https://github.com/fitbeard/radosgw-assume/commit/6e74d4bcdb231edf1b3005664878e915d6d67a2a))


### Miscellaneous

* **deps:** Bump github.com/aws/aws-sdk-go-v2 from 1.41.2 to 1.41.3 ([#24](https://github.com/fitbeard/radosgw-assume/issues/24)) ([ca646bf](https://github.com/fitbeard/radosgw-assume/commit/ca646bf4a58768d838e317b6fd5b8ec00f74d4c2))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#19](https://github.com/fitbeard/radosgw-assume/issues/19)) ([3cce704](https://github.com/fitbeard/radosgw-assume/commit/3cce7040b16f1a3740c3382b6752a84375ae854f))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#22](https://github.com/fitbeard/radosgw-assume/issues/22)) ([5346d77](https://github.com/fitbeard/radosgw-assume/commit/5346d77b7c2334c83a4796a830e3db2111fe3bfb))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/service/sts ([#28](https://github.com/fitbeard/radosgw-assume/issues/28)) ([6eeedba](https://github.com/fitbeard/radosgw-assume/commit/6eeedba646596537dced0e822acf84109cf84a26))
* **deps:** Bump github.com/aws/smithy-go from 1.24.2 to 1.24.3 ([#31](https://github.com/fitbeard/radosgw-assume/issues/31)) ([2f0cf95](https://github.com/fitbeard/radosgw-assume/commit/2f0cf95406a806e225f07ccb991fc0c276a99279))
* **deps:** Bump goreleaser/goreleaser-action from 6 to 7 ([#18](https://github.com/fitbeard/radosgw-assume/issues/18)) ([b06475b](https://github.com/fitbeard/radosgw-assume/commit/b06475bbd8d7cb979ca4646cf328d8231fa2eea9))
* **deps:** Bump the aws-sdk group with 2 updates ([#33](https://github.com/fitbeard/radosgw-assume/issues/33)) ([ab395c9](https://github.com/fitbeard/radosgw-assume/commit/ab395c9df9109028eb0f6be1e4df357eef35c196))
* update README ([#17](https://github.com/fitbeard/radosgw-assume/issues/17)) ([fda3c5c](https://github.com/fitbeard/radosgw-assume/commit/fda3c5ce55a23da08f233105c38bce04ddaeb299))
* update release configuration ([#32](https://github.com/fitbeard/radosgw-assume/issues/32)) ([cc3ea36](https://github.com/fitbeard/radosgw-assume/commit/cc3ea36d2c81370a4ea3973b4f416603b9f78a7e))

## [1.3.0](https://github.com/fitbeard/radosgw-assume/compare/v1.2.0...v1.3.0) (2026-02-10)


### Features

* add brew release ([4ab6fc3](https://github.com/fitbeard/radosgw-assume/commit/4ab6fc3486fd58644c7dc583e82ca0e015f41860))

## [1.2.0](https://github.com/fitbeard/radosgw-assume/compare/v1.1.0...v1.2.0) (2026-01-30)


### Features

* add custom role_session_name option ([bcab432](https://github.com/fitbeard/radosgw-assume/commit/bcab4323298628b5cd9e0aff67aa2887012625dd))

## [1.1.0](https://github.com/fitbeard/radosgw-assume/compare/v1.0.0...v1.1.0) (2026-01-27)


### Features

* add kubernetes examples ([483afe5](https://github.com/fitbeard/radosgw-assume/commit/483afe5249db0e00b5a15b02094ae60d1abfdf43))
* add kubernetes examples ([211b6db](https://github.com/fitbeard/radosgw-assume/commit/211b6dbc2391542750647f39fbd65e413b11ddc4))
* improve error handling messages ([#13](https://github.com/fitbeard/radosgw-assume/issues/13)) ([1bc42b5](https://github.com/fitbeard/radosgw-assume/commit/1bc42b52c63682494e4907af06a3077e2222bbee))


### Bug Fixes

* remove duplicated code ([#12](https://github.com/fitbeard/radosgw-assume/issues/12)) ([daf134e](https://github.com/fitbeard/radosgw-assume/commit/daf134e272d9019c051d54033a21c936e41993a6))

## 1.0.0 (2025-12-11)


### Features

* Add documentation and examples ([bb58272](https://github.com/fitbeard/radosgw-assume/commit/bb58272d3f2348126c512c19a2bad00f9e9ce465))
* Add documentation and examples ([6a34c62](https://github.com/fitbeard/radosgw-assume/commit/6a34c62f5949f77c8990a57ff8556421ab172ecd))


### Bug Fixes

* naming pattern ([f6ea0f4](https://github.com/fitbeard/radosgw-assume/commit/f6ea0f48c97bc0265f7206f6a0f16734f22eb62c))
