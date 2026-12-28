# Changelog

## [1.31.4](https://github.com/alrayyes/hush-hush-cli/compare/v1.31.3...v1.31.4) (2026-12-28)


### Bug Fixes

* **nix:** update flake.lock ([#509](https://github.com/alrayyes/hush-hush-cli/issues/509)) ([370dba0](https://github.com/alrayyes/hush-hush-cli/commit/370dba03f25e29829e48b99ab2c960194c2cdd43))

## [1.31.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.31.2...v1.31.3) (2026-12-25)


### Bug Fixes

* **deps:** build with go 1.27.5 ([#499](https://github.com/alrayyes/hush-hush-cli/issues/499)) ([f05f0c4](https://github.com/alrayyes/hush-hush-cli/commit/f05f0c403bf41ce7030a94b0bf225fb004f34dac))

## [1.31.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.31.1...v1.31.2) (2026-12-21)


### Bug Fixes

* **nix:** update flake.lock ([#489](https://github.com/alrayyes/hush-hush-cli/issues/489)) ([bf7518a](https://github.com/alrayyes/hush-hush-cli/commit/bf7518a5460d078440d8fb6d59cc6f0358aba5a7))

## [1.31.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.31.0...v1.31.1) (2026-12-21)


### Bug Fixes

* **deps:** bump the go-dependencies group with 3 updates ([#485](https://github.com/alrayyes/hush-hush-cli/issues/485)) ([8b0d61d](https://github.com/alrayyes/hush-hush-cli/commit/8b0d61d88431998eced65a7908a2da08f2bbd166))

## [1.31.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.30.0...v1.31.0) (2026-12-16)


### Features

* **audit-log:** add --action and --not-action filters ([#471](https://github.com/alrayyes/hush-hush-cli/issues/471)) ([461a150](https://github.com/alrayyes/hush-hush-cli/commit/461a1500ee2a4bea31e71b6f81665ce808d761e2)), closes [#470](https://github.com/alrayyes/hush-hush-cli/issues/470)

## [1.30.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.29.3...v1.30.0) (2026-12-16)


### Features

* **health:** add --ready for the readiness endpoint ([#465](https://github.com/alrayyes/hush-hush-cli/issues/465)) ([8882d68](https://github.com/alrayyes/hush-hush-cli/commit/8882d683bd0e72fd3ce068197441db0b387edef8))

## [1.29.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.29.2...v1.29.3) (2026-12-15)


### Bug Fixes

* **nix:** update flake.lock ([#457](https://github.com/alrayyes/hush-hush-cli/issues/457)) ([e9d2ca6](https://github.com/alrayyes/hush-hush-cli/commit/e9d2ca6ea9c6ceba5c7ffa077063b98d4dbf5cd7))

## [1.29.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.29.1...v1.29.2) (2026-12-14)


### Bug Fixes

* **deps:** bump golang to 1.27.5-bookworm in both pins ([#450](https://github.com/alrayyes/hush-hush-cli/issues/450)) ([7ee09fa](https://github.com/alrayyes/hush-hush-cli/commit/7ee09fa2f6930fd40cdd7b36f13337c714fc3c7e))

## [1.29.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.29.0...v1.29.1) (2026-12-14)


### Bug Fixes

* **deps:** bump golang.org/x/term from 0.48.0 to 0.49.0 in the go-dependencies group ([#444](https://github.com/alrayyes/hush-hush-cli/issues/444)) ([579456e](https://github.com/alrayyes/hush-hush-cli/commit/579456ed7c21410e293d69da21108728f05578aa))

## [1.29.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.28.0...v1.29.0) (2026-12-13)


### Features

* **list:** filter by exact name with --slug ([#441](https://github.com/alrayyes/hush-hush-cli/issues/441)) ([045cb2e](https://github.com/alrayyes/hush-hush-cli/commit/045cb2e2e35109d99df9b19b8fbb5dc9a5c258b1))

## [1.28.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.27.0...v1.28.0) (2026-12-12)


### Features

* **audit-log:** list the filterable values ([#433](https://github.com/alrayyes/hush-hush-cli/issues/433)) ([e06eeba](https://github.com/alrayyes/hush-hush-cli/commit/e06eeba4b6e856b59061a1bc61af91a4b6f205c4))

## [1.27.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.26.0...v1.27.0) (2026-12-12)


### Features

* **audit-log:** sort and reverse the log ([#432](https://github.com/alrayyes/hush-hush-cli/issues/432)) ([31fcda2](https://github.com/alrayyes/hush-hush-cli/commit/31fcda2358fff3b31562f80969329cf2dbbcc24a))

## [1.26.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.25.2...v1.26.0) (2026-12-12)


### Features

* add an identity command ([#430](https://github.com/alrayyes/hush-hush-cli/issues/430)) ([6f02c00](https://github.com/alrayyes/hush-hush-cli/commit/6f02c0049234a5a8aed117fd059012d8834250a8))
* say a token is needed before reading the audit log ([#428](https://github.com/alrayyes/hush-hush-cli/issues/428)) ([46d8889](https://github.com/alrayyes/hush-hush-cli/commit/46d88892e8f2f8d572bb84ee41496668b481ce78))


### Bug Fixes

* **deps:** bump github.com/klauspost/compress from 1.18.7 to 1.20.2 ([#424](https://github.com/alrayyes/hush-hush-cli/issues/424)) ([c20b83a](https://github.com/alrayyes/hush-hush-cli/commit/c20b83ad740a6b3b960ae48c24e6f6ed4cba03d3))
* **deps:** move to hush-hush-go v5 ([#426](https://github.com/alrayyes/hush-hush-cli/issues/426)) ([a0fd675](https://github.com/alrayyes/hush-hush-cli/commit/a0fd6752dd2b0fc07ed3b7abf0c2f90234d0e2a7))
* **nix:** install every man page ([#419](https://github.com/alrayyes/hush-hush-cli/issues/419)) ([5cc30a0](https://github.com/alrayyes/hush-hush-cli/commit/5cc30a0511fcaa3babf7b3bc63de06008785304e))

## [1.25.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.25.1...v1.25.2) (2026-12-07)


### Bug Fixes

* **nix:** update flake.lock ([#398](https://github.com/alrayyes/hush-hush-cli/issues/398)) ([a35a240](https://github.com/alrayyes/hush-hush-cli/commit/a35a24080c5d77be9a40c44119deaf124ff6743b))

## [1.25.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.25.0...v1.25.1) (2026-12-07)


### Bug Fixes

* **deps:** bump github.com/alrayyes/hush-hush-go/v4 from 4.7.10 to 4.7.15 in the go-dependencies group ([#393](https://github.com/alrayyes/hush-hush-cli/issues/393)) ([f546070](https://github.com/alrayyes/hush-hush-cli/commit/f546070bce084730dea7da3354e6853a2f129842))

## [1.25.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.17...v1.25.0) (2026-12-04)


### Features

* **seal:** seal to and unseal with post-quantum hybrid age keys ([#387](https://github.com/alrayyes/hush-hush-cli/issues/387)) ([fbba0e3](https://github.com/alrayyes/hush-hush-cli/commit/fbba0e3a298680b2626fb4fb0718c64309f237f9)), closes [#386](https://github.com/alrayyes/hush-hush-cli/issues/386)

## [1.24.17](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.16...v1.24.17) (2026-11-30)


### Bug Fixes

* **nix:** update flake.lock ([#353](https://github.com/alrayyes/hush-hush-cli/issues/353)) ([f80b8e0](https://github.com/alrayyes/hush-hush-cli/commit/f80b8e04f9d41b21c4434fa8dd031ba107a2a38d))

## [1.24.16](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.15...v1.24.16) (2026-11-30)


### Bug Fixes

* **deps:** bump golang from `4fa7c96` to `ce59b41` ([#350](https://github.com/alrayyes/hush-hush-cli/issues/350)) ([0ec6e18](https://github.com/alrayyes/hush-hush-cli/commit/0ec6e18d859e5f61b67c3b255f12c9543cf168ed))

## [1.24.15](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.14...v1.24.15) (2026-11-23)


### Bug Fixes

* **nix:** update flake.lock ([#345](https://github.com/alrayyes/hush-hush-cli/issues/345)) ([126180a](https://github.com/alrayyes/hush-hush-cli/commit/126180a32c59c1d32e5b94343bd9ccb9b6e9ec15))

## [1.24.14](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.13...v1.24.14) (2026-11-16)


### Bug Fixes

* **deps:** bump golang.org/x/term from 0.47.0 to 0.48.0 in the go-dependencies group across 1 directory ([#327](https://github.com/alrayyes/hush-hush-cli/issues/327)) ([e02d246](https://github.com/alrayyes/hush-hush-cli/commit/e02d2460a75b48e62d210c5b30577890d278b00b))

## [1.24.13](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.12...v1.24.13) (2026-11-16)


### Bug Fixes

* **deps:** bump go.opentelemetry.io/otel/trace from 1.44.0 to 1.47.0 ([544f9d2](https://github.com/alrayyes/hush-hush-cli/commit/544f9d2e2985642d0ef5ccda17d158d95259de9b))
* **deps:** bump go.opentelemetry.io/otel/trace from 1.44.0 to 1.47.0 ([cf0d64a](https://github.com/alrayyes/hush-hush-cli/commit/cf0d64a7a2489436b68e58fcf2b587d4d80fcd66))
* **nix:** update vendorHash ([2f2ff78](https://github.com/alrayyes/hush-hush-cli/commit/2f2ff786b0cb1027caf7c2696d27b4e298c08ca1))

## [1.24.12](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.11...v1.24.12) (2026-11-16)


### Bug Fixes

* **nix:** update flake.lock ([#332](https://github.com/alrayyes/hush-hush-cli/issues/332)) ([5b14f2e](https://github.com/alrayyes/hush-hush-cli/commit/5b14f2ebed89cf69b5d8d4d69d28fa635c467aea))

## [1.24.11](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.10...v1.24.11) (2026-11-16)


### Bug Fixes

* **deps:** bump golang ([#329](https://github.com/alrayyes/hush-hush-cli/issues/329)) ([229e98a](https://github.com/alrayyes/hush-hush-cli/commit/229e98ac520fcd8b9d8b4eef9bcf91cc260c998e))

## [1.24.10](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.9...v1.24.10) (2026-11-09)


### Bug Fixes

* **nix:** update flake.lock ([#324](https://github.com/alrayyes/hush-hush-cli/issues/324)) ([d8393da](https://github.com/alrayyes/hush-hush-cli/commit/d8393dafd70b590e595acc97203ff691aa491443))

## [1.24.9](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.8...v1.24.9) (2026-11-09)


### Bug Fixes

* **deps:** bump github.com/testcontainers/testcontainers-go from 0.44.0 to 0.45.0 in the go-dependencies group across 1 directory ([#318](https://github.com/alrayyes/hush-hush-cli/issues/318)) ([e1f7ba6](https://github.com/alrayyes/hush-hush-cli/commit/e1f7ba6d9505a0d77054dd384677a4c4d497fc9d))

## [1.24.8](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.7...v1.24.8) (2026-11-09)


### Bug Fixes

* **deps:** bump golang from `d9b6a1b` to `dc0963f` ([#319](https://github.com/alrayyes/hush-hush-cli/issues/319)) ([16e4252](https://github.com/alrayyes/hush-hush-cli/commit/16e42525fb9bdc5872a3cb5b58b21c75a2ae6464))

## [1.24.7](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.6...v1.24.7) (2026-11-02)


### Bug Fixes

* **nix:** update flake.lock ([#314](https://github.com/alrayyes/hush-hush-cli/issues/314)) ([762270d](https://github.com/alrayyes/hush-hush-cli/commit/762270df2fd47af1c6c77ab47a22e58eb5a66bfe))

## [1.24.6](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.5...v1.24.6) (2026-11-02)


### Bug Fixes

* **deps:** bump golang from `972b411` to `d9b6a1b` ([#311](https://github.com/alrayyes/hush-hush-cli/issues/311)) ([bc11e4f](https://github.com/alrayyes/hush-hush-cli/commit/bc11e4f0feeaefc42d0fbfac1a6312bc82e592b4))

## [1.24.5](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.4...v1.24.5) (2026-10-26)


### Bug Fixes

* **nix:** update flake.lock ([#308](https://github.com/alrayyes/hush-hush-cli/issues/308)) ([576df68](https://github.com/alrayyes/hush-hush-cli/commit/576df683e8767060d58702b18b64f57767cb76c3))

## [1.24.4](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.3...v1.24.4) (2026-10-26)


### Bug Fixes

* **deps:** bump golang ([#305](https://github.com/alrayyes/hush-hush-cli/issues/305)) ([73ef707](https://github.com/alrayyes/hush-hush-cli/commit/73ef707613da562c4850e4eb88eb19c4838a6adb))

## [1.24.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.2...v1.24.3) (2026-10-19)


### Bug Fixes

* **deps:** bump the go-dependencies group across 1 directory with 2 updates ([#294](https://github.com/alrayyes/hush-hush-cli/issues/294)) ([c25d94d](https://github.com/alrayyes/hush-hush-cli/commit/c25d94d84dc6876fb123725430549c4a33ce6a5f))

## [1.24.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.1...v1.24.2) (2026-10-19)


### Bug Fixes

* **nix:** update flake.lock ([#297](https://github.com/alrayyes/hush-hush-cli/issues/297)) ([fce3af2](https://github.com/alrayyes/hush-hush-cli/commit/fce3af2a9e773466db85189176048f6942807e55))

## [1.24.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.24.0...v1.24.1) (2026-10-16)


### Bug Fixes

* **deps:** bump go to 1.27.2 ([#289](https://github.com/alrayyes/hush-hush-cli/issues/289)) ([16ddf39](https://github.com/alrayyes/hush-hush-cli/commit/16ddf397879e902833de2b268ca5a2150a53689b))

## [1.24.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.23.2...v1.24.0) (2026-10-14)


### Features

* **cmd:** add edit to change a secret's description, tags or name ([83025d2](https://github.com/alrayyes/hush-hush-cli/commit/83025d2dbc6b3ba4d1bf1c7b12fe2d7431d2de15)), closes [#277](https://github.com/alrayyes/hush-hush-cli/issues/277)

## [1.23.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.23.1...v1.23.2) (2026-10-13)


### Bug Fixes

* **testserver:** accept mixed-case object names, bump hush-hush-go to v4.6.2 ([#274](https://github.com/alrayyes/hush-hush-cli/issues/274)) ([22ff26c](https://github.com/alrayyes/hush-hush-cli/commit/22ff26c746ee7cd2c7cdf033be028f13ec2d9c9a))

## [1.23.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.23.0...v1.23.1) (2026-10-12)


### Bug Fixes

* **deps:** bump golang ([c7a5ca4](https://github.com/alrayyes/hush-hush-cli/commit/c7a5ca485793dbc0ecfb7738e1ffab640d4815b3))
* **deps:** bump golang from 1.27.1-bookworm to 1.27.2-bookworm in the docker-images group across 1 directory ([b79a197](https://github.com/alrayyes/hush-hush-cli/commit/b79a1974e077db2eaba22f064f4bcff7d12936b4))
* **nix:** update flake.lock ([#268](https://github.com/alrayyes/hush-hush-cli/issues/268)) ([47f86cd](https://github.com/alrayyes/hush-hush-cli/commit/47f86cd3e95de033440e8a80066e691162645c37))

## [1.23.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.22.1...v1.23.0) (2026-10-11)


### Features

* add --consumer to get, update, delete and used-by ([17e59b1](https://github.com/alrayyes/hush-hush-cli/commit/17e59b1dbe4a1fdb867fb17c09537c3596c51c09))
* add --consumer to get, update, delete and used-by ([9e12d25](https://github.com/alrayyes/hush-hush-cli/commit/9e12d250d607c227ce93100a852c829e9bffdf22)), closes [#262](https://github.com/alrayyes/hush-hush-cli/issues/262)


### Bug Fixes

* **nix:** update vendorHash for hush-hush-go v4.6.0 ([a3e062b](https://github.com/alrayyes/hush-hush-cli/commit/a3e062bcc6821ddd564d40d4c5853452d7990841)), closes [#262](https://github.com/alrayyes/hush-hush-cli/issues/262)

## [1.22.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.22.0...v1.22.1) (2026-10-11)


### Bug Fixes

* **client:** show the server's message on a 409 ([92e1cb3](https://github.com/alrayyes/hush-hush-cli/commit/92e1cb33bcfbed9de584765e83d85c388ce3f033))
* **client:** show the server's message on a 409 ([1f09c01](https://github.com/alrayyes/hush-hush-cli/commit/1f09c014a7e9c8c4d3a0a84f9db14fa0c8ec1786)), closes [#258](https://github.com/alrayyes/hush-hush-cli/issues/258)

## [1.22.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.21.0...v1.22.0) (2026-10-11)


### Features

* add --id to get, update, delete and used-by ([0b3fd42](https://github.com/alrayyes/hush-hush-cli/commit/0b3fd42cec1a2a7407442d3dfb65f757b393fd04))
* add --id to get, update, delete and used-by ([c2df0a6](https://github.com/alrayyes/hush-hush-cli/commit/c2df0a624e99551a9b9fc8fbb74e6fbf3d9975cd)), closes [#254](https://github.com/alrayyes/hush-hush-cli/issues/254)


### Bug Fixes

* **nix:** update vendorHash for hush-hush-go v4.5.0 ([78ad157](https://github.com/alrayyes/hush-hush-cli/commit/78ad1576b83c12f75d9c14416d0af2e35b227bfd)), closes [#254](https://github.com/alrayyes/hush-hush-cli/issues/254)

## [1.21.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.20.0...v1.21.0) (2026-10-11)


### Features

* **list:** show each object's id in list --json ([ab0034d](https://github.com/alrayyes/hush-hush-cli/commit/ab0034ddc81ad5f468b9dfb26e93d28d4bd32d74)), closes [#250](https://github.com/alrayyes/hush-hush-cli/issues/250)
* **list:** show variant ids and name the several-variants conflict ([5fac20f](https://github.com/alrayyes/hush-hush-cli/commit/5fac20fc03cd2cae398c588b620774ccf0e8a207))


### Bug Fixes

* **client:** say a name has several variants instead of "already exists" ([a77c08a](https://github.com/alrayyes/hush-hush-cli/commit/a77c08ab91870157c9fad6cce12490acf8181449)), closes [#250](https://github.com/alrayyes/hush-hush-cli/issues/250)

## [1.20.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.19.3...v1.20.0) (2026-10-10)


### Features

* **health:** add a health command for the server's liveness endpoint ([#247](https://github.com/alrayyes/hush-hush-cli/issues/247)) ([c48d8cd](https://github.com/alrayyes/hush-hush-cli/commit/c48d8cd1afd9dcf9345c48538c0fc036accb459f))

## [1.19.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.19.2...v1.19.3) (2026-10-09)


### Bug Fixes

* **nix:** update vendorHash for the gocover-cobertura tool ([8760235](https://github.com/alrayyes/hush-hush-cli/commit/8760235102ca16ddf04dd36555c643abbc7abce8))

## [1.19.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.19.1...v1.19.2) (2026-10-06)


### Bug Fixes

* **deps:** override katex and smol-toml to patched versions ([4de5e79](https://github.com/alrayyes/hush-hush-cli/commit/4de5e798678a50463fd83e4b70ed53be9872ef8b))
* **deps:** override katex and smol-toml to patched versions ([07ce5ae](https://github.com/alrayyes/hush-hush-cli/commit/07ce5ae91dd708c916b76163d77a32cfff8790b6)), closes [#233](https://github.com/alrayyes/hush-hush-cli/issues/233)

## [1.19.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.19.0...v1.19.1) (2026-10-05)


### Bug Fixes

* **deps:** bump hush-hush-go to v4.4.0 ([1f00388](https://github.com/alrayyes/hush-hush-cli/commit/1f00388f39b65b4ff6188ce9a86dc326c3155f8a))
* **deps:** bump hush-hush-go to v4.4.0 ([bd8d153](https://github.com/alrayyes/hush-hush-cli/commit/bd8d153dc7b250d47df3e77fa4b2be49ea4229c3))
* **nix:** update vendorHash for hush-hush-go v4.4.0 ([07b8d49](https://github.com/alrayyes/hush-hush-cli/commit/07b8d49a4e81528960b1a8d8c4a2745fb0ec6520))

## [1.19.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.18.1...v1.19.0) (2026-10-05)


### Features

* cancel in-flight requests on Ctrl-C ([#219](https://github.com/alrayyes/hush-hush-cli/issues/219)) ([bdff767](https://github.com/alrayyes/hush-hush-cli/commit/bdff7676cde6de3c75ef04a59dc00274de84e6f2))


### Bug Fixes

* **nix:** update flake.lock ([#223](https://github.com/alrayyes/hush-hush-cli/issues/223)) ([e6f323f](https://github.com/alrayyes/hush-hush-cli/commit/e6f323f89b8f1c1036909b4f280ed4255c976a49))

## [1.18.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.18.0...v1.18.1) (2026-10-03)


### Bug Fixes

* **deps:** bump golang ([#208](https://github.com/alrayyes/hush-hush-cli/issues/208)) ([65dcc97](https://github.com/alrayyes/hush-hush-cli/commit/65dcc97f365e705793f94f2d7ad0d786806eba03))
* **packaging:** ship every man page in the archives and packages ([#204](https://github.com/alrayyes/hush-hush-cli/issues/204)) ([a26cddf](https://github.com/alrayyes/hush-hush-cli/commit/a26cddfe1790afdf059119ca7d8689c77d52b019)), closes [#191](https://github.com/alrayyes/hush-hush-cli/issues/191)

## [1.18.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.17.0...v1.18.0) (2026-10-03)


### Features

* **cli:** add list --tag filter ([e59cb3e](https://github.com/alrayyes/hush-hush-cli/commit/e59cb3e1004c75c7c552b09409726491a465675b))

## [1.17.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.16.0...v1.17.0) (2026-10-03)


### Features

* **cli:** add --keep-readable-copy to inject and update ([94078e1](https://github.com/alrayyes/hush-hush-cli/commit/94078e1a6c976a71dc460b33a498daf31fbf733a))
* **cli:** add --keep-readable-copy to inject and update ([dac5e88](https://github.com/alrayyes/hush-hush-cli/commit/dac5e882103dc6a30ae5ae681d6d3faee43b2602)), closes [#177](https://github.com/alrayyes/hush-hush-cli/issues/177)


### Bug Fixes

* **deps:** bump hush-hush-go to v4.3.0 ([1a0c659](https://github.com/alrayyes/hush-hush-cli/commit/1a0c6597c2922e762d635efdf00e7ddb837af7d1))

## [1.16.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.15.0...v1.16.0) (2026-10-03)


### Features

* **cli:** add update --used-by and --clear-used-by ([ec8af15](https://github.com/alrayyes/hush-hush-cli/commit/ec8af153cce1b147a83c0f28f5b006be1ff18c7a))

## [1.15.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.14.1...v1.15.0) (2026-10-03)


### Features

* **cli:** show created and updated times in list ([0b0d955](https://github.com/alrayyes/hush-hush-cli/commit/0b0d955e0addbdd029b557a5f96cf1f87447fe55))
* **cli:** show created and updated times in list ([12768a8](https://github.com/alrayyes/hush-hush-cli/commit/12768a866543dd1ea979a5f52aeaf311c9ec5dcd)), closes [#164](https://github.com/alrayyes/hush-hush-cli/issues/164)
* **cli:** show token status in token list ([c4a1ad4](https://github.com/alrayyes/hush-hush-cli/commit/c4a1ad4c5d8238662b0ecfe5e61e8c3251b6f95d)), closes [#165](https://github.com/alrayyes/hush-hush-cli/issues/165)


### Bug Fixes

* **deps:** bump hush-hush-go to v4.2.5 ([3963681](https://github.com/alrayyes/hush-hush-cli/commit/396368108a62163a454b13b330f8ded4b05b08ab))

## [1.14.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.14.0...v1.14.1) (2026-10-03)


### Bug Fixes

* **ci:** ignore unpatched braces advisory in bun audit ([6f5ba47](https://github.com/alrayyes/hush-hush-cli/commit/6f5ba47a7d971133bc09db1f6d18da1d563b75fa))
* **ci:** ignore unpatched braces advisory in bun audit ([a80bb56](https://github.com/alrayyes/hush-hush-cli/commit/a80bb568dd4e55cce464438d3a5602ff7ddcf9d7)), closes [#166](https://github.com/alrayyes/hush-hush-cli/issues/166)

## [1.14.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.13.0...v1.14.0) (2026-10-02)


### Features

* **cli:** support object tags on inject, update and list ([ffd9850](https://github.com/alrayyes/hush-hush-cli/commit/ffd985040b263885e4d1165d3e570b8d35e9beaa))
* **cli:** support object tags on inject, update and list ([961feda](https://github.com/alrayyes/hush-hush-cli/commit/961fedac3b5e4174c3880341d2c961835bd2fd37)), closes [#159](https://github.com/alrayyes/hush-hush-cli/issues/159)


### Bug Fixes

* **deps:** bump hush-hush-go to v4.2.3 ([76c3a6f](https://github.com/alrayyes/hush-hush-cli/commit/76c3a6fcec2bb5450f980f60cf1e7b39990f9219))

## [1.13.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.12.1...v1.13.0) (2026-10-02)


### Features

* **cli:** add consumer list/add/update/delete ([35c4c78](https://github.com/alrayyes/hush-hush-cli/commit/35c4c78627ce1c35f9b8e6251fe03e742be39e9f))
* **cli:** add list --used-by filter ([e936e55](https://github.com/alrayyes/hush-hush-cli/commit/e936e5523397e3b264790a542d00b11f77a5b5ae))
* **cli:** add list --used-by filter ([ec76ba6](https://github.com/alrayyes/hush-hush-cli/commit/ec76ba6af06d506522104b29f82705f79c4674b8)), closes [#156](https://github.com/alrayyes/hush-hush-cli/issues/156)

## [1.12.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.12.0...v1.12.1) (2026-10-02)


### Bug Fixes

* **deps:** bump fast-uri to 3.1.8 for GHSA-hrr3-gc8f-f4qj ([1f5c07d](https://github.com/alrayyes/hush-hush-cli/commit/1f5c07d2f1345a7a2fc4b0b73e3cff40105d41f8))
* **deps:** bump fast-uri to 3.1.8 for GHSA-hrr3-gc8f-f4qj ([51a8ade](https://github.com/alrayyes/hush-hush-cli/commit/51a8ade8ba218f666fe3ef6cc1bd5b118421f0f1)), closes [#148](https://github.com/alrayyes/hush-hush-cli/issues/148)

## [1.12.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.11.0...v1.12.0) (2026-09-28)


### Features

* **cli:** add consumer read token mint/list/rotate/revoke/purge ([b13726a](https://github.com/alrayyes/hush-hush-cli/commit/b13726ad030c494c908c5b4ed361df54f667b30c))
* **cli:** add consumer read token mint/list/rotate/revoke/purge ([9733cb4](https://github.com/alrayyes/hush-hush-cli/commit/9733cb47b3d6ebb7b320dde1ac09453195ff2ebf))


### Bug Fixes

* **nix:** update vendorHash after the hush-hush-go v4.2.0 bump ([a58b199](https://github.com/alrayyes/hush-hush-cli/commit/a58b199e7c6375c3fc3268d36efd4c2583fe328c))

## [1.11.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.10.2...v1.11.0) (2026-09-28)


### Features

* **cli:** add consumer read token support for get ([8e428e7](https://github.com/alrayyes/hush-hush-cli/commit/8e428e7b019123a4d8506d005a092212d10f6bff))
* **cli:** add consumer read token support for get ([ad56a59](https://github.com/alrayyes/hush-hush-cli/commit/ad56a596bba3b54bd0dca301b965969f4a5da139)), closes [#133](https://github.com/alrayyes/hush-hush-cli/issues/133)


### Bug Fixes

* **nix:** update vendorHash after the hush-hush-go v4.1.2 bump ([1d29628](https://github.com/alrayyes/hush-hush-cli/commit/1d2962826ac9d37b2fc615ee3264f369ae1d35a6))

## [1.10.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.10.1...v1.10.2) (2026-09-28)


### Bug Fixes

* **integration:** send a token on reads against the real server ([055354c](https://github.com/alrayyes/hush-hush-cli/commit/055354c3ad8d1997eca9cc3047776f58baf20108))
* **integration:** send a token on reads against the real server ([9a290ef](https://github.com/alrayyes/hush-hush-cli/commit/9a290ef91428f9d3c15721da8393ed3a3f743bba)), closes [#135](https://github.com/alrayyes/hush-hush-cli/issues/135)

## [1.10.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.10.0...v1.10.1) (2026-09-28)


### Bug Fixes

* **nix:** update flake.lock ([#130](https://github.com/alrayyes/hush-hush-cli/issues/130)) ([f1f0d73](https://github.com/alrayyes/hush-hush-cli/commit/f1f0d7321ce7134e83f52ab746034f25f395605d))

## [1.10.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.9.0...v1.10.0) (2026-09-27)


### Features

* **inject:** resolve --used-by consumers' registered public keys ([3cd87d7](https://github.com/alrayyes/hush-hush-cli/commit/3cd87d789ceb5ce8ca23047a75e35757f5dec9ef))
* **inject:** resolve --used-by consumers' registered public keys ([858db49](https://github.com/alrayyes/hush-hush-cli/commit/858db497c8d983b7563c0966e64e07da6e276fa4)), closes [#125](https://github.com/alrayyes/hush-hush-cli/issues/125)


### Bug Fixes

* **nix:** update vendorHash after the hush-hush-go v4 bump ([1669566](https://github.com/alrayyes/hush-hush-cli/commit/1669566810bf80bfe3763e9acc4a73b265194776))

## [1.9.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.8.1...v1.9.0) (2026-09-25)


### Features

* **used-by:** add a used-by command wrapping GET /objects/{id}/used-by ([#120](https://github.com/alrayyes/hush-hush-cli/issues/120)) ([e5c87ee](https://github.com/alrayyes/hush-hush-cli/commit/e5c87ee6bd81b4035c93377f4f510c849d5ca8f3))

## [1.8.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.8.0...v1.8.1) (2026-09-21)


### Bug Fixes

* **nix:** update flake.lock ([#116](https://github.com/alrayyes/hush-hush-cli/issues/116)) ([f6a4125](https://github.com/alrayyes/hush-hush-cli/commit/f6a41250881aebcba973dc2b97a5bc4ea6c7806f))

## [1.8.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.7.1...v1.8.0) (2026-09-20)


### Features

* **status:** add the status command ([#111](https://github.com/alrayyes/hush-hush-cli/issues/111)) ([ef92f34](https://github.com/alrayyes/hush-hush-cli/commit/ef92f3460e1284b4067c6035c8da4d742c569634))

## [1.7.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.7.0...v1.7.1) (2026-09-20)


### Bug Fixes

* **deps:** bump hush-hush-go to v2.1.0 ([#108](https://github.com/alrayyes/hush-hush-cli/issues/108)) ([3844417](https://github.com/alrayyes/hush-hush-cli/commit/3844417b0eb6254964bba85e5387a4067cfd96df))

## [1.7.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.6.0...v1.7.0) (2026-09-19)


### Features

* **audit-log:** add the audit-log command ([#103](https://github.com/alrayyes/hush-hush-cli/issues/103)) ([983fb77](https://github.com/alrayyes/hush-hush-cli/commit/983fb7770058283afcb68c5919ddfdf6e1d08184))

## [1.6.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.5.4...v1.6.0) (2026-09-18)


### Features

* add a list command to enumerate stored secrets ([#97](https://github.com/alrayyes/hush-hush-cli/issues/97)) ([5b97809](https://github.com/alrayyes/hush-hush-cli/commit/5b97809e110d8d321fe6619ea68f2205505d2616))

## [1.5.4](https://github.com/alrayyes/hush-hush-cli/compare/v1.5.3...v1.5.4) (2026-09-14)


### Bug Fixes

* **nix:** update flake.lock ([#90](https://github.com/alrayyes/hush-hush-cli/issues/90)) ([b46273a](https://github.com/alrayyes/hush-hush-cli/commit/b46273a9bbf0133be8296f8d08bc703c3a52544e))

## [1.5.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.5.2...v1.5.3) (2026-09-14)


### Bug Fixes

* **deps:** bump the go-dependencies group with 2 updates ([#86](https://github.com/alrayyes/hush-hush-cli/issues/86)) ([5251386](https://github.com/alrayyes/hush-hush-cli/commit/5251386f7be91ae200c61d523f9c5eda35ececce))

## [1.5.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.5.1...v1.5.2) (2026-09-12)


### Bug Fixes

* **packaging:** bump AUR PKGBUILD to v1.5.1 ([#79](https://github.com/alrayyes/hush-hush-cli/issues/79)) ([aa43908](https://github.com/alrayyes/hush-hush-cli/commit/aa43908ad0ed1d1c0acd21b695ac201d97acae7f))

## [1.5.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.5.0...v1.5.1) (2026-09-12)


### Bug Fixes

* **packaging:** stop AUR PKGBUILD from drifting off the latest release ([#77](https://github.com/alrayyes/hush-hush-cli/issues/77)) ([f47b7be](https://github.com/alrayyes/hush-hush-cli/commit/f47b7bebdb1eb2b502b68fa5b39f352c152ee11c))

## [1.5.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.7...v1.5.0) (2026-09-12)


### Features

* **cli:** prompt for connection config interactively during init ([#74](https://github.com/alrayyes/hush-hush-cli/issues/74)) ([c7853cf](https://github.com/alrayyes/hush-hush-cli/commit/c7853cf3b088bc5319d85c5648277e90c58e53df))

## [1.4.7](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.6...v1.4.7) (2026-09-11)


### Bug Fixes

* **deps:** bump moby/go-archive and x/crypto to patched versions ([#68](https://github.com/alrayyes/hush-hush-cli/issues/68)) ([4cf709a](https://github.com/alrayyes/hush-hush-cli/commit/4cf709a536dbb9ec4958edd4994dbea275269cd2)), closes [#67](https://github.com/alrayyes/hush-hush-cli/issues/67)

## [1.4.6](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.5...v1.4.6) (2026-09-11)


### Bug Fixes

* **deps:** re-downgrade bun.lock lockfileVersion and guard against drift ([#59](https://github.com/alrayyes/hush-hush-cli/issues/59)) ([6bc7581](https://github.com/alrayyes/hush-hush-cli/commit/6bc758191f5c340958631569ae3b9812b9c216e4))

## [1.4.5](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.4...v1.4.5) (2026-09-11)


### Bug Fixes

* **deps:** bump github.com/alrayyes/hush-hush-go ([#50](https://github.com/alrayyes/hush-hush-cli/issues/50)) ([3ea8053](https://github.com/alrayyes/hush-hush-cli/commit/3ea8053a94613885d85d9ff1e9c0153c6a57aaf1))

## [1.4.4](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.3...v1.4.4) (2026-09-10)


### Bug Fixes

* **nix:** update flake.lock ([#48](https://github.com/alrayyes/hush-hush-cli/issues/48)) ([715c4a9](https://github.com/alrayyes/hush-hush-cli/commit/715c4a972976c7f92383ef9822756d16e024edbf))

## [1.4.3](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.2...v1.4.3) (2026-09-10)


### Bug Fixes

* **ci:** use RELEASE_TOKEN for flake-lock-update PR creation ([#46](https://github.com/alrayyes/hush-hush-cli/issues/46)) ([c60551c](https://github.com/alrayyes/hush-hush-cli/commit/c60551c66885e9f90ce1bfb61c079b09381979db)), closes [#45](https://github.com/alrayyes/hush-hush-cli/issues/45)

## [1.4.2](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.1...v1.4.2) (2026-09-09)


### Bug Fixes

* **deps:** downgrade bun.lock to lockfileVersion 1 for Dependabot ([#40](https://github.com/alrayyes/hush-hush-cli/issues/40)) ([6eb289c](https://github.com/alrayyes/hush-hush-cli/commit/6eb289cf47a6cd5cb7081e9a94c30c795fe056eb))

## [1.4.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.4.0...v1.4.1) (2026-09-09)


### Bug Fixes

* **deps:** bump the go-dependencies group with 3 updates ([#36](https://github.com/alrayyes/hush-hush-cli/issues/36)) ([9638fb3](https://github.com/alrayyes/hush-hush-cli/commit/9638fb3a0d6299d0afdea16f0357b2b1c7c108c9))

## [1.4.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.3.1...v1.4.0) (2026-09-03)


### Features

* **nix:** add a flake.nix, CI verification, and flake.lock automation ([#31](https://github.com/alrayyes/hush-hush-cli/issues/31)) ([3419c39](https://github.com/alrayyes/hush-hush-cli/commit/3419c3964c293c2cbd11513766a6d3ff5b3be9fe))

## [1.3.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.3.0...v1.3.1) (2026-09-03)


### Bug Fixes

* **ci:** use RELEASE_TOKEN for Dependabot auto-merge ([#28](https://github.com/alrayyes/hush-hush-cli/issues/28)) ([7ee1c7e](https://github.com/alrayyes/hush-hush-cli/commit/7ee1c7eb2bed3f2287187bd052283c4b4bf2aab1))

## [1.3.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.2.1...v1.3.0) (2026-09-03)


### Features

* **docker:** add a Docker image for hush-hush-cli ([#26](https://github.com/alrayyes/hush-hush-cli/issues/26)) ([4b697a3](https://github.com/alrayyes/hush-hush-cli/commit/4b697a304eafe64e69b4881b33b3a965e115bb10))

## [1.2.1](https://github.com/alrayyes/hush-hush-cli/compare/v1.2.0...v1.2.1) (2026-09-03)


### Bug Fixes

* **packaging:** bump PKGBUILD to v1.2.0, the actual latest release ([#24](https://github.com/alrayyes/hush-hush-cli/issues/24)) ([b9915ac](https://github.com/alrayyes/hush-hush-cli/commit/b9915acc654be56c8ea6ab2ad2a6ff08b379b116))

## [1.2.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.1.0...v1.2.0) (2026-09-03)


### Features

* **packaging:** add an AUR package (PKGBUILD) for hush-hush-cli-bin ([#22](https://github.com/alrayyes/hush-hush-cli/issues/22)) ([e28bc85](https://github.com/alrayyes/hush-hush-cli/commit/e28bc853a123d61ce5fc0e861ac955d44dc5a333))


### Bug Fixes

* **hooks:** run every Go hook command through pinned Docker images ([#21](https://github.com/alrayyes/hush-hush-cli/issues/21)) ([3b949e2](https://github.com/alrayyes/hush-hush-cli/commit/3b949e299c118aaf108abcb80bf3deb5abac2b03))

## [1.1.0](https://github.com/alrayyes/hush-hush-cli/compare/v1.0.0...v1.1.0) (2026-09-03)


### Features

* **release:** restore man-page generation, matching hush-hush's own wiring ([#19](https://github.com/alrayyes/hush-hush-cli/issues/19)) ([005ca33](https://github.com/alrayyes/hush-hush-cli/commit/005ca33a15edc15a5ec464d538d4403ea46dcbbd))

## 1.0.0 (2026-09-03)


### Features

* migrate the CLI from hush-hush into this repo ([#12](https://github.com/alrayyes/hush-hush-cli/issues/12)) ([0e295fc](https://github.com/alrayyes/hush-hush-cli/commit/0e295fcbb296798b48b77e8fbc12a29d6aac2b15))


### Bug Fixes

* **ci:** use the direct golangci-lint container, not the action ([#11](https://github.com/alrayyes/hush-hush-cli/issues/11)) ([4f5248d](https://github.com/alrayyes/hush-hush-cli/commit/4f5248d0b7bc7f396967c0205eadd58e1040d7b7))
* **hooks:** move golangci-lint run to pre-push, add go mod tidy -diff ([#16](https://github.com/alrayyes/hush-hush-cli/issues/16)) ([25d0722](https://github.com/alrayyes/hush-hush-cli/commit/25d0722c98d9cb64ef32cf300cac8d0d784a1c8a))
