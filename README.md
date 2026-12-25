# hush-hush-cli

[![CI](https://github.com/alrayyes/hush-hush-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/alrayyes/hush-hush-cli/actions)
[![pkg.go.dev](https://pkg.go.dev/badge/github.com/alrayyes/hush-hush-cli.svg)](https://pkg.go.dev/github.com/alrayyes/hush-hush-cli)
[![licence](https://img.shields.io/badge/licence-GPL--3.0-blue)](LICENSE)

Client for the [hush-hush](https://github.com/alrayyes/hush-hush) secrets
object store — the writer's and every consumer's interface to it: inject a
secret, fetch and decrypt one, list what's stored, rotate a value, delete
an object.

## Requirements

- **Go**, the version in `go.mod` or newer, to build from source.
- **[age](https://github.com/FiloSottile/age)**, to generate the keypairs a
  writer and a consumer each need. Not a dependency of this CLI itself — it
  only ever handles already-sealed ciphertext, never a private key or
  plaintext value outside a single `inject`/`get` call.
- A running `hush-hush` server to talk to.

## Reports

Test and coverage reports from the latest green `main` build:

- [Test results (JUnit XML)](https://apis.ryankes.eu/hush-hush-cli/reports/tests/junit.xml)
- [Coverage (HTML)](https://apis.ryankes.eu/hush-hush-cli/reports/coverage/),
  built by `ReportGenerator`: a summary and a sortable table
- [Coverage (`Cobertura` XML)](https://apis.ryankes.eu/hush-hush-cli/reports/coverage/coverage.xml)

## Installation

See [INSTALL.md](INSTALL.md) - AUR, `.deb`/`.rpm`, Docker, Nix,
`go install`, or from source.

## Usage

A consumer needs an age keypair to receive a secret -
[`age-keygen`](https://github.com/FiloSottile/age) generates one:

```sh
age-keygen -o consumer.key
# Public key: age1...
```

Add `-pq` for a post-quantum hybrid keypair (`age-keygen -pq -o consumer.key`),
whose public key starts `age1pq1` and runs to about 1,960 characters.
Every recipient of one secret has to be the same kind, because age refuses
to seal one file to both a hybrid and an X25519 key, so a secret shared with
a hybrid consumer can't also be sealed to the owner's escrowed key
(`--keep-readable-copy`) while that stays X25519.

Inject a secret, sealed to one or more recipients (a write token comes from
`hush-hush token issue`, run against the server itself - see
[hush-hush's README](https://github.com/alrayyes/hush-hush#start-the-server)
for how, including inside a container):

```sh
export HUSH_HUSH_SERVER=http://localhost:8080
export HUSH_HUSH_TOKEN=9f8e7d6c...

echo -n "hunter2" | hush-hush-cli inject mattermost_deploy_webhook \
  --recipients age1... --used-by homelab/example-app \
  --description "prod deploy webhook"
```

`--recipients` is optional if every `--used-by` consumer is already
registered with a public key in the server's own consumer directory: omit
it and `inject` resolves each consumer's registered key from there instead,
failing clearly if one has none registered. Passing `--recipients`
explicitly always wins over that resolution:

```sh
hush-hush-cli inject mattermost_deploy_webhook --used-by homelab/example-app
```

Fetch and decrypt it - only whoever holds a matching private key can.
`--identity` takes the bare key, so pull it out of `age-keygen`'s comment
header first:

```sh
hush-hush-cli get mattermost_deploy_webhook --identity "$(tail -1 consumer.key)"
```

## Reference

Every command and setting has a page of its own:

- [Objects](docs/objects.md): `inject`, `get`, `list`, `edit`, `update`,
  `delete`, `used-by`, `identity`
- [Consumers](docs/consumers.md): `consumer add`, `list`, `update`, `delete`
- [Consumer tokens](docs/tokens.md): `token create`, `list`, `rotate`,
  `revoke`, `purge`
- [Audit log](docs/audit-log.md): `audit-log` and its filters
- [Server checks](docs/server-checks.md): `status` and `health`
- [Configuration](docs/configuration.md): flags, environment variables, the
  config file and `init`

## Go patch releases

A daily job opens a pull request when a Go patch release ships, moving
`go.mod` and the Go image pins. A new minor is moved by hand. The job needs the
`RELEASE_TOKEN` secret.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the toolchain, the hooks, and how
a change gets reviewed and released.

## Licence

[GPL-3.0](LICENSE).
