# Objects

Inject, fetch, list, edit, rotate and delete secrets.

[Back to the reference](../README.md#reference).

List what's stored - each object's `slug`, `used_by`, and `description`,
never the value itself, which is why this needs a token the same as
`inject`/`update`/`delete` do, unlike `get`:

```sh
hush-hush-cli list
hush-hush-cli list --json | jq '.[].slug'
hush-hush-cli list --used-by homelab/example-app
hush-hush-cli list --slug db_password
```

`list --slug` keeps only the variants of that exact name. It combines with the
other filters, and holds against any server version.

Label secrets with `--tag` on `inject` (repeatable or comma-separated; 1 to 32
characters from `a-z 0-9 . _ / -`, at most 10, lower-cased by the server).
`list` shows them in a TAGS column, and when each secret was created and
last updated in CREATED and UPDATED (`--json` adds who did it, as
`created_by` and `updated_by`, and each entry's `id`, the UUID that tells
apart objects sharing a name). `list --tag prod` keeps only objects carrying
that tag; repeat the flag or comma-separate and an object must carry every
one. It combines with `--used-by`. `update --tag` replaces a secret's tags,
`update --clear-tags` removes them all, and `update` with neither leaves
them alone:

```sh
hush-hush-cli inject db_password --used-by homelab/example-app --tag prod,db
hush-hush-cli update db_password --tag staging
hush-hush-cli update db_password --clear-tags
```

`edit` changes a secret's description, tags or name without touching its
value, so fixing a typo or reorganizing needs no plaintext and no re-inject.
It reads nothing from stdin, and needs at least one of `--description`,
`--tag`, `--clear-tags` or `--slug` (without one it exits non-zero with a
usage message). Fields you leave out stay as they are; `--description ""`
clears the description. `--slug` renames every variant of the name, and the
server refuses a name that already exists. Needs hush-hush v3.10.0 or later.

```sh
hush-hush-cli edit db_password --description "primary database, rotated quarterly"
hush-hush-cli edit db_password --tag prod,db
hush-hush-cli edit db_password --slug primary_db_password
```

For a name with several variants, pick one with `--id` or `--consumer`, as in
`update` (a rename still moves all of them).

Check what a single object is recorded as being used by - no credential
required, unlike `list`, since this only ever discloses what a caller
already knows the slug of:

```sh
hush-hush-cli used-by mattermost_deploy_webhook
hush-hush-cli used-by mattermost_deploy_webhook --json
```

A name can hold a different value per consumer. Each of those variants has
its own `id`, shown by `list --json`, and a name with several is refused
until you say which: `get`, `update`, `delete` and `used-by` all take
`--id <uuid>` for it, or `--consumer <name>` to pick the variant that name
uses. The two can't be combined. A UUID or consumer that matches none of the
name's variants is "not found":

```sh
hush-hush-cli list --json | jq '.[] | select(.slug == "RELEASE_TOKEN") | .id'
hush-hush-cli update RELEASE_TOKEN --id 2f0c1c8e-5b1e-4a52-9a53-3d5f0d6a7b11
hush-hush-cli update RELEASE_TOKEN --consumer homelab/vps-docker
```

Read the owner's escrowed public key, the recipient to add when you want the
owner able to open a secret too. It needs a write token:

```sh
hush-hush-cli identity
hush-hush-cli identity --json
```

Rotate the value, then remove the object once nothing needs it any more:

```sh
echo -n "new-value" | hush-hush-cli update mattermost_deploy_webhook \
  --recipients age1...
hush-hush-cli delete mattermost_deploy_webhook
```

`inject` and `update` both read the new plaintext from stdin rather than a
flag or argument, so it never ends up in shell history or a process
listing.

`update --used-by a,b` replaces a secret's consumers and seals the new value
to their registered public keys, the way `inject` does, unless `--recipients`
is given. `update --clear-used-by` removes every consumer (and needs
`--recipients`), and `update` with neither leaves them alone:

```sh
echo -n "new-value" | hush-hush-cli update mattermost_deploy_webhook \
  --used-by homelab/vps-docker
```

`inject --keep-readable-copy` and `update --keep-readable-copy` also seal the
value to your own escrowed identity key, so you can decrypt what you wrote.
The server never adds it for you, and the flag fails, without writing
anything, if you have no escrowed key yet. It needs hush-hush v2.54.0 or
later.
