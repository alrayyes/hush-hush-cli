# Audit log

Query who touched what, and when.

[Back to the reference](../README.md#reference).

Query the audit trail - who touched an object, when, and how. Filters
combine with AND; `--since`/`--until` take RFC3339 timestamps:

```sh
hush-hush-cli audit-log --object mattermost_deploy_webhook --since 2026-09-01T00:00:00Z
hush-hush-cli audit-log --actor tok_abc123 --format json | jq '.[].action'
```

It needs a write token, like `list`: the log names who fetched what, and a
consumer read token is refused. `--actor` restricts to entries authenticated
by a specific verified actor (a token ID, or the admin account's own actor
ID); `--caller` restricts to entries recorded with a given self-presented
`--caller` value instead, which - unlike `--actor` - is never verified.
`--limit N` caps how many entries print, regardless of how many pages it takes
to fetch them; with no `--limit`, every matching entry prints. There is no
`--follow` - this is a bounded query, run it again to see what's new.

Entries print oldest first. `--order desc` reverses that, and `--sort object_id`,
`action` or `actor` groups by that column instead. Both apply to the whole log,
not just the page fetched:

```sh
hush-hush-cli audit-log --object mattermost_deploy_webhook --order desc --limit 3
hush-hush-cli audit-log --sort actor
```

Both need hush-hush v3.41.0 or later. An older server ignores `--sort`, and a
query that has to page stops with an error.

`--action` keeps entries with that action and `--not-action` drops them. Repeat
either flag, or comma-separate values, to name several. `--not-action read` is
everything except reads, and it also covers any action a later server adds,
which listing the others in `--action` would not. With both, an entry must match
`--action` and not match `--not-action`, so naming one action in both prints
nothing rather than failing. The server rejects an action it doesn't know, and
more than 20 values for either flag:

```sh
hush-hush-cli audit-log --not-action read
hush-hush-cli audit-log --action create --action delete --object mattermost_deploy_webhook
```

Both need hush-hush v5.16.0 or later. An older server ignores them and prints
every entry.

`audit-log filters` lists the actors, callers and object IDs the log holds, so
you can filter by a value that exists. An actor's `VALUE` is what `--actor`
takes. `--format json` prints the same three lists as one object:

```sh
hush-hush-cli audit-log filters
hush-hush-cli audit-log filters --format json | jq -r '.object_ids[]'
```
