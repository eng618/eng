<a name="unreleased"></a>

## [1.72.0](https://github.com/eng618/eng/compare/v1.71.0...v1.72.0) (2027-01-02)


### Features

* **clean:** Save and reuse named developer cache profiles ([a87094d](https://github.com/eng618/eng/commit/a87094db393f5566835efa222346f405eea77710))


### Documentation

* Explain how to preview and reuse cleanup profiles across hosts ([2853cbd](https://github.com/eng618/eng/commit/2853cbd1be6bb3e337c2b46acda40a7bb10c34a8))

## [1.71.0](https://github.com/eng618/eng/compare/v1.70.0...v1.71.0) (2027-01-02)


### Features

* **clean:** Show progress for slow scans and honor cancellation before cleanup ([63952b5](https://github.com/eng618/eng/commit/63952b549c2f51a4b7e7b59ae3955509e49832a0))
* **clean:** Update cleanup timeout to 0 for indefinite wait and adjust documentation ([1fa2b9f](https://github.com/eng618/eng/commit/1fa2b9f9ff091270f78392984c381bb01d0fed44))
* **kill:** Preview process names and signals with --dry-run ([ad33d64](https://github.com/eng618/eng/commit/ad33d640106e66022846e75b443739b674454f8e))


### Bug Fixes

* **clean:** Validate requested caches in previews and label optional tasks ([02c00e6](https://github.com/eng618/eng/commit/02c00e6dbe9fbc93b0adb0a04432f4d59d7aa007))
* **compose:** Report unavailable prune prompts as errors ([fa6136c](https://github.com/eng618/eng/commit/fa6136c37ba1df32c899c17923ff8c29cad5fb61))
* **compose:** Show Docker prune scope and default confirmation to no ([f952103](https://github.com/eng618/eng/commit/f952103c69ed0108072ca206f953f34d69e44602))
* **files:** Confirm selected count and size before bulk deletion ([2b7c4c4](https://github.com/eng618/eng/commit/2b7c4c4c60ef0a21e5c5bf7dcda4b8330b7b97b9))
* **git:** Identify failed batch stages and separate skipped pulls ([b3a9ea1](https://github.com/eng618/eng/commit/b3a9ea13de197514c74de4161c9c547dcae9141d))
* **logs:** Point each batch summary to its exact session log ([05febc1](https://github.com/eng618/eng/commit/05febc1907bfae671f23d698d5e884b8b136ff0d))
* **project:** Qualify repository summaries and distinguish blocked pulls ([cb3f692](https://github.com/eng618/eng/commit/cb3f6927eeeb2ea8dc221ffe09d59de178b6e1ed))
* **setup:** Stop Zsh installation when confirmation fails ([b23adc2](https://github.com/eng618/eng/commit/b23adc262d8e22bd84fd2f2e86f0943ae3920e82))
* **ui:** Require terminal input and output for confirmations and multi-selects ([8cb759a](https://github.com/eng618/eng/commit/8cb759afb774143d4f0ea9a7157f96faddda1494))
* **update:** Prevent automatic cleanup approval on timeout ([84d0a2f](https://github.com/eng618/eng/commit/84d0a2f0a9266f0b40584e7d46f2d9fbdb3ad7cd))
* **update:** Return failures from Linux upgrades and selected cleanup tasks ([a17787c](https://github.com/eng618/eng/commit/a17787c6989fc609888a87d96794f3e3d619a9db))


### Documentation

* Describe cleanup scan progress and cancellation ([2e6d078](https://github.com/eng618/eng/commit/2e6d078592c009e3a0c27ff8e55d4c4d6ccaab79))
* Explain prompt behavior over SSH and pipes ([8b66d67](https://github.com/eng618/eng/commit/8b66d678226a2a06b91425ba1ce22130b03213ff))
* Map CLI workflows and prioritize usability improvements ([c6dc517](https://github.com/eng618/eng/commit/c6dc517339c226b1c5f82be13f1357dc1a0d265c))
* Record safer Docker and file deletion workflows ([63516a0](https://github.com/eng618/eng/commit/63516a036f5c23408cca8e38fa84d0539d7bf61e))
* Update batch recovery audit findings ([63888f4](https://github.com/eng618/eng/commit/63888f419f3050cca99d1f372871601eea7b527e))
* Update workflow maps and maintenance audit findings ([918e69a](https://github.com/eng618/eng/commit/918e69a9465754b60e51c859beeb7fd65a9b7f0c))


### Miscellaneous

* **deps:** Update gopsutil to v4.26.12, mergo to v1.1.0, runewidth to v0.0.34, and terminfo to v1.7.0 ([681ff3a](https://github.com/eng618/eng/commit/681ff3ab675669a28a76f12e65a47550a36b78bf))

## [1.70.0](https://github.com/eng618/eng/compare/v1.69.0...v1.70.0) (2026-12-29)


### Features

* **secrets:** Resolve scoped Bitwarden names and audit dotfile mappings ([e02bc14](https://github.com/eng618/eng/commit/e02bc141b679ea045d4c0f29c98beba563cc707c))

## [1.69.0](https://github.com/eng618/eng/compare/v1.68.0...v1.69.0) (2026-12-29)


### Features

* **secrets:** Add per-key conflict detection, interactive resolution and verbose diagnostics ([22365c4](https://github.com/eng618/eng/commit/22365c45116ac2ca743427adfca8198ebdcc7a2e))
* **secrets:** Enhance template handling in push operations and add test for mixed templates and raw secrets ([0ab20a8](https://github.com/eng618/eng/commit/0ab20a89a3cfb071b86f9776267f22949e05d6e8))


### Code Refactoring

* **logging:** Centralize CLI output and enforce logger usage ([6d11d61](https://github.com/eng618/eng/commit/6d11d61d20b74abfaa3bdd5cc701b511c5225de2))

## [1.68.0](https://github.com/eng618/eng/compare/v1.67.0...v1.68.0) (2026-12-29)


### Features

* Enhance dotfiles sync command to manage Bitwarden secrets ([e1959f3](https://github.com/eng618/eng/commit/e1959f379b001f4e29054a5b1912f12f8ee623d1))

## [1.67.0](https://github.com/eng618/eng/compare/v1.66.5...v1.67.0) (2026-12-22)


### Features

* **clean:** Add developer cache cleanup and storage inventory ([a8082ec](https://github.com/eng618/eng/commit/a8082ec161fe9e6a6acb79b4bd77e58dbc24c3fa))
* **project:** Add --yes flag for automatic tag conflict resolution ([2b3e65c](https://github.com/eng618/eng/commit/2b3e65c90834084c77a75fcaa05b72739582f75a))


### Miscellaneous

* Update Go dependencies ([8c16d2b](https://github.com/eng618/eng/commit/8c16d2bcf8a4641f00d93894a80c7bc09a07e0d5))

## [1.66.5](https://github.com/eng618/eng/compare/v1.66.4...v1.66.5) (2026-12-02)


### Code Refactoring

* Extract openURL to internal/browser package ([#186](https://github.com/eng618/eng/issues/186)) ([dc6b242](https://github.com/eng618/eng/commit/dc6b242eebde7133d08941d40131cd347319b10e))

## [1.66.4](https://github.com/eng618/eng/compare/v1.66.3...v1.66.4) (2026-12-02)


### Build System

* **deps:** Bump github.com/sergi/go-diff from 1.4.0 to 1.4.5 ([#213](https://github.com/eng618/eng/issues/213)) ([d2f26b2](https://github.com/eng618/eng/commit/d2f26b2250031dc7a6cad13f1f970fef27f46b06))
* **deps:** Bump github.com/spf13/pflag from 1.0.10 to 1.1.0 ([#212](https://github.com/eng618/eng/issues/212)) ([b50b560](https://github.com/eng618/eng/commit/b50b560b1097b1998d7d6765c6648f99f83fa97e))
* **deps:** Bump golang.org/x/sync from 0.24.0 to 0.25.0 ([#210](https://github.com/eng618/eng/issues/210)) ([fb2cd92](https://github.com/eng618/eng/commit/fb2cd9220cded19537770b09e109ef444a1e94cb))
* **deps:** Bump golang.org/x/term from 0.47.0 to 0.48.0 ([#211](https://github.com/eng618/eng/issues/211)) ([f32b69c](https://github.com/eng618/eng/commit/f32b69c3500d213013c37eb4d589abcbb99a5802))

## [1.66.3](https://github.com/eng618/eng/compare/v1.66.2...v1.66.3) (2026-11-10)


### Code Refactoring

* **telemetry:** Implement delayed spinner for telemetry sending ([3a2901c](https://github.com/eng618/eng/commit/3a2901c38e8478b718719e1a3a3f59e7a7bd7d2b))
* **telemetry:** Improve error handling and retry logic for telemetry requests ([58507b5](https://github.com/eng618/eng/commit/58507b585f3f3be4c83ec3341479231fc98106d9))

## [1.66.2](https://github.com/eng618/eng/compare/v1.66.1...v1.66.2) (2026-11-10)


### Code Refactoring

* **version:** Enhance release fetching mechanism ([d704e75](https://github.com/eng618/eng/commit/d704e7589d282974842501c0262514457dbf2059))

## [1.66.1](https://github.com/eng618/eng/compare/v1.66.0...v1.66.1) (2026-11-10)


### Code Refactoring

* **telemetry:** Enhance telemetry configuration and reporting ([6747a9b](https://github.com/eng618/eng/commit/6747a9b0b6e973abdead354a7cca7a9002b791f9))


### Build System

* **deps:** Bump github.com/shirou/gopsutil/v4 from 4.26.9 to 4.26.10 ([#206](https://github.com/eng618/eng/issues/206)) ([7792b09](https://github.com/eng618/eng/commit/7792b09b8dbe53b02249e889df796a148abbbff4))

## [1.66.0](https://github.com/eng618/eng/compare/v1.65.1...v1.66.0) (2026-10-31)


### Features

* Migrate oxc config files from .ts to .mts extension ([9feff57](https://github.com/eng618/eng/commit/9feff57e42245280854ddf1380bcdc15b82ba28b))

## [1.65.1](https://github.com/eng618/eng/compare/v1.65.0...v1.65.1) (2026-10-20)


### Bug Fixes

* Preserve file permissions when copying dotfiles by applying source file mode ([a81800c](https://github.com/eng618/eng/commit/a81800cdbc577e03506e09fedc1f2998f7ea0bc6))

## [1.65.0](https://github.com/eng618/eng/compare/v1.64.0...v1.65.0) (2026-10-16)


### Features

* Add stale git lock detection and graceful operation cancellation ([c48a075](https://github.com/eng618/eng/commit/c48a07549e9d4a13eff88314ad2cb66d3fac8fec))

## [1.64.0](https://github.com/eng618/eng/compare/v1.63.0...v1.64.0) (2026-10-16)


### Features

* Add colored diff and diffstat rendering for dotfiles command output ([8deeae8](https://github.com/eng618/eng/commit/8deeae8c18de5fa20166654b1c5dbd625465d31e))

## [1.63.0](https://github.com/eng618/eng/compare/v1.62.0...v1.63.0) (2026-10-14)


### Features

* Add dotfiles diff command and integrate diff summary into status command ([659dcac](https://github.com/eng618/eng/commit/659dcacd929c8b7c96412be2449f0396ce6cefd7))
* **codemod:** Enforce native oxc-config types for cast-free configs. ([f638c5a](https://github.com/eng618/eng/commit/f638c5a789159a6c8220bdd5fd889b4f3975cff6))
* **fmt:** Add oxfmt check/format command) ([54f6a2f](https://github.com/eng618/eng/commit/54f6a2ff4bf05c11b5aba6e041fed4fe89bb6561))


### Documentation

* Update CLI reference documentation and project configurations ([571c8b4](https://github.com/eng618/eng/commit/571c8b4ca290ea2cc71c007960f0315b3c1d7005))


### Miscellaneous

* **docs:** Format markdown via gv-oxfmt wrapper and regenerate cli reference ([4c38cd4](https://github.com/eng618/eng/commit/4c38cd4e9a8afeea3f29bf18ccc1d95501128d7e))
* Remove copilot instructions and update documentation references to AGENTS.md ([0f81c5b](https://github.com/eng618/eng/commit/0f81c5b5132eab176bfd08ba5341b8361f5f2376))
* Update Go dependencies in go.mod and go.sum ([7bce171](https://github.com/eng618/eng/commit/7bce17199f32ee652be316bbc3d2117594ae77bb))

## [1.62.0](https://github.com/eng618/eng/compare/v1.61.2...v1.62.0) (2026-10-09)


### Features

* Add multi-stack docker compose support ([9923640](https://github.com/eng618/eng/commit/99236405b240b4f76f76f07d05c5b9bd9cd26be8))

## [1.61.2](https://github.com/eng618/eng/compare/v1.61.1...v1.61.2) (2026-10-06)


### Bug Fixes

* Remove shell wrapper in update commands ([#197](https://github.com/eng618/eng/issues/197)) ([50419ed](https://github.com/eng618/eng/commit/50419edc0bf821d172ef5f51bbec7c93e88b1b58))


### Performance Improvements

* Extract pmset regex to global scope ([#196](https://github.com/eng618/eng/issues/196)) ([44a71e0](https://github.com/eng618/eng/commit/44a71e0d4817eec96a95f959caa742b36d9018ad))
* Precompile regex in parseBoottimeSec ([#195](https://github.com/eng618/eng/issues/195)) ([9d18019](https://github.com/eng618/eng/commit/9d18019ea122dfe1abfa8024f39cada03461dbfe))


### Tests

* Make test deterministic ([7427175](https://github.com/eng618/eng/commit/74271752c885ab73965a19ab0e7300b2f0bcc3d5))


### Build System

* **deps:** Bump ([b46dbf8](https://github.com/eng618/eng/commit/b46dbf8f38eef08223bb59c1ab06e01a3d93aaee))
* **deps:** Bump actions/setup-node from 6 to 7 ([#194](https://github.com/eng618/eng/issues/194)) ([774747d](https://github.com/eng618/eng/commit/774747d06a4acef83f5d3f0126fdaa918fa67749))

## [1.61.1](https://github.com/eng618/eng/compare/v1.61.0...v1.61.1) (2026-09-21)


### Bug Fixes

* Insecure temporary file creation in gpg sync ([#182](https://github.com/eng618/eng/issues/182)) ([6149c56](https://github.com/eng618/eng/commit/6149c56025126f64b00163a956ad853e9f1331d8))
* **term:** Support fedora ptyxis ([76e309b](https://github.com/eng618/eng/commit/76e309b823f7e920a590e6a4b2a5e694ce84e101))
* Use secure temporary file creation with os.CreateTemp ([#178](https://github.com/eng618/eng/issues/178)) ([dd104e5](https://github.com/eng618/eng/commit/dd104e51f2751aef10441b260c583dc9688a4675))


### Performance Improvements

* **compose:** Optimize string concatenation in status render ([#180](https://github.com/eng618/eng/issues/180)) ([91eefee](https://github.com/eng618/eng/commit/91eefeea096d6453bcfdc2fe7a5740b411b178d4))
* Optimize parseGitLabRemote regexp compilation ([#190](https://github.com/eng618/eng/issues/190)) ([709ae7e](https://github.com/eng618/eng/commit/709ae7e8676b6721e69ed332f215035385ba083a))
* Optimize RepoNameFromURL regex compilation ([#185](https://github.com/eng618/eng/issues/185)) ([246a99c](https://github.com/eng618/eng/commit/246a99ccff26c55ac820797fb213c91dc6904870))
* Optimize string concatenation with strings.Builder in auth_test.go ([#181](https://github.com/eng618/eng/issues/181)) ([941e9d9](https://github.com/eng618/eng/commit/941e9d95f92bb79dd3edc5f79d071d2cb3fbecec))
* **sysinfo:** Extract static regexp compilation to global vars ([#191](https://github.com/eng618/eng/issues/191)) ([db9598b](https://github.com/eng618/eng/commit/db9598bdc27e66cce3288acc540aa55b7951f4b6))
* **sysinfo:** Optimize parseVcgencmdTemp by reusing regex ([#184](https://github.com/eng618/eng/issues/184)) ([bf365b6](https://github.com/eng618/eng/commit/bf365b62ea59dd15837b488f07ef89efb0622c91))

## [1.61.0](https://github.com/eng618/eng/compare/v1.60.1...v1.61.0) (2026-09-17)


### Features

* **config:** Various improvement to proxy setup ([c6cc722](https://github.com/eng618/eng/commit/c6cc72200ea0743d7ccf9677d6f499d49db173c5))


### Bug Fixes

* **proxy:** Use saved proxy for no_proxy env ([613442c](https://github.com/eng618/eng/commit/613442cd01dc628ed0297bd770b3786a418c5d20))


### Code Refactoring

* **proxy:** Render status as shared table with proper exits ([d81f771](https://github.com/eng618/eng/commit/d81f77103b6c14a02ad9dab179c6762b0b2835f0))

## [1.60.1](https://github.com/eng618/eng/compare/v1.60.0...v1.60.1) (2026-09-17)


### Bug Fixes

* **config:** Report unknown keys in migrate check ([dfb4ada](https://github.com/eng618/eng/commit/dfb4ada9cfb3c4d0e46617e5e8fac0f0e3dd9c7a))
* **config:** Require TTY for init walkthrough ([2f2c33c](https://github.com/eng618/eng/commit/2f2c33cc425b1e023cbbe375252051c4b142092a))

## [1.60.0](https://github.com/eng618/eng/compare/v1.59.0...v1.60.0) (2026-09-17)


### Features

* **config:** Add unset command and actionable unknown-key error ([141655f](https://github.com/eng618/eng/commit/141655fd53c11aa45d24af7a8eaa2cf9c11ec8df))


### Bug Fixes

* **config:** Allow proxies key in config validation ([234672b](https://github.com/eng618/eng/commit/234672b4c61d32427299148097321ccfbf2353e5))


### Code Refactoring

* **gitlab:** Route token lookup through central secure store ([6d9f5c2](https://github.com/eng618/eng/commit/6d9f5c291c594cb5e9af33c04d3362688f4a613c))

## [1.59.0](https://github.com/eng618/eng/compare/v1.58.0...v1.59.0) (2026-09-17)


### Features

* **config:** Add central Validate with field errors ([1e178ec](https://github.com/eng618/eng/commit/1e178ec7790db33b1acb5a03370981009ab2f438))
* **config:** Add guided init walkthrough wizard ([06eefb1](https://github.com/eng618/eng/commit/06eefb16c533b027d1000e7c382f2a1dd63d97c2))
* **config:** Add layered loader with ENG_ env, XDG, and single-point path expansion ([e30f7ce](https://github.com/eng618/eng/commit/e30f7ced67f5a90aeac79ec842d622f6e1f459c3))
* **config:** Add secure store with bitwarden, keychain, and env resolution ([949dfec](https://github.com/eng618/eng/commit/949dfec215a484a9bf2ec91b68086a59e074ae42))
* **config:** Add set/get/validate/migrate commands with value-source display ([1459a29](https://github.com/eng618/eng/commit/1459a2994c597ee028bca3be60c6be49a06e0181))
* **config:** Add versioned schema with v2 key normalization and backups ([187c795](https://github.com/eng618/eng/commit/187c795f3df22a21e78b83235220e5bf006a59ff))
* Theme unification and updates ([0580779](https://github.com/eng618/eng/commit/05807797a7373575e6cde9f8a914cb9e0dd22d47))
* **ui:** Add ConfirmDanger and SelectWithFilter huh prompts ([0aad70b](https://github.com/eng618/eng/commit/0aad70b8f1bc9054a3f640269d751d09b7a10e28))


### Bug Fixes

* Open terminal now supports linux ([22cd19b](https://github.com/eng618/eng/commit/22cd19bb40223f3174bf7ba7554f327b4d35e7fa))


### Code Refactoring

* **cli:** Migrate compose and asdf lists to shared RenderTable ([e52493a](https://github.com/eng618/eng/commit/e52493a7ae325592321baec963c211704e4b4b0e))
* **cli:** Route asdf cleanup and log follow output through log writers ([a77c6e1](https://github.com/eng618/eng/commit/a77c6e18af7c16e0df518864ce3a440294dcceb0))
* **ui:** Route sysinfo key-value table through shared RenderTable ([b38f386](https://github.com/eng618/eng/commit/b38f3866dc591d21762ae9386d642ef136846aea))


### Build System

* Bump deps ([e43d30e](https://github.com/eng618/eng/commit/e43d30e333d16e741eb2d6fc71e0b8f2bde890b5))

## [1.58.0](https://github.com/eng618/eng/compare/v1.57.0...v1.58.0) (2026-09-16)


### Features

* **osc:** Add codemod for setting up oxc ([a0e90e6](https://github.com/eng618/eng/commit/a0e90e6106d2ce180a077274dbec6ad3db1783db))

## [1.57.0](https://github.com/eng618/eng/compare/v1.56.1...v1.57.0) (2026-09-12)


### Features

* **config:** Add configurable default editor ([e405fbf](https://github.com/eng618/eng/commit/e405fbfc4758f7c71c8a144205c2e74b1145c02f))
* **info:** Add system info command ([6bc211c](https://github.com/eng618/eng/commit/6bc211cc81b77daf19561c098205ea7810fb56da))


### Bug Fixes

* **ide:** Updated ide selector from dashboard ([6dbf6a9](https://github.com/eng618/eng/commit/6dbf6a92aa3228ea36deb0cdf7f6b1619a526b68))


### Build System

* **install:** Add completion to teh manual install ([7273823](https://github.com/eng618/eng/commit/72738239fcdfdadab5c819aec827b42782653849))
* Update deps ([b409ffc](https://github.com/eng618/eng/commit/b409ffc766a300a9d8a1e46b9053ccfe5403d4e1))

## [1.56.1](https://github.com/eng618/eng/compare/v1.56.0...v1.56.1) (2026-09-11)


### Bug Fixes

* Correct gofumpt configuration syntax for extra group-params setting ([93dda8e](https://github.com/eng618/eng/commit/93dda8e6c85e621698bfff6faffebeab82141554))


### Build System

* Upgrade Go to 1.27 and update golangci-lint configuration ([8b74735](https://github.com/eng618/eng/commit/8b7473586f0924a65e70870869cf695d71cdf014))


### Miscellaneous

* Update golangci-lint version to v2.13 in CI workflow ([86dc8e5](https://github.com/eng618/eng/commit/86dc8e5463dc398e77018f8528d0f72b24ed8ef8))
* Update project dependencies and align Go version to 1.26.0 ([2daaac1](https://github.com/eng618/eng/commit/2daaac158afd2b78a5e32d9b27c3afb6f5aac987))

## [1.56.0](https://github.com/eng618/eng/compare/v1.55.0...v1.56.0) (2026-09-10)


### Features

* Add animated terminal spinner with elapsed time tracking and update command feedback logic ([8f5859f](https://github.com/eng618/eng/commit/8f5859fb02df4d789211215bb042346c33509c2a))

## [1.55.0](https://github.com/eng618/eng/compare/v1.54.0...v1.55.0) (2026-09-10)


### Features

* Add npm-style automatic update notifications to CLI usage ([27c328c](https://github.com/eng618/eng/commit/27c328cf285f15c285dfdae4db6c1162da008bf9))


### Bug Fixes

* Pass API URL as parameter to fetchLatestTag to prevent data races with global state ([89a5832](https://github.com/eng618/eng/commit/89a5832cfad757f75b0e10729304a665fd00371c))

## [1.54.0](https://github.com/eng618/eng/compare/v1.53.2...v1.54.0) (2026-09-10)


### Features

* Add force variants for git fetch, pull, and sync operations to handle tag conflicts ([2a4c761](https://github.com/eng618/eng/commit/2a4c7616fa7dd96e36bf09bcf2e53fb737b1c3f5))


### Documentation

* Add AGENTS.md for development guidelines and update CLI reference docs with --force flag details ([d4980ef](https://github.com/eng618/eng/commit/d4980effb9a987be8e72f766e9bc53e2a65bfe97))

## [1.53.2](https://github.com/eng618/eng/compare/v1.53.1...v1.53.2) (2026-09-09)


### Code Refactoring

* Modularize GPG key import and selection logic for improved readability ([be224bc](https://github.com/eng618/eng/commit/be224bc6d75b0404dc53be4846f345e915bb0887))
* Modularize setup commands and implement Immich lifecycle management logic ([4d1fe0c](https://github.com/eng618/eng/commit/4d1fe0cd200ef45c05e385ff7e24aa731a3db48a))

## [1.53.1](https://github.com/eng618/eng/compare/v1.53.0...v1.53.1) (2026-09-09)


### Code Refactoring

* Replace os/exec and os.UserHomeDir with internal execx and paths packages throughout the codebase ([ef35b04](https://github.com/eng618/eng/commit/ef35b046021e46256997b37eaa62fe067b0e8677))
* Split cmd/system into discrete top-level command packages for setup, ssh, gpg, kill, and clean. ([8a297e7](https://github.com/eng618/eng/commit/8a297e7b921ff0a91dec41a5247e2a425e906056))


### Miscellaneous

* Update release-please versioning strategy and expand changelog sections ([8629681](https://github.com/eng618/eng/commit/86296814ac196fd7b3d36fce535dae913b70dfa3))
* Update release-please versioning strategy to enable minor pre-major bumping ([6cf41ae](https://github.com/eng618/eng/commit/6cf41ae4b3af6da1e028ecc0e4fcad82a28d48cb))

## [1.53.0](https://github.com/eng618/eng/compare/v1.52.0...v1.53.0) (2026-09-04)


### Features

* Add interactive target repository resolution to dotfiles copy-changes via config and prompts ([fb07cde](https://github.com/eng618/eng/commit/fb07cdee094706ae2f5213d5506b36abaeb78450))
* Add pre-push hook to prevent doc drift and update GPG renewal to avoid embedding local home paths in CLI help ([73cc909](https://github.com/eng618/eng/commit/73cc9095c48313c62bec97c50f2a60559b091a2d))


### Bug Fixes

* Decouple internal packages from UI by injecting prompts via command-layer hooks ([902d306](https://github.com/eng618/eng/commit/902d306c08fed1b4b2a2512a216b7f0a0d7717e3))
* Migrate prompt functions to internal/config and modularize dashboard UI components ([1bbaa8a](https://github.com/eng618/eng/commit/1bbaa8a905e3dee38592dc05fbf9fc55faf4860d))


### Miscellaneous

* Add documentation linting, link checking, and freshness verification tools to CI and Taskfile ([2a88804](https://github.com/eng618/eng/commit/2a888041b5268d98502553614b5be288986197a2))

## [1.52.0](https://github.com/eng618/eng/compare/v1.51.0...v1.52.0) (2026-09-04)


### Features

* Add interactive first-run onboarding wizard to root command flow ([e592c76](https://github.com/eng618/eng/commit/e592c76c9d024d4bc6b794b7c5184897e0854b05))
* Implement session logging to capture and manage verbose command output via new `logs` command group ([c603bad](https://github.com/eng618/eng/commit/c603bad02ba75ee74b931d33310625d32d5fb4a2))


### Bug Fixes

* Migrate direct stdout/stderr usage to dedicated logging framework and implement consistent output redirection in tests ([d7aa24d](https://github.com/eng618/eng/commit/d7aa24d1ca1aaa0e5149121e6acd18f80c1a8232))

## [1.51.0](https://github.com/eng618/eng/compare/v1.50.0...v1.51.0) (2026-09-03)


### Features

* Add doc alias to doctor command ([310b988](https://github.com/eng618/eng/commit/310b988f1f26c6d1e763bd05154b70357157f485))
* Enhance dashboard UI with dynamic status indicators and context-aware footers while updating CLI command documentation. ([bed6dc4](https://github.com/eng618/eng/commit/bed6dc4ad257890068c8576db2506d8ec288be95))
* Implement dynamic shell completion for projects and compose stacks, enhance doctor exit codes, and improve onboarding experience. ([4e09fde](https://github.com/eng618/eng/commit/4e09fde1f322cc0217145131d8ec492f3e05e094))
* Implement dynamic shell completion for proxy and compose commands while suppressing log output during completion ([bdb8c62](https://github.com/eng618/eng/commit/bdb8c62842d44cc1e2eaef851b2c0cf4c1679931))
* Implement fixed-size Docker-style progress modal with stable per-repository status rows ([6ed1e8b](https://github.com/eng618/eng/commit/6ed1e8bc428e315edee135a159fa49d964ef608d))

## [1.50.0](https://github.com/eng618/eng/compare/v1.49.0...v1.50.0) (2026-09-03)


### Features

* Add shred command, multi-progress bar UI, and telemetry documentation ([#160](https://github.com/eng618/eng/issues/160)) ([9a817d0](https://github.com/eng618/eng/commit/9a817d05dd2b9186a9afcdcc0eef5bd0f5cf7de7))
* Implement automatic updates for curl installations using a new install script helper ([85e474d](https://github.com/eng618/eng/commit/85e474d9ef7e4f19ef9365e6741d3581ae5107a4))

## [1.49.0](https://github.com/eng618/eng/compare/v1.48.1...v1.49.0) (2026-08-27)


### Features

* **system:** Ensure gpg configuration, permissions, and agent reload in setup command ([55b9df8](https://github.com/eng618/eng/commit/55b9df8ddfacd492a43941d54ab19ccb12bbc6a4))


### Bug Fixes

* **system,telemetry:** Resolve test failures in distro detection and telemetry config ([6f8cdcc](https://github.com/eng618/eng/commit/6f8cdcc8a1dce145846e3d78cb5dfe5c98c1ef33))

## [1.48.1](https://github.com/eng618/eng/compare/v1.48.0...v1.48.1) (2026-08-27)


### Bug Fixes

* Migrate Homebrew distribution from cask to formula in GoReleaser and documentation ([b46e2ed](https://github.com/eng618/eng/commit/b46e2ed00ddc7713996999f989adc9c011774c93))

## [1.48.0](https://github.com/eng618/eng/compare/v1.47.0...v1.48.0) (2026-08-27)


### Features

* Implement anonymous telemetry tracking and user configuration support via OpenPanel ([cd1dabe](https://github.com/eng618/eng/commit/cd1dabe14eac7b23187b84b11dfa5e374b32c78f))

## [1.47.0](https://github.com/eng618/eng/compare/v1.46.0...v1.47.0) (2026-08-26)


### Features

* **cleanup:** Add cross-platform host and docker cleanup commands (compose clean, system clean) ([35d3cc7](https://github.com/eng618/eng/commit/35d3cc7a888584f4cc929bf4af2b46fc4c64ae0d))

## [1.46.0](https://github.com/eng618/eng/compare/v1.45.1...v1.46.0) (2026-08-25)


### Features

* Add submodule synchronization to repo sync and implement automated asdf installation and plugin management in system setup ([86fe6d7](https://github.com/eng618/eng/commit/86fe6d73bdf2a8d9d87f9c76a7b982be684adf3e))
* **gpg:** Add key discovery, interactive selection, and multi-key master removal ([c96c015](https://github.com/eng618/eng/commit/c96c01590a5e0bbbe6137cee2a38430e5afccfc6))


### Bug Fixes

* Add nil checks for context across sync and submodule operations ([aa8ed74](https://github.com/eng618/eng/commit/aa8ed74e2ca1f5d005ca62310eb77f605bd8d58e))
* Move SSH setup logic to dedicated internal package and improve key detection ([4685924](https://github.com/eng618/eng/commit/4685924bfb16dff9ef814461c50a3a1df68db741))

## [1.45.1](https://github.com/eng618/eng/compare/v1.45.0...v1.45.1) (2026-08-25)


### Bug Fixes

* **gpg:** Resolve full fingerprint for batch secret key removal ([5ae4c15](https://github.com/eng618/eng/commit/5ae4c158a4795394cc69ed624389fbd4356b863c))

## [1.45.0](https://github.com/eng618/eng/compare/v1.44.0...v1.45.0) (2026-08-25)


### Features

* Add ensureZsh prerequisite check and automated installation logic ([efb2a17](https://github.com/eng618/eng/commit/efb2a17ba89de4767f618880b026cba3a68e670f))
* Add non-interactive fallback for Zsh installation and improve test harness stability with proper dependency restoration ([4ddc99e](https://github.com/eng618/eng/commit/4ddc99ef70bded300ed8df0845ac4f0e4a2ab853))

## [1.44.0](https://github.com/eng618/eng/compare/v1.43.1...v1.44.0) (2026-08-25)


### Features

* Add Linux distribution support for system prerequisites and update routines ([884202e](https://github.com/eng618/eng/commit/884202eb8900b6454f711dc4a8ebc4c4fb3baa21))

## [1.43.1](https://github.com/eng618/eng/compare/v1.43.0...v1.43.1) (2026-08-24)


### Bug Fixes

* **codemod:** Safely merge package.json resolutions in native bootstrapper ([#145](https://github.com/eng618/eng/issues/145)) ([23f1bfe](https://github.com/eng618/eng/commit/23f1bfec5151c9cca9240c2d07341960f8a4cb22))
* Handle filenames with spaces in git status output ([#146](https://github.com/eng618/eng/issues/146)) ([5733c47](https://github.com/eng618/eng/commit/5733c47e4073ab86a212e96ed970088ca7534890))

## [1.43.0](https://github.com/eng618/eng/compare/v1.42.1...v1.43.0) (2026-08-21)


### Features

* Add confirmation prompt to delete local IDE archive after installation and rename update alias to upgrade ([2844e10](https://github.com/eng618/eng/commit/2844e1047243a7feebad474d5e9d23cd908d3c9c))

## [1.42.1](https://github.com/eng618/eng/compare/v1.42.0...v1.42.1) (2026-08-21)


### Bug Fixes

* Migrate Homebrew distribution from formula to cask and update documentation and messaging ([0d34e7f](https://github.com/eng618/eng/commit/0d34e7f78ab9c20e181f8dde93c27c36428845dc))
* Remove formula conflict from goreleaser configuration ([62f0ad2](https://github.com/eng618/eng/commit/62f0ad2ad7081ee3ff2686bbea77039e9c03a214))

## [1.42.0](https://github.com/eng618/eng/compare/v1.41.0...v1.42.0) (2026-08-21)


### Features

* Migrate Homebrew distribution from formula to cask and update detection logic to support cask paths ([181938e](https://github.com/eng618/eng/commit/181938e55ff51d2b8406de591b4472fdc423f16b))

## [1.41.0](https://github.com/eng618/eng/compare/v1.40.1...v1.41.0) (2026-08-20)


### Features

* Implement doctor command for system diagnostics and add config list functionality ([28f3a00](https://github.com/eng618/eng/commit/28f3a00545a10d5174e5e9195e781ce53009baa2))


### Bug Fixes

* Enforce --no-sandbox flag for antigravity-ide launcher script ([894a06b](https://github.com/eng618/eng/commit/894a06bf0ac7ae08d3f27d163a627a5cdcb908f3))

## [1.40.1](https://github.com/eng618/eng/compare/v1.40.0...v1.40.1) (2026-08-20)


### Bug Fixes

* Inject --no-sandbox flag into IDE launcher script during update ([9fb258d](https://github.com/eng618/eng/commit/9fb258d5d63d2983e68bb4c22fac9de7ce6674ad))

## [1.40.0](https://github.com/eng618/eng/compare/v1.39.1...v1.40.0) (2026-08-20)


### Features

* Enhance CLI progress feedback with detailed status updates and improved command error reporting ([c80950c](https://github.com/eng618/eng/commit/c80950c0a327036961a6abd3b6eb1cf1a791aaf4))
* **immich:** Add immich photo stack management commands with cross-platform safety guards ([87a5125](https://github.com/eng618/eng/commit/87a51251a366771c89087c00b2597b3902d078ab))
* **update:** Add agy-ide update support to system and config ([2d084a5](https://github.com/eng618/eng/commit/2d084a59f04f7d50743b338100a7019d156ce5d3))

## [1.39.1](https://github.com/eng618/eng/compare/v1.39.0...v1.39.1) (2026-08-14)


### Bug Fixes

* Update setGPGTrust to use --import-ownertrust for non-interactive GPG key trust configuration ([212ada6](https://github.com/eng618/eng/commit/212ada69fc2a8f73d8960d0f9b941cefe7a0d40b))

## [1.39.0](https://github.com/eng618/eng/compare/v1.38.0...v1.39.0) (2026-08-14)


### Features

* Add system gpg renew command to manage and extend key expiration ([41a9a98](https://github.com/eng618/eng/commit/41a9a986adf7898e7b65f47ab9d61f75fd798477))
* Add system gpg sync command to update public keys and trust levels from keyservers and GitHub ([e6ded1c](https://github.com/eng618/eng/commit/e6ded1c21939998c782fedc41aa23126a1ea790d))

## [1.38.0](https://github.com/eng618/eng/compare/v1.37.0...v1.38.0) (2026-08-13)


### Features

* Enable multi-PID support for killProcess command with bulk validation and error reporting ([2f119f3](https://github.com/eng618/eng/commit/2f119f35b4b348fbc511ca664d138abb2816a5fe))
* Implement smart resolution for dotfiles target repository path with configurable fallbacks and testing support ([bb1e9e7](https://github.com/eng618/eng/commit/bb1e9e70a2b1d54616ff9284db73cbf3501a2dce))
* Implement TTY-aware spinner rendering with dynamic line clearing and progress bar updates ([7ca60b7](https://github.com/eng618/eng/commit/7ca60b70a0a95f4f072ef88ee7bd5f427610f1b7))

## [1.37.0](https://github.com/eng618/eng/compare/v1.36.0...v1.37.0) (2026-08-11)


### Features

* Allow multiple comma-separated ports for kill command and refactor validation logic ([4765f88](https://github.com/eng618/eng/commit/4765f8855b7f522f555233aee05a9ebb321b3b43))

## [1.36.0](https://github.com/eng618/eng/compare/v1.35.0...v1.36.0) (2026-08-10)


### Features

* **git:** Make fetch more aware of tag clobber ([9a59580](https://github.com/eng618/eng/commit/9a59580998feb3ff49db958282db24a94dcfe259))

## [1.35.0](https://github.com/eng618/eng/compare/v1.34.0...v1.35.0) (2026-08-10)


### Features

* **fetch:** Implement tag overwrite ([750ffc5](https://github.com/eng618/eng/commit/750ffc57749b2e3f3797eb982f32f4642d6a7ef7))

## [1.34.0](https://github.com/eng618/eng/compare/v1.33.0...v1.34.0) (2026-08-05)


### Features

* **project:** Sort repos and projects ([19fcd95](https://github.com/eng618/eng/commit/19fcd9522311597ee90eb121296022a88d2afe22))


### Bug Fixes

* Lint naming ([051d5f0](https://github.com/eng618/eng/commit/051d5f01295b6da6779f329b72de175397d092bf))

## [1.33.0](https://github.com/eng618/eng/compare/v1.32.0...v1.33.0) (2026-07-30)


### Features

* **gitlab:** Modernize command output ([f203644](https://github.com/eng618/eng/commit/f203644d5a931bf9053303cdd2d5482828ded63a))
* Modernize command output ([4797558](https://github.com/eng618/eng/commit/47975581c3d00136a0e5210f3345e4fc8594ec2c))

## [1.32.0](https://github.com/eng618/eng/compare/v1.31.0...v1.32.0) (2026-07-30)


### Features

* **codemod:** Modernize command output ([35bf15b](https://github.com/eng618/eng/commit/35bf15b8c51555a009cc85a863126e3f5a83dc18))
* **compose:** Modernize command output ([b443086](https://github.com/eng618/eng/commit/b4430860a385d1e02629f2a444c6d2e9a8f1f546))
* **dotfiles:** Modernize command output ([65b8c5f](https://github.com/eng618/eng/commit/65b8c5f3ce52c183424f121437117427a9661c00))


### Bug Fixes

* **asdf:** Minor logging adjustments for standardizations ([1353656](https://github.com/eng618/eng/commit/1353656d2932c5684caf3186dbf8763a7abef0cd))

## [1.31.0](https://github.com/eng618/eng/compare/v1.30.0...v1.31.0) (2026-07-30)


### Features

* **git:** Modernize command output ([a25f1de](https://github.com/eng618/eng/commit/a25f1de2514c7efb82c11feabbc069e9692e25c5))
* **project:** Modernize command output ([d56bc1c](https://github.com/eng618/eng/commit/d56bc1c09a397fd4b6ba7bd058362b80888ac71f))
* **system:** Modernize command output ([73ca8ce](https://github.com/eng618/eng/commit/73ca8cee205c93ca141fb71112dcea938abbff22))

## [1.30.0](https://github.com/eng618/eng/compare/v1.29.0...v1.30.0) (2026-07-30)


### Features

* **version:** Modernize and update the version command ([795e7a4](https://github.com/eng618/eng/commit/795e7a4c5305a03ec3a076206d45891a717065a6))

## [1.29.0](https://github.com/eng618/eng/compare/v1.28.0...v1.29.0) (2026-07-30)


### Features

* Add dynamic table resizing and an interactive scrollable pager for compose status output ([ef0c36a](https://github.com/eng618/eng/commit/ef0c36aab692b6d7c205cf2e4c91eee76b9832fa))
* Refactor system proxy management with new commands and updated CLI documentation ([356ed5d](https://github.com/eng618/eng/commit/356ed5d336f42f7aa0e3349092c1c019c0a31a08))

## [1.28.0](https://github.com/eng618/eng/compare/v1.27.0...v1.28.0) (2026-07-30)


### Features

* Add --details flag to compose status and implement Lip Gloss table rendering for stacks and containers ([23defb6](https://github.com/eng618/eng/commit/23defb6d1a37f3e03191e2242f785659641438ef))

## [1.27.0](https://github.com/eng618/eng/compare/v1.26.0...v1.27.0) (2026-07-27)


### Features

* Implement automatic command documentation generation and add full help manual for all CLI tools ([37c8b75](https://github.com/eng618/eng/commit/37c8b759e941ac0eab4d58605594919a3a30dba1))

## [1.26.0](https://github.com/eng618/eng/compare/v1.25.0...v1.26.0) (2026-07-27)


### Features

* Implement compact responsive dashboard layout and update terminal resizing thresholds ([c4d7536](https://github.com/eng618/eng/commit/c4d75367e88e07dfde4eec374f4b036c271eeb70))

## [1.25.0](https://github.com/eng618/eng/compare/v1.24.0...v1.25.0) (2026-07-27)


### Features

* Add Docker Compose management command and enhance testing infrastructure ([f68629e](https://github.com/eng618/eng/commit/f68629e79159a50fcb9b12ddbe12a43dd7ad0dc7))
* Switch Go formatting tool from gofmt to golangci-lint in Taskfile ([f02c8bf](https://github.com/eng618/eng/commit/f02c8bfefea67039c0b63e021cd0390d80ffdf2a))


### Bug Fixes

* Adjust dashboard pane height and optimize string builder operations using slice joins ([bfde8fe](https://github.com/eng618/eng/commit/bfde8fe0c51238e5f2c8d02e66bfc8dbfdfb0fe5))


### Miscellaneous

* Update golangci-lint version and add gofmt fallback to formatting tasks ([750473c](https://github.com/eng618/eng/commit/750473cad370c7b51b2166f73e63949f34fd60d7))
* Upgrade Go version to 1.26.5 and update project dependencies ([77ab761](https://github.com/eng618/eng/commit/77ab761a5b15d5544236b67b19b60e2e67b2946d))

## [1.24.0](https://github.com/eng618/eng/compare/v1.23.0...v1.24.0) (2026-07-27)


### Features

* **system,git:** Modernize system update and git status-all/clean-all with Charm UI and disk usage tracking ([7885671](https://github.com/eng618/eng/commit/7885671432de9eb8dd5c017fd1b0593e26e3b6c4))


### Bug Fixes

* Apply formatting ([58ec0be](https://github.com/eng618/eng/commit/58ec0be6f153685b9690f7e0356a603fbef350c5))

## [1.23.0](https://github.com/eng618/eng/compare/v1.22.0...v1.23.0) (2026-07-27)


### Features

* **files:** Upgrade findAndDelete and findNonMovieFolders with Charm UI and data usage tracking ([7ee3260](https://github.com/eng618/eng/commit/7ee32609f6e4fda0a7ca589272a129851c197666))

## [1.22.0](https://github.com/eng618/eng/compare/v1.21.0...v1.22.0) (2026-07-27)


### Features

* **asdf:** Add check, update-root, and status subcommands for asdf management ([0d294f8](https://github.com/eng618/eng/commit/0d294f88f3d5cd4fe29f8bd66e880513fc34e98c))
* **asdf:** Add cleanup command to prune outdated asdf installs ([6b447ec](https://github.com/eng618/eng/commit/6b447ecc8cfe58b64748ae80ca1578c3a2a41ac1))

## [1.21.0](https://github.com/eng618/eng/compare/v1.20.0...v1.21.0) (2026-06-29)


### Features

* Add responsive table view for repository list and include last updated timestamps ([a01546a](https://github.com/eng618/eng/commit/a01546a054fad922f4d767860843783e9b80175b))

## [1.20.0](https://github.com/eng618/eng/compare/v1.19.0...v1.20.0) (2026-06-29)


### Features

* Add 'r' shortcut to manually refresh repository statuses in the dashboard ([781c545](https://github.com/eng618/eng/commit/781c545ed08ddfe914f928f7948eb48dc8bf3f5f))

## [1.19.0](https://github.com/eng618/eng/compare/v1.18.0...v1.19.0) (2026-06-20)


### Features

* Add interactive editor selection and terminal opening capabilities to dashboard ([1e1b975](https://github.com/eng618/eng/commit/1e1b97540f2cbfb826ecae836b2d3762c50d1e0f))
* Enhance repo dashboard status with detailed git branch info, sync counts, and ongoing operation detection ([a06909e](https://github.com/eng618/eng/commit/a06909e6a814b67ba0f53a1b7ede12b14389f271))

## [1.18.0](https://github.com/eng618/eng/compare/v1.17.0...v1.18.0) (2026-06-17)


### Features

* Add keyboard shortcut to interactively add projects or repositories to the dashboard ([9b0fdfe](https://github.com/eng618/eng/commit/9b0fdfe5edf127d7c175e865623e302c66c33c4d))
* Add progress tracking and UI visualization for batch repository actions ([33cd014](https://github.com/eng618/eng/commit/33cd014e0382ad4fba6f2682c02fda2806db9370))


### Bug Fixes

* Implement thread-safe logging, update repo path resolution, and improve async command execution in dashboard UI ([761edcd](https://github.com/eng618/eng/commit/761edcd633a3ae56b1a216382525824895dd2af6))


### Miscellaneous

* Update Go runtime to 1.24.13 and bump Trivy to 0.69.3 in Codacy configuration ([f01d39a](https://github.com/eng618/eng/commit/f01d39a01ed02d42b8e6563eec79a4009eee3513))

## [1.17.0](https://github.com/eng618/eng/compare/v1.16.0...v1.17.0) (2026-06-17)


### Features

* Add editor integration, keyboard shortcut help overlay, and configurable editor path ([6d7f6f8](https://github.com/eng618/eng/commit/6d7f6f8a7bc9a00823efeb1e9eaaaca71dc7abd8))
* Add transient toast notifications to dashboard and implement minimum terminal size warning ([bf5620a](https://github.com/eng618/eng/commit/bf5620a50e27fff2e755a90cc6ad97c24f9c9d71))
* Implement responsive layout, viewport scrolling, and minimum size fallback for dashboard ([fe42b5e](https://github.com/eng618/eng/commit/fe42b5e5fa23117473bba22dfe8988d0489d29b7))


### Miscellaneous

* Bump go-toml and fuzzy dependencies to latest versions ([74dadcc](https://github.com/eng618/eng/commit/74dadcca8c9aac6bf301b2663966a520ae9df1bf))

## [1.16.0](https://github.com/eng618/eng/compare/v1.15.0...v1.16.0) (2026-06-15)


### Features

* Add interactive git management actions to dashboard and update UI with focus navigation and status overlays ([3e9bd20](https://github.com/eng618/eng/commit/3e9bd20ba7beca4586487bcad19e36bdc2dfacd9))
* Add interactive TUI configuration editor via eng config edit command ([4e45e72](https://github.com/eng618/eng/commit/4e45e7282e5e9d3aa272e8c3036c473547baac58))
* Capture and display real-time process logs in the dashboard modal ([abe23b2](https://github.com/eng618/eng/commit/abe23b2fc0b57d15ffa1eb19b7dc8977829b0642))
* Implement interactive project and repository status dashboard using bubbletea ([49b5d90](https://github.com/eng618/eng/commit/49b5d9065989b091eefe4f523d47a9b5b76c8742))
* Implement styled error handling with actionable suggestions and integrate into CLI root and auth doctor ([9dcd4f8](https://github.com/eng618/eng/commit/9dcd4f81448a172ed764866e3c7239919f015d7d))


### Bug Fixes

* Prevent git clone attempt when directory creation fails in dashboard update ([79bf3c5](https://github.com/eng618/eng/commit/79bf3c55c00aff5a6f3293a59a550fb137d37d4c))


### Miscellaneous

* Update project dependencies to latest versions ([c079ed5](https://github.com/eng618/eng/commit/c079ed5b0519f613c2dd54f92cd8ac70e994be81))

## [1.15.0](https://github.com/eng618/eng/compare/v1.14.0...v1.15.0) (2026-06-12)


### Features

* Move UI theming into dedicated internal/ui/theme package and apply styles to proxy CLI output ([61e3fec](https://github.com/eng618/eng/commit/61e3fecf3dd12dea1d43fbcc7aeac60a310ba2d9))


### Bug Fixes

* Remove brittle parent flag lookups in favor of direct flag access via cobra.Command.Flags() ([38a5a05](https://github.com/eng618/eng/commit/38a5a0503903fa7827ca5c79a3bffe5b2525f8cc))

## [1.14.0](https://github.com/eng618/eng/compare/v1.13.0...v1.14.0) (2026-06-09)


### Features

* Replace AlecAivazis/survey with charmbracelet/huh and introduce a unified UI theme for CLI prompts ([4e256bf](https://github.com/eng618/eng/commit/4e256bf54a0e9a11b3a288e2195eb27789255d6a))


### Bug Fixes

* Indentation and formatting in ui package documentation ([6ade026](https://github.com/eng618/eng/commit/6ade026c9bd46ab14f0f92934d22ccf5a4ca2985))

## [1.13.0](https://github.com/eng618/eng/compare/v1.12.0...v1.13.0) (2026-06-06)


### Features

* Migrate to NativeWind v5 and upgrade design system boilerplate with global CSS configuration ([44b2e8d](https://github.com/eng618/eng/commit/44b2e8d73fa7978df297e7798b1341ceed640ecc))
* Propagate context throughout application ([6c238e6](https://github.com/eng618/eng/commit/6c238e69d6ea015969dfc4ecdd526ac7def980f3))


### Bug Fixes

* **codemod:** Handle file operation errors properly ([0d5b429](https://github.com/eng618/eng/commit/0d5b42902fe768a7955fe1740d664b41d5a04b5f))
* **log:** Remove log.Fatal and replace with error handling ([e428a83](https://github.com/eng618/eng/commit/e428a835d0f9d328ac64be45f862f097c46f4530))
* Resolve task validate failures and data race in tests ([a2fea58](https://github.com/eng618/eng/commit/a2fea5838d78214dae19d8b7c6936a48c2f42766))


### Miscellaneous

* Update tailwindcss and dependency versions in codemod commands ([5a4eda0](https://github.com/eng618/eng/commit/5a4eda089e5896b08975ac2fe3768c7462aebd1e))

## [1.12.0](https://github.com/eng618/eng/compare/v1.11.4...v1.12.0) (2026-06-02)


### Features

* Add native and web project bootstrapping commands to codemod CLI ([04e398b](https://github.com/eng618/eng/commit/04e398be0f196645b7424c3cdbc201719ff1d4d0))


### Miscellaneous

* Upgrade toolchain, apply code style improvements, and update dependencies ([befa78e](https://github.com/eng618/eng/commit/befa78e9c6fd153f11778b3f03f62b5e51257097))

## [1.11.4](https://github.com/eng618/eng/compare/v1.11.3...v1.11.4) (2026-05-27)


### Miscellaneous

* **main:** Release 1.11.2 ([#71](https://github.com/eng618/eng/issues/71)) ([907a692](https://github.com/eng618/eng/commit/907a692136dc5d3f1f474383598fdb51bafaf3dd))
* **main:** Release 1.11.3 ([#75](https://github.com/eng618/eng/issues/75)) ([200ef76](https://github.com/eng618/eng/commit/200ef76e7d9568e3ae3545334212654e957e7c96))
* Update all dependencies ([fa20b19](https://github.com/eng618/eng/commit/fa20b197131a7283f84a53aa371e9d6964876bca))

## [1.11.3](https://github.com/eng618/eng/compare/v1.11.2...v1.11.3) (2026-05-12)


### Miscellaneous

* **deps:** Update Go and golangci-lint versions; bump dependencies ([7238052](https://github.com/eng618/eng/commit/7238052b70a5e9a4cdbf23b380bc2720be0314b0))
* **main:** Release 1.11.2 ([#71](https://github.com/eng618/eng/issues/71)) ([907a692](https://github.com/eng618/eng/commit/907a692136dc5d3f1f474383598fdb51bafaf3dd))

## [1.11.2](https://github.com/eng618/eng/compare/v1.11.1...v1.11.2) (2026-05-03)


### Miscellaneous

* **deps:** Update Go and golangci-lint versions; bump dependencies ([7238052](https://github.com/eng618/eng/commit/7238052b70a5e9a4cdbf23b380bc2720be0314b0))

## [1.11.1](https://github.com/eng618/eng/compare/v1.11.0...v1.11.1) (2026-03-18)


### Bug Fixes

* Echo install fix ([a7522e3](https://github.com/eng618/eng/commit/a7522e39d55a20ee29246836b753c958093fc256))

## [1.11.0](https://github.com/eng618/eng/compare/v1.10.0...v1.11.0) (2026-03-16)


### Features

* **software:** Add Ente software suite for encrypted photo backup and password management ([d9718d0](https://github.com/eng618/eng/commit/d9718d0bf08cc1f96ea47a9562c5c0fe42e137ea))
* **software:** Add Obsidian and SafeInCloud to software list with installation checks ([1223cb3](https://github.com/eng618/eng/commit/1223cb35a9f7b34a9c9c83afb652a15bfb09b3ca))

## [1.10.0](https://github.com/eng618/eng/compare/v1.9.0...v1.10.0) (2026-03-12)


### Features

* **dotfiles:** Improve modified files parsing to handle filenames with spaces ([8f60f1b](https://github.com/eng618/eng/commit/8f60f1b2086bf6b27138f5eee72c6fabb33deed8))
* **gpg:** Add interactive GPG keys setup command and update documentation ([27866a0](https://github.com/eng618/eng/commit/27866a0ec685e928115c719241f9f028c729bb53))
* **gpg:** Add validation for GPG key ID format to prevent argument injection ([5aab277](https://github.com/eng618/eng/commit/5aab277dc29fd64584123be06991712634efa78f))
* **setup:** Enhance setup process with interactive prompts and additional steps ([405c0cb](https://github.com/eng618/eng/commit/405c0cb3543f09afd5869054a48b7173ec7d60bb))
* **setup:** Enhance SSH config check to avoid matching commented entries ([5aab277](https://github.com/eng618/eng/commit/5aab277dc29fd64584123be06991712634efa78f))

## [1.9.0](https://github.com/eng618/eng/compare/v1.8.3...v1.9.0) (2026-03-11)


### Features

* **dotfiles:** Add 'doctor' command to validate secrets and templates ([4aec62d](https://github.com/eng618/eng/commit/4aec62d7141c7fc8cfe4b327e64bc5f26af70540))
* **dotfiles:** Add "Bitwarden" to cSpell custom words list ([433fd31](https://github.com/eng618/eng/commit/433fd31f1afe192529331b833e2ce6ddd9c6f0ae))
* **dotfiles:** Enhance SSH setup and validation for private repositories ([7bb6a2d](https://github.com/eng618/eng/commit/7bb6a2d8612fe393605f364a817801a2c487030b))
* **dotfiles:** Integrate secrets restore into setup ([8255db5](https://github.com/eng618/eng/commit/8255db53d3f1bc66da5e2138b14839342c66000f))
* **system:** Harden dotfiles SSH bootstrap flow ([bdecb70](https://github.com/eng618/eng/commit/bdecb70606efa735bfd588bd40fe0a9a288b2056))

## [1.8.3](https://github.com/eng618/eng/compare/v1.8.2...v1.8.3) (2026-03-05)


### Bug Fixes

* **lint:** Enhance package manager detection and error logging in lint setup ([9edf62d](https://github.com/eng618/eng/commit/9edf62df3d1ae66bf425b902d2affacea2251387))

## [1.8.2](https://github.com/eng618/eng/compare/v1.8.1...v1.8.2) (2026-03-05)


### Miscellaneous

* **lint:** Improve logging and update dependency handling in lint setup ([3a6752f](https://github.com/eng618/eng/commit/3a6752feebbdb286ee807233d2a152050c4d3cfc))
* Update Go version to 1.26 and adjust related configurations ([1bdbc8c](https://github.com/eng618/eng/commit/1bdbc8c7050179e267fb5203a60871d6c8208a1a))

## [1.8.1](https://github.com/eng618/eng/compare/v1.8.0...v1.8.1) (2026-02-08)


### Miscellaneous

* Update the standard order of fields for package.json files. ([67f0af0](https://github.com/eng618/eng/commit/67f0af0c8e597850fae1698867450ea169ce8f1f))

## [1.8.0](https://github.com/eng618/eng/compare/v1.7.0...v1.8.0) (2026-02-08)


### Features

* Update ESLint configuration templates to use consolidated presets and add a check for redundant linting dependencies. ([606864b](https://github.com/eng618/eng/commit/606864b7dbb0a9b01c58a76871815d578238c248))

## [1.7.0](https://github.com/eng618/eng/compare/v1.6.1...v1.7.0) (2026-02-07)


### Features

* Allow spinner output to be redirected for testing and add unit tests. ([62b2932](https://github.com/eng618/eng/commit/62b2932a26bbcdc36e3405b79ecfd0d5b6f159e5))


### Bug Fixes

* Remove unneeded downstream dependency ([78d84d4](https://github.com/eng618/eng/commit/78d84d4a705766048a2e7d29090807c52c837fc6))

## [1.6.1](https://github.com/eng618/eng/compare/v1.6.0...v1.6.1) (2026-02-07)


### Bug Fixes

* Update prettier config dependency from `[@gv-tech](https://github.com/gv-tech)` to `[@eng618](https://github.com/eng618)`. ([8efbe28](https://github.com/eng618/eng/commit/8efbe28a57d67ea7919b0749df944680a85c5c58))

## [1.6.0](https://github.com/eng618/eng/compare/v1.5.0...v1.6.0) (2026-02-07)


### Features

* Add Next.js ESLint configuration and refactor existing configs to use `@gv-tech/eslint-config` presets. ([84ebf1e](https://github.com/eng618/eng/commit/84ebf1e4853366513509050ca686427d4d45919c))

## [1.5.0](https://github.com/eng618/eng/compare/v1.4.0...v1.5.0) (2026-02-07)


### Features

* Add Codacy code coverage reporting to Go CI, a local coverage view task, and document the new token. ([858ad29](https://github.com/eng618/eng/commit/858ad29ed357cb134da5cb3fd3188f4fd48fd10d))

## [1.4.0](https://github.com/eng618/eng/compare/v1.3.8...v1.4.0) (2026-02-07)


### Features

* Configure release-please using manifest and config files ([ca297b0](https://github.com/eng618/eng/commit/ca297b041146c2156c00308bf2c3c7e6f6763a8c))
* Introduce Release Please for automated versioning and release management, deprecating manual release tasks and updating release documentation and Homebrew token usage. ([4448900](https://github.com/eng618/eng/commit/4448900626dc619debdc9ba1ca1b8d5730cbb446))


### Miscellaneous

* **CHANGELOG:** Update [skip-ci] ([184c8bb](https://github.com/eng618/eng/commit/184c8bb3ad0d711e73458e1e5c6a9a81e74faddb))
* Quote the echo command string in the changelog task for consistency. ([d38f84e](https://github.com/eng618/eng/commit/d38f84ef22c5c28bafc249b8d96f81fc4f2894ef))

## [Unreleased]

### Chore

- Quote the echo command string in the changelog task for consistency.

### Feat

- configure release-please using manifest and config files
- Introduce Release Please for automated versioning and release management, deprecating manual release tasks and updating release documentation and Homebrew token usage.


<a name="v1.3.8"></a>

## [v1.3.8] - 2026-02-06


<a name="v1.3.7"></a>

## [v1.3.7] - 2026-02-05

### Ci

- Use `go.mod` for Go version in linting and remove Go 1.24 from the test matrix.
- update Go version matrix to include 1.24 and 1.26.0-rc2

### Feat

- introduce a dedicated lint job and refactor the test workflow with updated Go versions and dependencies.
- Update Go CI matrix to include upcoming RC versions and adapt linting steps for stable and RC/beta Go versions.

### Fix

- Correct Go 1.26.0 release candidate version string from `1.26.0-rc2` to `1.26.0-rc.2` in the CI workflow.
- **lint:** add prettier-plugin-organize-imports dependency

### Refactor

- wrap JSON unmarshalling error using %w.


<a name="v1.3.6"></a>

## [v1.3.6] - 2026-02-03

### Feat

- Introduce tests for the Homebrew update tool, refactor its configuration and formula generation, and add tool-specific Taskfile commands.


<a name="v1.3.5"></a>

## [v1.3.5] - 2026-02-03

### Ci

- Add concurrency control, job timeouts, and refine permissions in GitHub workflows.

### Feat

- add documentation for the automated release and Homebrew publication process.

### Fix

- remove unnecessary backslash escapes in string literal


<a name="v1.3.4"></a>

## [v1.3.4] - 2026-02-03

### Chore

- update Homebrew publish workflow by removing numeric tag trigger, adding a checkout step, and downgrading download-artifact action to v6.


<a name="v1.3.3"></a>

## [v1.3.3] - 2026-02-03

### Ci

- fix path


<a name="1.3.2"></a>

## [1.3.2] - 2026-02-03


<a name="v1.3.2"></a>

## [v1.3.2] - 2026-02-03

### Ci

- update workflows

### Docs

- update architecture and command reference documentation


<a name="1.3.1"></a>

## [1.3.1] - 2026-02-03


<a name="v1.3.1"></a>

## [v1.3.1] - 2026-02-03

### Build

- bump deps


<a name="1.3.0"></a>

## [1.3.0] - 2026-02-03


<a name="v1.3.0"></a>

## [v1.3.0] - 2026-02-03

### Build

- **deps:** bump actions/upload-artifact from 5 to 6 ([#43](https://github.com/eng618/eng/issues/43))
- **deps:** bump actions/download-artifact from 6 to 7 ([#44](https://github.com/eng618/eng/issues/44))

### Feat

- **project:** add project-based repository management ([#45](https://github.com/eng618/eng/issues/45))


<a name="v1.1.5"></a>

## [v1.1.5] - 2026-01-20

### Fix

- correct path to homebrew-update.go in publish workflow


<a name="v1.1.4"></a>

## [v1.1.4] - 2026-01-20

### Fix

- add Go setup step before checksum extraction in publish workflow
- improve environment variable checks and update Git credentials handling in homebrew-update.go


<a name="v1.1.3"></a>

## [v1.1.3] - 2026-01-20

### Fix

- change package declaration from 'tools' to 'main' in homebrew-update.go


<a name="v1.1.2"></a>

## [v1.1.2] - 2026-01-20

### Feat

- implement Homebrew formula update script and remove deprecated parameter sweep files


<a name="v1.1.1"></a>

## [v1.1.1] - 2026-01-20

### Ci

- update ci to work correctly and modernize actions ([#42](https://github.com/eng618/eng/issues/42))


<a name="v1.2.0"></a>

## [v1.2.0] - 2026-01-20


<a name="v1.1.0"></a>

## [v1.1.0] - 2026-01-20

### Chore

- **main:** release 1.1.0 ([#41](https://github.com/eng618/eng/issues/41))

### Ci

- use 'goreleaser build --clean' to produce artifacts (avoid release flags)

### Feat

- remove deprecated Parable Bloom CLI commands and associated tests

### Fix

- correct syntax error in pull_request_target types array


<a name="v1.0.0"></a>

## [v1.0.0] - 2026-01-20

### Chore

- **ci:** trigger publish-to-homebrew on Release Please workflow_run and handle tag resolution
- **main:** release 1.0.0 ([#40](https://github.com/eng618/eng/issues/40))

### Ci

- run Go CI for PRs created by github-actions (pull_request_target)
- run publish-to-homebrew on Release Please completion only when a release was created


<a name="v0.33.0"></a>

## [v0.33.0] - 2026-01-20

### Build

- **deps:** bump actions/download-artifact from 6 to 7 ([#35](https://github.com/eng618/eng/issues/35))
- **deps:** bump actions/upload-artifact from 5 to 6 ([#34](https://github.com/eng618/eng/issues/34))

### Chore

- remove deprecated workflow files for parameter sweep and performance checks
- **main:** release 0.33.0 ([#39](https://github.com/eng618/eng/issues/39))

### Ci

- fix ci build issues ([#38](https://github.com/eng618/eng/issues/38))

### Feat

- update Go version matrix and switch to golangci-lint GitHub Action
- update golangci-lint version and streamline Homebrew formula generation
- add concurrency settings for Homebrew and Release workflows
- implement release workflow and configuration for automated versioning

### Fix

- reorganize permissions section in release-please workflow
- correct Go version format in workflow matrix
- correct Go version format in workflow matrix
- update Go version matrix to include 1.26-rc.2
- correct key in release-please manifest
- update golangci-lint installation method to use latest version
- update golangci-lint installation method to use curl script


<a name="v0.32.0"></a>

## [v0.32.0] - 2026-01-20

### Chore

- update golangci-lint installation method to use latest version
- **CHANGELOG:** update [skip-ci]

### Fix

- update cleanup command to use apt-get for consistency
- update cleanup commands to use apt-get for consistency

### Refactor

- mark Parable Bloom tests as deprecated and provide alternative usage instructions


<a name="v0.31.2"></a>

## [v0.31.2] - 2026-01-16

### Chore

- update golangci-lint installation method and reorder steps in CI workflow


<a name="v0.31.1"></a>

## [v0.31.1] - 2026-01-16

### Chore

- update indirect dependencies for go-viper/mapstructure and golang.org/x packages


<a name="v0.31.0"></a>

## [v0.31.0] - 2026-01-16

### Chore

- add deprecation notices to parable_bloom packages, migrating to level-builder CLI
- Add deprecation notices to old eng CLI common files

### Feat

- implement process management commands for killing ports and processes
- enhance update command with cleanup timeout and multi-select for cleanup operations
- implement masking functionality for grid cells in level generation and rendering

### Style

- format error and log messages for improved readability


<a name="v0.30.1"></a>

## [v0.30.1] - 2026-01-08

### Fix

- comment out unused linters in golangci-lint configuration
- add #nosec comments to exec.Command calls for security linting

### Refactor

- restructure vine generation functions for clarity and improved flow
- rename GenerateWithProfile and GenerateLevel to CreateLevelWithProfile and CreateGameLevel for consistency


<a name="v0.30.0"></a>

## [v0.30.0] - 2026-01-08

### Feat

- update linter configurations and remove unnecessary nolint comments
- update dependencies and improve command argument handling
- enhance level generation with seed & rendering ([#36](https://github.com/eng618/eng/issues/36))

### Refactor

- rename LogWriter and LogErrorWriter to CMDWriter and CMDErrorWriter for clarity

### BREAKING CHANGE


Internal package structure completely reorganized

* fix: update golangci-lint version to v2.8.0 and remove output formatting settings

---------


<a name="v0.29.7"></a>

## [v0.29.7] - 2025-12-24

### Feat

- **proxy:** enhance proxy listing and environment variable management
- **proxy:** add toggle and set commands for proxy management


<a name="v0.29.6"></a>

## [v0.29.6] - 2025-12-24

### Feat

- **gitlab:** add GitLab authentication and MR rules management


<a name="v0.29.5"></a>

## [v0.29.5] - 2025-12-20

### Feat

- **prerequisites:** add Bitwarden SSH key retrieval for GitHub setup


<a name="v0.29.4"></a>

## [v0.29.4] - 2025-12-20

### Chore

- update dependabot.yml to monitor pub dependencies

### Feat

- add Bitwarden CLI to software list

### Reverts

- chore: update dependabot.yml to monitor pub dependencies


<a name="v0.29.3"></a>

## [v0.29.3] - 2025-12-20

### Feat

- add Antigravity software to the system software list
- **software_list:** add Spotify to the software list

### Refactor

- standardize single quotes and update validate task


<a name="v0.29.2"></a>

## [v0.29.2] - 2025-12-19

### Feat

- Add tests for system prerequisites, proxy, software list, setup, and update commands, and refactor command execution for improved testability.

### Refactor

- apply linter fixes, standardize comments, and update error wrapping.


<a name="v0.29.1"></a>

## [v0.29.1] - 2025-12-19

### Feat

- introduce config migration and rename dotfiles and git development path keys


<a name="v0.29.0"></a>

## [v0.29.0] - 2025-12-19

### Feat

- Add software installation to setup command and refactor config utilities for clarity.
- improve dotfiles update by using `git pull` for worktrees and add error logging for temporary script removal.

### Fix

- improve error handling in homebrew setup and expand config tests

### Test

- add comprehensive tests for dotfiles config utilities


<a name="v0.28.13"></a>

## [v0.28.13] - 2025-12-19


<a name="v0.28.12"></a>

## [v0.28.12] - 2025-12-19

### Feat

- add checkout command for managing dotfiles and implement bare repository checkout functionality


<a name="v0.28.11"></a>

## [v0.28.11] - 2025-12-18

### Feat

- orchestrate system setup steps, add `oh-my-zsh` subcommand, and directly invoke dotfiles installation.

### Fix

- **lint:** format fiels


<a name="v0.28.10"></a>

## [v0.28.10] - 2025-12-18

### Ci

- remove tag triggers from Go workflow

### Feat

- simplify Homebrew installation by removing user choice and executing a downloaded script


<a name="v0.28.9"></a>

## [v0.28.9] - 2025-12-18

### Feat

- **prerequisites:** add interactive Homebrew install method selection


<a name="v0.28.8"></a>

## [v0.28.8] - 2025-12-18

### Chore

- **CHANGELOG:** update [skip-ci]

### Fix

- **system:** update Homebrew installation to pipe script to bash

### Refactor

- **ci:** remove CI changelog generation, add local pre-commit hooks


<a name="v0.28.7"></a>

## [v0.28.7] - 2025-12-18

### Feat

- **ci:** add main branch checkout for changelog generation on tag pushes


<a name="v0.28.6"></a>

## [v0.28.6] - 2025-12-18

### Chore

- **ci:** add git-chglog installation to Go workflow


<a name="v0.28.5"></a>

## [v0.28.5] - 2025-12-18

### Feat

- **prerequisites:** add fallback to zsh for Homebrew installation when bash is unavailable


<a name="v0.28.4"></a>

## [v0.28.4] - 2025-12-17

### Chore

- **CHANGELOG:** update [skip-ci]

### Feat

- **dotfiles:** add status command to check dotfiles repository status

### Fix

- **tests:** update file paths in test cases to avoid case collisions
- **workflow:** update permissions and improve changelog generation


<a name="v0.28.3"></a>

## [v0.28.3] - 2025-12-17


<a name="v0.28.2"></a>

## [v0.28.2] - 2025-12-17

### Fix

- **repo:** improve error logging and handle current branch in fetch and pull


<a name="v0.28.1"></a>

## [v0.28.1] - 2025-12-17

### Fix

- **prerequisites:** standardize error messages for Homebrew, Git, and Bash


<a name="v0.28.0"></a>

## [v0.28.0] - 2025-12-17

### Feat

- **dotfiles:** update installation instructions and remove GitHub CLI check
- **dotfiles:** implement dotfiles installation and configuration commands


<a name="v0.27.9"></a>

## [v0.27.9] - 2025-12-12

### Chore

- **deps:** update Go module dependencies


<a name="v0.27.8"></a>

## [v0.27.8] - 2025-12-12

### Build

- **deps:** bump github.com/go-git/go-git/v5 from 5.16.3 to 5.16.4 ([#33](https://github.com/eng618/eng/issues/33))
- **deps:** bump golangci/golangci-lint-action from 8 to 9 ([#32](https://github.com/eng618/eng/issues/32))

### Chore

- bump golang and golangci-lint versions


<a name="v0.27.7"></a>

## [v0.27.7] - 2025-12-12

### Reverts

- ci: update Homebrew publish workflow permissions and token


<a name="v0.27.6"></a>

## [v0.27.6] - 2025-12-12

### Ci

- update Homebrew publish workflow permissions and token


<a name="v0.27.5"></a>

## [v0.27.5] - 2025-12-12

### Feat

- **system:** add asdf plugin update to system update commands

### Fix

- **ci:** update Homebrew publish workflow to use oauth2 auth token


<a name="v0.27.4"></a>

## [v0.27.4] - 2025-12-12

### Build

- **deps:** bump actions/checkout from 5 to 6 ([#31](https://github.com/eng618/eng/issues/31))

### Feat

- **update:** add auto-approve flag for cleanup operations and implement runCleanup function


<a name="v0.27.3"></a>

## [v0.27.3] - 2025-12-01

### Refactor

- enhance error handling for file closing in copyFile function


<a name="v0.27.2"></a>

## [v0.27.2] - 2025-12-01

### Fix

- **dotfiles:** run git checkout from worktree directory in resetFile


<a name="v0.27.1"></a>

## [v0.27.1] - 2025-12-01

### Refactor

- **dotfiles:** improve git command execution with better output handling and logging


<a name="v0.27.0"></a>

## [v0.27.0] - 2025-12-01


<a name="v0.26.6"></a>

## [v0.26.6] - 2025-11-19

### Chore

- Update go module dependencies and add github.com/clipperhouse/stringish.


<a name="v0.26.5"></a>

## [v0.26.5] - 2025-11-05


<a name="v0.26.4"></a>

## [v0.26.4] - 2025-11-05

### Feat

- **files:** expand supported file types in find_and_delete command

### Test

- add edge case tests for file extension matching


<a name="v0.26.3"></a>

## [v0.26.3] - 2025-11-05

### Feat

- **config:** add help text to proxy selection prompt
- **files:** add support for .m4v video files


<a name="v0.26.2"></a>

## [v0.26.2] - 2025-11-04

### Chore

- **CHANGELOG:** update [skip-ci]

### Feat

- add filename flag to find and delete command


<a name="v0.26.1"></a>

## [v0.26.1] - 2025-11-04

### Feat

- add Go code formatting tasks to Taskfile

### Style

- standardize indentation to spaces in Go files


<a name="v0.26.0"></a>

## [v0.26.0] - 2025-11-04

### Feat

- **cmd:** move FindNonMovieFoldersCmd from system to files


<a name="v0.25.16"></a>

## [v0.25.16] - 2025-11-04

### Feat

- **files:** add --list-extensions flag to list file extensions


<a name="v0.25.15"></a>

## [v0.25.15] - 2025-11-04

### Build

- **deps:** bump actions/download-artifact from 5 to 6 ([#29](https://github.com/eng618/eng/issues/29))
- **deps:** bump actions/upload-artifact from 4 to 5 ([#28](https://github.com/eng618/eng/issues/28))

### Chore

- **CHANGELOG:** update [skip-ci]
- **build:** add echo feedback and silence to changelog task

### Feat

- **files:** add findAndDelete command with extended file type support


<a name="v0.25.14"></a>

## [v0.25.14] - 2025-10-20

### Chore

- **eslint:** Update ESLint config templates to latest import styles


<a name="v0.25.13"></a>

## [v0.25.13] - 2025-10-20

### Refactor

- **eslint-config:** remove TS parser import and use string reference


<a name="v0.25.12"></a>

## [v0.25.12] - 2025-10-20

### Docs

- add Codacy code quality badge to README

### Feat

- **codemod:** add TS detection and update ESLint configs


<a name="v0.25.11"></a>

## [v0.25.11] - 2025-10-20

### Feat

- **codemod:** embed ESLint config templates for enhanced maintainability


<a name="v0.25.10"></a>

## [v0.25.10] - 2025-10-20

### Feat

- **codemod:** add optional echo linting setup


<a name="v0.25.9"></a>

## [v0.25.9] - 2025-10-14

### Chore

- **deps:** update Go dependencies including go-git, crypto, net, and sys modules

### Feat

- **codemod:** add prettier command for code formatting


<a name="v0.25.8"></a>

## [v0.25.8] - 2025-10-06

### Build

- update tooling

### Fix

- linter issues


<a name="v0.25.7"></a>

## [v0.25.7] - 2025-10-03

### Build

- **deps:** update indirect dependencies in go.mod and go.sum
- **deps:** bump github.com/spf13/cobra from 1.9.1 to 1.10.1 ([#23](https://github.com/eng618/eng/issues/23))
- **deps:** bump github.com/spf13/viper from 1.20.1 to 1.21.0 ([#22](https://github.com/eng618/eng/issues/22))
- **deps:** bump github.com/stretchr/testify from 1.10.0 to 1.11.1 ([#24](https://github.com/eng618/eng/issues/24))
- **deps:** bump actions/download-artifact from 4 to 5 ([#25](https://github.com/eng618/eng/issues/25))
- **deps:** bump actions/setup-go from 5 to 6 ([#26](https://github.com/eng618/eng/issues/26))
- **deps:** bump actions/checkout from 4 to 5 ([#27](https://github.com/eng618/eng/issues/27))

### Feat

- **files:** add find and delete command for managing file types


<a name="v0.25.6"></a>

## [v0.25.6] - 2025-08-21

### Refactor

- **findNonMovieFolders:** use prompt instead of dry-run flag


<a name="v0.25.5"></a>

## [v0.25.5] - 2025-08-21

### Fix

- update find non movies for better more reliable handling.

### Refactor

- **progress bar:** improve spinner handling


<a name="v0.25.4"></a>

## [v0.25.4] - 2025-08-19

### Fix

- **config:** create config file if it does not exist


<a name="v0.25.3"></a>

## [v0.25.3] - 2025-08-18

### Ci

- only run go 1.25
- add missing deps


<a name="v0.25.2"></a>

## [v0.25.2] - 2025-08-18

### Fix

- **compaudit:** allow run if empty


<a name="v0.25.1"></a>

## [v0.25.1] - 2025-08-18


<a name="v0.25.0"></a>

## [v0.25.0] - 2025-08-18

### Feat

- **system:** add compauditFix command to fix insecure directories reported by compaudit fix(log): ensure log functions handle errors when writing output fix(tests): improve error handling when setting info flag in DotfilesCmd tests fix(vscode): add "compaudit" to cSpell words for spell checking
- **tests:** add unit tests for dotfiles and fetch commands, and improve logging output handling

### Fix

- **dependencies:** update locafero and conc versions, and upgrade crypto, net, sys, term, and text packages


<a name="v0.24.1"></a>

## [v0.24.1] - 2025-08-14

### Fix

- **setup:** improve error handling for home directory and file closure


<a name="v0.24.0"></a>

## [v0.24.0] - 2025-08-14

### Feat

- **system:** add setup command for managing asdf plugins


<a name="v0.23.1"></a>

## [v0.23.1] - 2025-08-12

### Feat

- **tests:** ensure default branch is renamed to main in setup functions


<a name="v0.23.0"></a>

## [v0.23.0] - 2025-08-12

### Chore

- **workflows:** update permissions for GitHub Actions

### Feat

- Add Copilot command for custom instructions setup

### Fix

- **CODEOWNERS:** update CODEOWNERS to reflect correct username


<a name="v0.22.1"></a>

## [v0.22.1] - 2025-07-22

### Feat

- **config:** update example config and enhance proxy settings


<a name="v0.22.0"></a>

## [v0.22.0] - 2025-07-22

### Build

- **deps:** update all

### Chore

- **CHANGELOG:** update [skip-ci]

### Docs

- update copilot instructions and enhance README structure
- **README:** update features and command reference for git management

### Feat

- **git:** enhance getWorkingPath to support persistent flags
- **git:** add commands for managing multiple git repositories
- **go.yml:** add changelog generation step for CI

### Refactor

- **codemod:** simplify command handling for lint dependency installation


<a name="v0.21.3"></a>

## [v0.21.3] - 2025-06-06

### Chore

- clean up code structure and improve readability

### Refactor

- **codemod:** enhance lint dependency installation logic


<a name="v0.21.2"></a>

## [v0.21.2] - 2025-06-06

### Chore

- remove outdated Makefile


<a name="v0.21.1"></a>

## [v0.21.1] - 2025-06-06

### Chore

- update go-git and other dependencies to latest versions


<a name="v0.21.0"></a>

## [v0.21.0] - 2025-06-06

### Build

- **deps:** update all packages
- **deps:** bump golangci/golangci-lint-action from 7 to 8 ([#18](https://github.com/eng618/eng/issues/18))

### Chore

- PR reviewers from dependabot -> CODEOWNERS
- update CODEOWNERS
- move PR reviewers to CODEOWNER

### Refactor

- **codemod:** simplify eslint configuration and update lint scripts


<a name="v0.20.5"></a>

## [v0.20.5] - 2025-05-29

### Feat

- **codemod:** update lint dependencies and refine lint-staged config


<a name="v0.20.4"></a>

## [v0.20.4] - 2025-05-23

### Feat

- enhance lint scripts in package.json with caching and add lint report generation


<a name="v0.20.3"></a>

## [v0.20.3] - 2025-05-23

### Feat

- implement lint setup command with improved error handling and structured package.json updates
- enhance package.json writing with ordered fields and improved error handling
- streamline Husky setup by replacing command execution with direct file writing for pre-commit hook


<a name="v0.20.2"></a>

## [v0.20.2] - 2025-05-23

### Feat

- update lint setup command to use latest package versions and change husky installation command


<a name="v0.20.1"></a>

## [v0.20.1] - 2025-05-23

### Feat

- enhance lint setup command with improved error handling and support for legacy peer dependencies

### Refactor

- improve working directory management in TestLintSetupCmd


<a name="v0.20.0"></a>

## [v0.20.0] - 2025-05-23

### Feat

- add codemod command with lint setup functionality and update Copilot instructions

### Test

- refactor proxy configuration saving logic and enhance test coverage for proxy settings


<a name="v0.19.8"></a>

## [v0.19.8] - 2025-05-05

### Feat

- add support for custom no_proxy settings in proxy configuration


<a name="v0.19.7"></a>

## [v0.19.7] - 2025-05-01

### Chore

- update dependencies in go.mod and go.sum to latest versions

### Feat

- enhance PullRebaseBareRepo with autostash and progress options


<a name="v0.19.6"></a>

## [v0.19.6] - 2025-04-30

### Docs

- add command descriptions for config, dotfiles repo, email, and verbose commands

### Feat

- update version command to suggest automatic updates and provide alternative installation instructions
- implement error handling in down and up commands; add utils functions for process management and verbose flag checks

### Refactor

- rename EnsureOnMaster to EnsureOnMain and update related logic


<a name="v0.19.5"></a>

## [v0.19.5] - 2025-04-30

### Feat

- enhance dotfiles commands with info flag and improved error messages


<a name="v0.19.4"></a>

## [v0.19.4] - 2025-04-30

### Feat

- enhance update instructions for Homebrew and manual installation methods


<a name="v0.19.3"></a>

## [v0.19.3] - 2025-04-30

### Feat

- extend Homebrew installation prefixes to include Linuxbrew support


<a name="v0.19.2"></a>

## [v0.19.2] - 2025-04-30

### Feat

- enhance version command with verbose logging for Homebrew update process and GitHub release fetching


<a name="v0.19.1"></a>

## [v0.19.1] - 2025-04-30

### Feat

- add --update flag to version command for Homebrew updates and enhance logging with debug level


<a name="v0.19.0"></a>

## [v0.19.0] - 2025-04-30

### Feat

- improve version command documentation and enhance error handling for GitHub API requests


<a name="v0.18.4"></a>

## [v0.18.4] - 2025-04-30

### Feat

- enhance findNonMovieFolders command with improved logging and spinner handling


<a name="v0.18.3"></a>

## [v0.18.3] - 2025-04-30

### Feat

- update ldflags in goreleaser.yaml for versioning and improve snapshot version template formatting


<a name="v0.18.2"></a>

## [v0.18.2] - 2025-04-29

### Feat

- refactor version command to use logging instead of fmt for output and improve error handling
- enhance findNonMovieFolders command with improved spinner handling and error logging
- improve version command with spinner for update checks and enhanced error handling


<a name="v0.18.1"></a>

## [v0.18.1] - 2025-04-29

### Feat

- enhance version command to check for latest release on GitHub
- add version command with build information and refactor version handling
- enhance killPort command with improved argument validation and error handling

### Refactor

- remove unnecessary time delay after scan completion


<a name="v0.18.0"></a>

## [v0.18.0] - 2025-04-29

### Feat

- enhance findNonMovieFolders command with improved argument handling and progress feedback


<a name="v0.17.22"></a>

## [v0.17.22] - 2025-04-29

### Feat

- enhance spinner functionality with progress tracking for folder scanning


<a name="v0.17.21"></a>

## [v0.17.21] - 2025-04-29

### Feat

- add progress tracking to findNonMovieFolders command with spinner updates
- add spinner utility for improved command feedback during folder scanning


<a name="v0.17.20"></a>

## [v0.17.20] - 2025-04-29

### Refactor

- streamline findNonMovieFolders logic and improve directory handling


<a name="v0.17.19"></a>

## [v0.17.19] - 2025-04-29

### Refactor

- simplify findNonMovieFolders command and improve error handling


<a name="v0.17.18"></a>

## [v0.17.18] - 2025-04-29

### Fix

- streamline folder deletion logic in findNonMovieFolders command


<a name="v0.17.17"></a>

## [v0.17.17] - 2025-04-29

### Refactor

- improve error handling and logging in findNonMovieFolders command


<a name="v0.17.16"></a>

## [v0.17.16] - 2025-04-29

### Refactor

- enhance error logging for directory search in findNonMovieFolders command


<a name="v0.17.15"></a>

## [v0.17.15] - 2025-04-29

### Feat

- add Brew command to update Homebrew packages


<a name="v0.17.14"></a>

## [v0.17.14] - 2025-04-29

### Refactor

- streamline verbose logging in findNonMovieFolders command


<a name="v0.17.13"></a>

## [v0.17.13] - 2025-04-29

### Refactor

- improve logging for folder checks in findNonMovieFolders command


<a name="v0.17.12"></a>

## [v0.17.12] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Refactor

- **proxy:** enhance proxy command to manage multiple configurations and improve user interaction ([#16](https://github.com/eng618/eng/issues/16))


<a name="v0.17.11"></a>

## [v0.17.11] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Fix

- correct typo in fetch command description and enhance environment variable handling
- enhance proxy command output with detailed environment variables


<a name="v0.17.10"></a>

## [v0.17.10] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Fix

- update log message and command syntax for Ubuntu system updates
- replace log.Message with log.Success for successful update notifications
- correct syntax for CI skip condition in GitHub Actions workflow


<a name="v0.17.9"></a>

## [v0.17.9] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Fix

- update command execution for Ubuntu system updates to use bash for proper command parsing
- ensure CI is skipped for commits with [skip ci] or [skip-ci] messages


<a name="v0.17.8"></a>

## [v0.17.8] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Feat

- update: support WSL Linux systems


<a name="v0.17.7"></a>

## [v0.17.7] - 2025-04-22

### Chore

- **CHANGELOG:** update [skip-ci]

### Feat

- add version assignment to Homebrew formula without 'v' prefix


<a name="v0.17.6"></a>

## [v0.17.6] - 2025-04-22

### Feat

- enhance system update command with verbose logging and support for isVerbose flag


<a name="v0.17.5"></a>

## [v0.17.5] - 2025-04-18

### Feat

- add step to calculate version without 'v' prefix for Homebrew publishing


<a name="v0.17.4"></a>

## [v0.17.4] - 2025-04-18

### Refactor

- streamline environment variable definitions for Homebrew publishing


<a name="v0.17.3"></a>

## [v0.17.3] - 2025-04-18

### Fix

- correct format specification for windows archive in goreleaser configuration


<a name="v0.17.2"></a>

## [v0.17.2] - 2025-04-18

### Build

- **deps:** bump golang.org/x/net from 0.37.0 to 0.38.0 ([#15](https://github.com/eng618/eng/issues/15))

### Feat

- implement version command and enhance build metadata injection

### Refactor

- rename UpdateSystemCmd to UpdateCmd for consistency and clarity
- enhance logging for config file reading with verbose output

### Test

- add unit tests for IsVerbose and SyncDirectory functions


<a name="v0.17.1"></a>

## [v0.17.1] - 2025-04-16

### Feat

- add system update logic including brew

### Refactor

- redirect output streams to log writers in StartChildProcess and PullLatestCode
- improve documentation and organization of log package functions


<a name="v0.17.0"></a>

## [v0.17.0] - 2025-04-16

### Feat

- add verbose command for managing verbose output settings

### Fix

- linter issues and minor organizations

### Refactor

- restructure command organization and add proxy management features - Moved config commands to a dedicated config package - Created dotfiles package with commands for managing dotfiles - Added system commands for managing system settings and proxy configuration - Implemented proxy configuration management with user prompts - Removed obsolete commands and files for better clarity and organization


<a name="v0.16.15"></a>

## [v0.16.15] - 2025-04-04

### Fix

- update command in Homebrew formula to use '--help' instead of '--version'


<a name="v0.16.14"></a>

## [v0.16.14] - 2025-04-04

### Fix

- correct string interpolation syntax in Homebrew formula


<a name="v0.16.13"></a>

## [v0.16.13] - 2025-04-04

### Fix

- update checksum retrieval logic and escape characters in Homebrew formula


<a name="v0.16.12"></a>

## [v0.16.12] - 2025-04-04

### Fix

- enhance Homebrew formula for multi-architecture support and improve installation logging


<a name="v0.16.11"></a>

## [v0.16.11] - 2025-04-04

### Fix

- correct syntax for accessing checksums in Homebrew formula


<a name="v0.16.10"></a>

## [v0.16.10] - 2025-04-04

### Fix

- improve checksum retrieval logic in Homebrew publish workflow


<a name="v0.16.9"></a>

## [v0.16.9] - 2025-04-04

### Fix

- update checksum retrieval method in Homebrew publish workflow to use jq


<a name="v0.16.8"></a>

## [v0.16.8] - 2025-04-04

### Fix

- simplify checksum retrieval in Homebrew publish workflow


<a name="v0.16.7"></a>

## [v0.16.7] - 2025-04-04

### Fix

- update Homebrew publish workflow to include checksum generation for artifacts


<a name="v0.16.6"></a>

## [v0.16.6] - 2025-04-04

### Fix

- update sha256 command in Homebrew formula to use awk instead of cut


<a name="v0.16.5"></a>

## [v0.16.5] - 2025-04-04

### Fix

- add publish job to download dist directory in Homebrew workflow


<a name="v0.16.4"></a>

## [v0.16.4] - 2025-04-04

### Fix

- update upload and download artifact actions to version 4 in Homebrew publish workflow


<a name="v0.16.3"></a>

## [v0.16.3] - 2025-04-04

### Fix

- add steps to persist and download dist directory in Homebrew publish workflow


<a name="v0.16.2"></a>

## [v0.16.2] - 2025-04-04

### Fix

- update sha256 command in Homebrew formula to use cut instead of awk


<a name="v0.16.1"></a>

## [v0.16.1] - 2025-04-04

### Fix

- remove unnecessary dependency declaration for Homebrew formula


<a name="v0.16.0"></a>

## [v0.16.0] - 2025-04-04

### Build

- **deps:** bump github.com/spf13/viper from 1.19.0 to 1.20.1 ([#13](https://github.com/eng618/eng/issues/13))
- **deps:** bump golangci/golangci-lint-action from 6 to 7 ([#14](https://github.com/eng618/eng/issues/14))

### Feat

- add updateSystem command to perform system updates for Ubuntu
- add findNonMovieFolders command to identify and manage non-movie directories

### Fix

- update sha256 paths and install command in Homebrew publish workflow

### Refactor

- update comments in repo.go for clarity and detail
- enhance copyFile function to support verbose logging


<a name="v0.15.13"></a>

## [v0.15.13] - 2025-03-12

### Ci

- dynamic directory


<a name="v0.15.12"></a>

## [v0.15.12] - 2025-03-11

### Ci

- update paths


<a name="v0.15.11"></a>

## [v0.15.11] - 2025-03-11

### Ci

- remove debug statements


<a name="v0.15.10"></a>

## [v0.15.10] - 2025-03-11


<a name="v0.15.9"></a>

## [v0.15.9] - 2025-03-11

### Ci

- update paths


<a name="v0.15.8"></a>

## [v0.15.8] - 2025-03-11

### Ci

- update debug statements


<a name="v0.15.7"></a>

## [v0.15.7] - 2025-03-11

### Ci

- add debug statements


<a name="v0.15.6"></a>

## [v0.15.6] - 2025-03-11

### Fix

- path correction


<a name="v0.15.5"></a>

## [v0.15.5] - 2025-03-11

### Feat

- update Homebrew formula for multi-architecture support and set Go version to stable


<a name="v0.15.4"></a>

## [v0.15.4] - 2025-03-11

### Ci

- use PAT


<a name="v0.15.3"></a>

## [v0.15.3] - 2025-03-11

### Ci

- add token deploy


<a name="v0.15.2"></a>

## [v0.15.2] - 2025-03-11

### Ci

- fixes for git commands


<a name="v0.15.1"></a>

## [v0.15.1] - 2025-03-11


<a name="v0.15.0"></a>

## [v0.15.0] - 2025-03-11

### Build

- **deps:** bump github.com/go-git/go-git/v5 from 5.13.2 to 5.14.0 ([#12](https://github.com/eng618/eng/issues/12))

### Chore

- update Go version to 1.24 in workflows and configuration files

### Ci

- add golangci-lint

### Docs

- update README with homebrew formula link; improve config error logging

### Feat

- enhance workflows with task-based commands and improved Homebrew formula


<a name="v0.14.13"></a>

## [v0.14.13] - 2025-02-12

### Feat

- update GoReleaser workflow to combine installation and execution steps


<a name="v0.14.12"></a>

## [v0.14.12] - 2025-02-12

### Feat

- add GITHUB_TOKEN environment variable to GoReleaser workflow


<a name="v0.14.11"></a>

## [v0.14.11] - 2025-02-12

### Feat

- specify GoReleaser version and distribution in Homebrew publish workflow


<a name="v0.14.10"></a>

## [v0.14.10] - 2025-02-12

### Feat

- update GoReleaser action to version 6 in Homebrew publish workflow


<a name="v0.14.9"></a>

## [v0.14.9] - 2025-02-12

### Feat

- replace manual GoReleaser installation with GitHub Action for improved workflow


<a name="v0.14.8"></a>

## [v0.14.8] - 2025-02-12

### Feat

- add GITHUB_TOKEN environment variable for GoReleaser installation


<a name="v0.14.7"></a>

## [v0.14.7] - 2025-02-12

### Feat

- integrate GoReleaser for streamlined Homebrew publishing and update asset paths


<a name="v0.14.6"></a>

## [v0.14.6] - 2025-02-11

### Feat

- add verification step for binary version in Homebrew publish workflow


<a name="v0.14.5"></a>

## [v0.14.5] - 2025-02-11


<a name="v0.14.4"></a>

## [v0.14.4] - 2025-02-11

### Chore

- update GitHub Actions to use latest versions of checkout and setup-go
- **CHANGELOG:** update [skip-ci]

### Feat

- set execute permissions for the build output in Homebrew publish workflow
- update Homebrew publish workflow to use version tags instead of branch name
- add GitHub Actions workflow for publishing to Homebrew
- add caching for Go modules and build to improve CI performance

### Reverts

- feat: add caching for Go modules and build to improve CI performance


<a name="v0.14.3"></a>

## [v0.14.3] - 2025-02-08

### Chore

- **CHANGELOG:** update [skip-ci]

### Docs

- enhance comments for SyncDirectory and copyFile functions to clarify parameters and return values
- improve comments for StartChildProcess function to clarify behavior and parameters
- enhance documentation for config and log packages

### Feat

- enhance dotfiles commands with verbose logging and error handling
- add verbose flag for enhanced output control
- add fetch and sync commands for managing dotfiles repository
- set default workTree to HOME environment variable in dotfiles configuration
- add command to set dotfiles repository path and implement related functionality


<a name="v0.14.2"></a>

## [v0.14.2] - 2025-02-08

### Build

- update all mods

### Chore

- update Go version to 1.23.6 and fix archive formats in goreleaser config
- various improvements
- **CHANGELOG:** update [skip-ci]

### Docs

- update README

### Feat

- **ts:** add new command for tailscale help
- **ts:** add new command for tailscale help


<a name="v0.14.1"></a>

## [v0.14.1] - 2024-10-31

### Build

- bump deps, and go version

### Chore

- **CHANGELOG:** update [skip-ci]

### Ci

- update releaser properties
- test latest go version
- **goreleaser:** update version


<a name="v0.14.0"></a>

## [v0.14.0] - 2024-06-12

### Build

- **deps:** upgrade all
- **deps:** bump github.com/go-git/go-git/v5 from 5.11.0 to 5.12.0
- **deps:** bump golang.org/x/net from 0.22.0 to 0.23.0 ([#6](https://github.com/eng618/eng/issues/6))
- **deps:** bump github.com/fatih/color from 1.16.0 to 1.17.0 ([#7](https://github.com/eng618/eng/issues/7))

### Chore

- **CHANGELOG:** update [skip-ci]

### Docs

- **README:** various updates
- **README:** add badges

### Feat

- **dotfiles:** add sync command
- **killPort:** add new command


<a name="v0.13.0"></a>

## [v0.13.0] - 2024-03-05

### Build

- update all dependencies
- **deps:** update all
- **deps:** bump all
- **go:** upgrade to 1.22
- **task:** add task configuration

### Chore

- add CODEOWNERS
- **CHANGELOG:** update [skip-ci]

### Ci

- **actions:** upgrade
- **dependabot:** add config file

### Docs

- **config:** update descritpions

### Feat

- **system:** add base command, and sub command
- **task:** add alias for install

### Fix

- **lint:** check error


<a name="v0.0.4"></a>

## [v0.0.4] - 2023-12-31

### Build

- **deps:** update all

### Chore

- **CHANGELOG:** update [skip-ci]


<a name="v0.0.3"></a>

## [v0.0.3] - 2023-12-31

### Chore

- **changelog:** add config and initial changelog


<a name="v0.0.2"></a>

## [v0.0.2] - 2023-12-31

### Build

- **releaser:** add config file


<a name="v0.0.1"></a>

## [v0.0.1] - 2023-12-31

### Chore

- personalize

### Ci

- update go version
- create go action

### Feat

- start config example
- **config:** confirm/update email
- **eng:** base cli generated
- **header:** update ascii


<a name="v0.12.1"></a>

## [v0.12.1] - 2023-12-19

### Build

- **makefile:** update depricated flag

### Chore

- update changelog [skip ci]

### Feat

- **db:** return set time

### Test

- **db:** add test coverage


<a name="v0.12.0"></a>

## [v0.12.0] - 2023-12-18

### Build

- remove disabled workflow
- **deps:** bump all deps
- **deps:** bump all

### Chore

- update changelog [skip ci]

### Docs

- **grammar:** updates phonetics

### Feat

- **algo:** adds anagrams package
- **db:** add in memory database example
- **leet:** add a couple answers
- **list:** standard library example
- **vowels:** add vowels algorithm package

### Fix

- **anagrams:** simplified logic

### Refactor

- **fibonacci:** clean up typos and examples
- **list:** standard library example

### Test

- remove expected output
- **slice_queue:** update examples


<a name="v0.11.8"></a>

## [v0.11.8] - 2023-10-02

### Build

- **deps:** bump actions/checkout from 3 to 4 ([#18](https://github.com/eng618/eng/issues/18))
- **deps:** bump goreleaser/goreleaser-action from 4 to 5 ([#17](https://github.com/eng618/eng/issues/17))

### Ci

- disable twitter announce


<a name="v0.11.7"></a>

## [v0.11.7] - 2023-08-18

### Build

- go1.21

### Ci

- fix action version


<a name="v0.11.6"></a>

## [v0.11.6] - 2023-08-18

### Ci

- update releaser config
- update branches


<a name="v0.11.5"></a>

## [v0.11.5] - 2023-08-13


<a name="v0.11.4"></a>

## [v0.11.4] - 2023-08-13

### Build

- **mod:** update mod


<a name="v0.11.3"></a>

## [v0.11.3] - 2023-06-10

### Chore

- update changelog [skip ci]

### Docs

- remove unneeded README

### Feat

- **examples:** add RESTFul API using Gin

### Test

- add simple test


<a name="v0.11.2"></a>

## [v0.11.2] - 2023-06-10

### Fix

- correct generics path name

### Revert

- change package name back to github hosted path ([#16](https://github.com/eng618/eng/issues/16))


<a name="v0.11.1"></a>

## [v0.11.1] - 2023-06-07

### Build

- bump go version

### Chore

- minor updates
- update changelog [skip ci]

### Docs

- add package documentation

### Feat

- add generics example ([#14](https://github.com/eng618/eng/issues/14))


<a name="v0.11.0"></a>

## [v0.11.0] - 2023-05-06

### Chore

- update changelog [skip ci]

### Ci

- update release workflow

### Fix

- fully update module name


<a name="v0.10.0"></a>

## [v0.10.0] - 2023-05-06

### Chore

- add publish command

### Ci

- remove support for go 1.18

### Feat

- update module name

### Fix

- cleanup go.mod


<a name="v0.9.2"></a>

## [v0.9.2] - 2023-04-07

### Ci

- update goreleaser


<a name="v0.9.1"></a>

## [v0.9.1] - 2023-04-07

### Chore

- minor adjustments


<a name="v0.9.0"></a>

## [v0.9.0] - 2023-04-07

### Build

- upgrade go to 1.19 latest
- bump go patch version
- **deps:** bump actions/setup-go from 3 to 4

### Chore

- update changelog [skip ci]
- update changelog [skip ci]
- update changelog template
- update changelog [skip ci]
- update changelog template
- update changelog [skip ci]
- update changelog comand
- update changelog [skip-ci]
- update changelog comand
- update changelog
- update changelog comand

### Ci

- comment out deprications
- update goreleaser
- fix go version
- add dependabot.yml
- update lint tool
- udpate to go1.20
- remove go 1.20
- add go 1.20 and update releaser version
- update actions

### Docs

- update documentation

### Feat

- go 1.20

### Test

- speed up tests un nanosecond vs second


<a name="v0.8.1"></a>

## [v0.8.1] - 2022-09-11

### Build

- add changelog command

### Chore

- update changelog
- update change log


<a name="v0.8.0"></a>

## [v0.8.0] - 2022-09-11

### Build

- upgrade go to 1.18
- update to latest go 1.17.x
- update release command

### Feat

- add package to write to a file

### Style

- apply formatting


<a name="v0.7.0"></a>

## [v0.7.0] - 2022-05-06

### Build

- add release command
- update some Makefile commands
- update remaining 1.16 references
- bump default build version to 1.17

### Chore

- create Makefile

### Ci

- update lint configuration
- remove verbose test logging
- test go 1.18 and 1.17 only
- specify coverage file
- update codecov token
- update golangci config
- only use go version n-2
- add code coverage with Codecov

### Docs

- add codecov badge
- update CHANGELOG

### Feat

- add context with timeout examples
- stub circular package


<a name="v0.6.0"></a>

## [v0.6.0] - 2021-06-17

### Docs

- update changelog [skip-ci]

### Feat

- **fibonacci:** add algorithms to calculate fib
- **queue:** add Peek method, increase test cov


<a name="v0.5.0"></a>

## [v0.5.0] - 2021-06-16

### Chore

- **lint:** correct typos and golint warnings

### Docs

- add CHANGELOG
- updated README, add module doc

### Feat

- **hash:** add hash table data structure
- **queue:** add LinkedList implementation

### Refactor

- integrated golangci-lint with config


<a name="v0.4.3"></a>

## [v0.4.3] - 2021-06-14

### Feat

- **linkedlist:** add Remove method


<a name="v0.4.2"></a>

## [v0.4.2] - 2021-06-14

### Feat

- enhanced merge sort
- made search a single package
- **queue:** add slice based queue Example
- **search:** add linear function

### Refactor

- more changes for readability
- remove Data, and simply define []int
- **linkedlist:** to be more concise

### Test

- **benchmark:** add benchmark tests


<a name="v0.4.1"></a>

## [v0.4.1] - 2021-06-11

### Ci

- fix creds


<a name="v0.4.0"></a>

## [v0.4.0] - 2021-06-11

### Ci

- add twitter creds


<a name="v0.3.0"></a>

## [v0.3.0] - 2021-06-11

### Ci

- only run goreleaser on tags


<a name="v0.2.0"></a>

## [v0.2.0] - 2021-06-11

### Refactor

- organized for ease of use


<a name="v0.1.0"></a>

## v0.1.0 - 2021-06-11

### Build

- add goreleaser and required configuration.

### Ci

- add actions to build, test, and lint

### Docs

- add Big O cheatsheet
- update readme

### Feat

- add merge sort package
- add main
- **binary:** add binary search package
- **linkedlist:** create linkedlist package
- **stack:** add stack package

### Fix

- various fixes...
- correct go mod name, and add go reportcard badge

### Refactor

- replaced how new stacks are created
- use go naming conventions for package

### Test

- add tests for merge sort
- add test cases for list
- fix delete tests
- add delete tests
- fix example output


[Unreleased]: https://github.com/eng618/eng/compare/v1.3.8...HEAD
[v1.3.8]: https://github.com/eng618/eng/compare/v1.3.7...v1.3.8
[v1.3.7]: https://github.com/eng618/eng/compare/v1.3.6...v1.3.7
[v1.3.6]: https://github.com/eng618/eng/compare/v1.3.5...v1.3.6
[v1.3.5]: https://github.com/eng618/eng/compare/v1.3.4...v1.3.5
[v1.3.4]: https://github.com/eng618/eng/compare/v1.3.3...v1.3.4
[v1.3.3]: https://github.com/eng618/eng/compare/1.3.2...v1.3.3
[1.3.2]: https://github.com/eng618/eng/compare/v1.3.2...1.3.2
[v1.3.2]: https://github.com/eng618/eng/compare/1.3.1...v1.3.2
[1.3.1]: https://github.com/eng618/eng/compare/v1.3.1...1.3.1
[v1.3.1]: https://github.com/eng618/eng/compare/1.3.0...v1.3.1
[1.3.0]: https://github.com/eng618/eng/compare/v1.3.0...1.3.0
[v1.3.0]: https://github.com/eng618/eng/compare/v1.1.5...v1.3.0
[v1.1.5]: https://github.com/eng618/eng/compare/v1.1.4...v1.1.5
[v1.1.4]: https://github.com/eng618/eng/compare/v1.1.3...v1.1.4
[v1.1.3]: https://github.com/eng618/eng/compare/v1.1.2...v1.1.3
[v1.1.2]: https://github.com/eng618/eng/compare/v1.1.1...v1.1.2
[v1.1.1]: https://github.com/eng618/eng/compare/v1.2.0...v1.1.1
[v1.2.0]: https://github.com/eng618/eng/compare/v1.1.0...v1.2.0
[v1.1.0]: https://github.com/eng618/eng/compare/v1.0.0...v1.1.0
[v1.0.0]: https://github.com/eng618/eng/compare/v0.33.0...v1.0.0
[v0.33.0]: https://github.com/eng618/eng/compare/v0.32.0...v0.33.0
[v0.32.0]: https://github.com/eng618/eng/compare/v0.31.2...v0.32.0
[v0.31.2]: https://github.com/eng618/eng/compare/v0.31.1...v0.31.2
[v0.31.1]: https://github.com/eng618/eng/compare/v0.31.0...v0.31.1
[v0.31.0]: https://github.com/eng618/eng/compare/v0.30.1...v0.31.0
[v0.30.1]: https://github.com/eng618/eng/compare/v0.30.0...v0.30.1
[v0.30.0]: https://github.com/eng618/eng/compare/v0.29.7...v0.30.0
[v0.29.7]: https://github.com/eng618/eng/compare/v0.29.6...v0.29.7
[v0.29.6]: https://github.com/eng618/eng/compare/v0.29.5...v0.29.6
[v0.29.5]: https://github.com/eng618/eng/compare/v0.29.4...v0.29.5
[v0.29.4]: https://github.com/eng618/eng/compare/v0.29.3...v0.29.4
[v0.29.3]: https://github.com/eng618/eng/compare/v0.29.2...v0.29.3
[v0.29.2]: https://github.com/eng618/eng/compare/v0.29.1...v0.29.2
[v0.29.1]: https://github.com/eng618/eng/compare/v0.29.0...v0.29.1
[v0.29.0]: https://github.com/eng618/eng/compare/v0.28.13...v0.29.0
[v0.28.13]: https://github.com/eng618/eng/compare/v0.28.12...v0.28.13
[v0.28.12]: https://github.com/eng618/eng/compare/v0.28.11...v0.28.12
[v0.28.11]: https://github.com/eng618/eng/compare/v0.28.10...v0.28.11
[v0.28.10]: https://github.com/eng618/eng/compare/v0.28.9...v0.28.10
[v0.28.9]: https://github.com/eng618/eng/compare/v0.28.8...v0.28.9
[v0.28.8]: https://github.com/eng618/eng/compare/v0.28.7...v0.28.8
[v0.28.7]: https://github.com/eng618/eng/compare/v0.28.6...v0.28.7
[v0.28.6]: https://github.com/eng618/eng/compare/v0.28.5...v0.28.6
[v0.28.5]: https://github.com/eng618/eng/compare/v0.28.4...v0.28.5
[v0.28.4]: https://github.com/eng618/eng/compare/v0.28.3...v0.28.4
[v0.28.3]: https://github.com/eng618/eng/compare/v0.28.2...v0.28.3
[v0.28.2]: https://github.com/eng618/eng/compare/v0.28.1...v0.28.2
[v0.28.1]: https://github.com/eng618/eng/compare/v0.28.0...v0.28.1
[v0.28.0]: https://github.com/eng618/eng/compare/v0.27.9...v0.28.0
[v0.27.9]: https://github.com/eng618/eng/compare/v0.27.8...v0.27.9
[v0.27.8]: https://github.com/eng618/eng/compare/v0.27.7...v0.27.8
[v0.27.7]: https://github.com/eng618/eng/compare/v0.27.6...v0.27.7
[v0.27.6]: https://github.com/eng618/eng/compare/v0.27.5...v0.27.6
[v0.27.5]: https://github.com/eng618/eng/compare/v0.27.4...v0.27.5
[v0.27.4]: https://github.com/eng618/eng/compare/v0.27.3...v0.27.4
[v0.27.3]: https://github.com/eng618/eng/compare/v0.27.2...v0.27.3
[v0.27.2]: https://github.com/eng618/eng/compare/v0.27.1...v0.27.2
[v0.27.1]: https://github.com/eng618/eng/compare/v0.27.0...v0.27.1
[v0.27.0]: https://github.com/eng618/eng/compare/v0.26.6...v0.27.0
[v0.26.6]: https://github.com/eng618/eng/compare/v0.26.5...v0.26.6
[v0.26.5]: https://github.com/eng618/eng/compare/v0.26.4...v0.26.5
[v0.26.4]: https://github.com/eng618/eng/compare/v0.26.3...v0.26.4
[v0.26.3]: https://github.com/eng618/eng/compare/v0.26.2...v0.26.3
[v0.26.2]: https://github.com/eng618/eng/compare/v0.26.1...v0.26.2
[v0.26.1]: https://github.com/eng618/eng/compare/v0.26.0...v0.26.1
[v0.26.0]: https://github.com/eng618/eng/compare/v0.25.16...v0.26.0
[v0.25.16]: https://github.com/eng618/eng/compare/v0.25.15...v0.25.16
[v0.25.15]: https://github.com/eng618/eng/compare/v0.25.14...v0.25.15
[v0.25.14]: https://github.com/eng618/eng/compare/v0.25.13...v0.25.14
[v0.25.13]: https://github.com/eng618/eng/compare/v0.25.12...v0.25.13
[v0.25.12]: https://github.com/eng618/eng/compare/v0.25.11...v0.25.12
[v0.25.11]: https://github.com/eng618/eng/compare/v0.25.10...v0.25.11
[v0.25.10]: https://github.com/eng618/eng/compare/v0.25.9...v0.25.10
[v0.25.9]: https://github.com/eng618/eng/compare/v0.25.8...v0.25.9
[v0.25.8]: https://github.com/eng618/eng/compare/v0.25.7...v0.25.8
[v0.25.7]: https://github.com/eng618/eng/compare/v0.25.6...v0.25.7
[v0.25.6]: https://github.com/eng618/eng/compare/v0.25.5...v0.25.6
[v0.25.5]: https://github.com/eng618/eng/compare/v0.25.4...v0.25.5
[v0.25.4]: https://github.com/eng618/eng/compare/v0.25.3...v0.25.4
[v0.25.3]: https://github.com/eng618/eng/compare/v0.25.2...v0.25.3
[v0.25.2]: https://github.com/eng618/eng/compare/v0.25.1...v0.25.2
[v0.25.1]: https://github.com/eng618/eng/compare/v0.25.0...v0.25.1
[v0.25.0]: https://github.com/eng618/eng/compare/v0.24.1...v0.25.0
[v0.24.1]: https://github.com/eng618/eng/compare/v0.24.0...v0.24.1
[v0.24.0]: https://github.com/eng618/eng/compare/v0.23.1...v0.24.0
[v0.23.1]: https://github.com/eng618/eng/compare/v0.23.0...v0.23.1
[v0.23.0]: https://github.com/eng618/eng/compare/v0.22.1...v0.23.0
[v0.22.1]: https://github.com/eng618/eng/compare/v0.22.0...v0.22.1
[v0.22.0]: https://github.com/eng618/eng/compare/v0.21.3...v0.22.0
[v0.21.3]: https://github.com/eng618/eng/compare/v0.21.2...v0.21.3
[v0.21.2]: https://github.com/eng618/eng/compare/v0.21.1...v0.21.2
[v0.21.1]: https://github.com/eng618/eng/compare/v0.21.0...v0.21.1
[v0.21.0]: https://github.com/eng618/eng/compare/v0.20.5...v0.21.0
[v0.20.5]: https://github.com/eng618/eng/compare/v0.20.4...v0.20.5
[v0.20.4]: https://github.com/eng618/eng/compare/v0.20.3...v0.20.4
[v0.20.3]: https://github.com/eng618/eng/compare/v0.20.2...v0.20.3
[v0.20.2]: https://github.com/eng618/eng/compare/v0.20.1...v0.20.2
[v0.20.1]: https://github.com/eng618/eng/compare/v0.20.0...v0.20.1
[v0.20.0]: https://github.com/eng618/eng/compare/v0.19.8...v0.20.0
[v0.19.8]: https://github.com/eng618/eng/compare/v0.19.7...v0.19.8
[v0.19.7]: https://github.com/eng618/eng/compare/v0.19.6...v0.19.7
[v0.19.6]: https://github.com/eng618/eng/compare/v0.19.5...v0.19.6
[v0.19.5]: https://github.com/eng618/eng/compare/v0.19.4...v0.19.5
[v0.19.4]: https://github.com/eng618/eng/compare/v0.19.3...v0.19.4
[v0.19.3]: https://github.com/eng618/eng/compare/v0.19.2...v0.19.3
[v0.19.2]: https://github.com/eng618/eng/compare/v0.19.1...v0.19.2
[v0.19.1]: https://github.com/eng618/eng/compare/v0.19.0...v0.19.1
[v0.19.0]: https://github.com/eng618/eng/compare/v0.18.4...v0.19.0
[v0.18.4]: https://github.com/eng618/eng/compare/v0.18.3...v0.18.4
[v0.18.3]: https://github.com/eng618/eng/compare/v0.18.2...v0.18.3
[v0.18.2]: https://github.com/eng618/eng/compare/v0.18.1...v0.18.2
[v0.18.1]: https://github.com/eng618/eng/compare/v0.18.0...v0.18.1
[v0.18.0]: https://github.com/eng618/eng/compare/v0.17.22...v0.18.0
[v0.17.22]: https://github.com/eng618/eng/compare/v0.17.21...v0.17.22
[v0.17.21]: https://github.com/eng618/eng/compare/v0.17.20...v0.17.21
[v0.17.20]: https://github.com/eng618/eng/compare/v0.17.19...v0.17.20
[v0.17.19]: https://github.com/eng618/eng/compare/v0.17.18...v0.17.19
[v0.17.18]: https://github.com/eng618/eng/compare/v0.17.17...v0.17.18
[v0.17.17]: https://github.com/eng618/eng/compare/v0.17.16...v0.17.17
[v0.17.16]: https://github.com/eng618/eng/compare/v0.17.15...v0.17.16
[v0.17.15]: https://github.com/eng618/eng/compare/v0.17.14...v0.17.15
[v0.17.14]: https://github.com/eng618/eng/compare/v0.17.13...v0.17.14
[v0.17.13]: https://github.com/eng618/eng/compare/v0.17.12...v0.17.13
[v0.17.12]: https://github.com/eng618/eng/compare/v0.17.11...v0.17.12
[v0.17.11]: https://github.com/eng618/eng/compare/v0.17.10...v0.17.11
[v0.17.10]: https://github.com/eng618/eng/compare/v0.17.9...v0.17.10
[v0.17.9]: https://github.com/eng618/eng/compare/v0.17.8...v0.17.9
[v0.17.8]: https://github.com/eng618/eng/compare/v0.17.7...v0.17.8
[v0.17.7]: https://github.com/eng618/eng/compare/v0.17.6...v0.17.7
[v0.17.6]: https://github.com/eng618/eng/compare/v0.17.5...v0.17.6
[v0.17.5]: https://github.com/eng618/eng/compare/v0.17.4...v0.17.5
[v0.17.4]: https://github.com/eng618/eng/compare/v0.17.3...v0.17.4
[v0.17.3]: https://github.com/eng618/eng/compare/v0.17.2...v0.17.3
[v0.17.2]: https://github.com/eng618/eng/compare/v0.17.1...v0.17.2
[v0.17.1]: https://github.com/eng618/eng/compare/v0.17.0...v0.17.1
[v0.17.0]: https://github.com/eng618/eng/compare/v0.16.15...v0.17.0
[v0.16.15]: https://github.com/eng618/eng/compare/v0.16.14...v0.16.15
[v0.16.14]: https://github.com/eng618/eng/compare/v0.16.13...v0.16.14
[v0.16.13]: https://github.com/eng618/eng/compare/v0.16.12...v0.16.13
[v0.16.12]: https://github.com/eng618/eng/compare/v0.16.11...v0.16.12
[v0.16.11]: https://github.com/eng618/eng/compare/v0.16.10...v0.16.11
[v0.16.10]: https://github.com/eng618/eng/compare/v0.16.9...v0.16.10
[v0.16.9]: https://github.com/eng618/eng/compare/v0.16.8...v0.16.9
[v0.16.8]: https://github.com/eng618/eng/compare/v0.16.7...v0.16.8
[v0.16.7]: https://github.com/eng618/eng/compare/v0.16.6...v0.16.7
[v0.16.6]: https://github.com/eng618/eng/compare/v0.16.5...v0.16.6
[v0.16.5]: https://github.com/eng618/eng/compare/v0.16.4...v0.16.5
[v0.16.4]: https://github.com/eng618/eng/compare/v0.16.3...v0.16.4
[v0.16.3]: https://github.com/eng618/eng/compare/v0.16.2...v0.16.3
[v0.16.2]: https://github.com/eng618/eng/compare/v0.16.1...v0.16.2
[v0.16.1]: https://github.com/eng618/eng/compare/v0.16.0...v0.16.1
[v0.16.0]: https://github.com/eng618/eng/compare/v0.15.13...v0.16.0
[v0.15.13]: https://github.com/eng618/eng/compare/v0.15.12...v0.15.13
[v0.15.12]: https://github.com/eng618/eng/compare/v0.15.11...v0.15.12
[v0.15.11]: https://github.com/eng618/eng/compare/v0.15.10...v0.15.11
[v0.15.10]: https://github.com/eng618/eng/compare/v0.15.9...v0.15.10
[v0.15.9]: https://github.com/eng618/eng/compare/v0.15.8...v0.15.9
[v0.15.8]: https://github.com/eng618/eng/compare/v0.15.7...v0.15.8
[v0.15.7]: https://github.com/eng618/eng/compare/v0.15.6...v0.15.7
[v0.15.6]: https://github.com/eng618/eng/compare/v0.15.5...v0.15.6
[v0.15.5]: https://github.com/eng618/eng/compare/v0.15.4...v0.15.5
[v0.15.4]: https://github.com/eng618/eng/compare/v0.15.3...v0.15.4
[v0.15.3]: https://github.com/eng618/eng/compare/v0.15.2...v0.15.3
[v0.15.2]: https://github.com/eng618/eng/compare/v0.15.1...v0.15.2
[v0.15.1]: https://github.com/eng618/eng/compare/v0.15.0...v0.15.1
[v0.15.0]: https://github.com/eng618/eng/compare/v0.14.13...v0.15.0
[v0.14.13]: https://github.com/eng618/eng/compare/v0.14.12...v0.14.13
[v0.14.12]: https://github.com/eng618/eng/compare/v0.14.11...v0.14.12
[v0.14.11]: https://github.com/eng618/eng/compare/v0.14.10...v0.14.11
[v0.14.10]: https://github.com/eng618/eng/compare/v0.14.9...v0.14.10
[v0.14.9]: https://github.com/eng618/eng/compare/v0.14.8...v0.14.9
[v0.14.8]: https://github.com/eng618/eng/compare/v0.14.7...v0.14.8
[v0.14.7]: https://github.com/eng618/eng/compare/v0.14.6...v0.14.7
[v0.14.6]: https://github.com/eng618/eng/compare/v0.14.5...v0.14.6
[v0.14.5]: https://github.com/eng618/eng/compare/v0.14.4...v0.14.5
[v0.14.4]: https://github.com/eng618/eng/compare/v0.14.3...v0.14.4
[v0.14.3]: https://github.com/eng618/eng/compare/v0.14.2...v0.14.3
[v0.14.2]: https://github.com/eng618/eng/compare/v0.14.1...v0.14.2
[v0.14.1]: https://github.com/eng618/eng/compare/v0.14.0...v0.14.1
[v0.14.0]: https://github.com/eng618/eng/compare/v0.13.0...v0.14.0
[v0.13.0]: https://github.com/eng618/eng/compare/v0.0.4...v0.13.0
[v0.0.4]: https://github.com/eng618/eng/compare/v0.0.3...v0.0.4
[v0.0.3]: https://github.com/eng618/eng/compare/v0.0.2...v0.0.3
[v0.0.2]: https://github.com/eng618/eng/compare/v0.0.1...v0.0.2
[v0.0.1]: https://github.com/eng618/eng/compare/v0.12.1...v0.0.1
[v0.12.1]: https://github.com/eng618/eng/compare/v0.12.0...v0.12.1
[v0.12.0]: https://github.com/eng618/eng/compare/v0.11.8...v0.12.0
[v0.11.8]: https://github.com/eng618/eng/compare/v0.11.7...v0.11.8
[v0.11.7]: https://github.com/eng618/eng/compare/v0.11.6...v0.11.7
[v0.11.6]: https://github.com/eng618/eng/compare/v0.11.5...v0.11.6
[v0.11.5]: https://github.com/eng618/eng/compare/v0.11.4...v0.11.5
[v0.11.4]: https://github.com/eng618/eng/compare/v0.11.3...v0.11.4
[v0.11.3]: https://github.com/eng618/eng/compare/v0.11.2...v0.11.3
[v0.11.2]: https://github.com/eng618/eng/compare/v0.11.1...v0.11.2
[v0.11.1]: https://github.com/eng618/eng/compare/v0.11.0...v0.11.1
[v0.11.0]: https://github.com/eng618/eng/compare/v0.10.0...v0.11.0
[v0.10.0]: https://github.com/eng618/eng/compare/v0.9.2...v0.10.0
[v0.9.2]: https://github.com/eng618/eng/compare/v0.9.1...v0.9.2
[v0.9.1]: https://github.com/eng618/eng/compare/v0.9.0...v0.9.1
[v0.9.0]: https://github.com/eng618/eng/compare/v0.8.1...v0.9.0
[v0.8.1]: https://github.com/eng618/eng/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/eng618/eng/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/eng618/eng/compare/v0.6.0...v0.7.0
[v0.6.0]: https://github.com/eng618/eng/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/eng618/eng/compare/v0.4.3...v0.5.0
[v0.4.3]: https://github.com/eng618/eng/compare/v0.4.2...v0.4.3
[v0.4.2]: https://github.com/eng618/eng/compare/v0.4.1...v0.4.2
[v0.4.1]: https://github.com/eng618/eng/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/eng618/eng/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/eng618/eng/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/eng618/eng/compare/v0.1.0...v0.2.0
