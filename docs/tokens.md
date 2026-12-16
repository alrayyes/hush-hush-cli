# Consumer tokens

Mint and manage read tokens for `get`.

[Back to the reference](../README.md#reference).

Mint a consumer read token, scoped to one consumer, for `get`'s
`--consumer-token`/`HUSH_HUSH_CONSUMER_TOKEN` - a write token is required,
the same as `inject`/`update`/`delete`, since issuing a credential that
grants read access is itself a write-path operation:

```sh
hush-hush-cli token create homelab/vps-docker --ttl 720h --description "ci reader"
hush-hush-cli token list
hush-hush-cli token rotate <id> --ttl 720h
hush-hush-cli token revoke <id>
hush-hush-cli token purge <id>
```

`create` and `rotate` print the raw value once - it's never recoverable
again afterwards, and `list` never includes it. `--ttl` is required on
both, a Go duration (`720h`, not `30d`). `revoke` invalidates a token
without deleting its record, so it still shows in `list`, whose
`STATUS` column says `active`, `expired` or `revoked`; `purge` removes
an already-revoked or already-expired token's record for good, and
refuses one that's still active.
