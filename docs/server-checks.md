# Server checks

Ask whether a server has an admin account, is up, and can serve.

[Back to the reference](../README.md#reference).

Check whether the target server has an admin account bootstrapped yet -
useful for telling a server with no admin account yet apart from one
that's just unreachable. No credential is required, and a server with no
admin account is a normal, exit-0 result:

```sh
hush-hush-cli status
hush-hush-cli status --json | jq .bootstrapped
```

Check whether the target server is up, from its unauthenticated `/healthz`
endpoint. A server that is down is an error and a non-zero exit, so a deploy
script can wait on it. A server that sets an instance label also prints it:

```sh
hush-hush-cli health
hush-hush-cli health --json | jq .status
```

`/healthz` stays green while the process is up, even if its database is
unusable. Add `--ready` to ask `/readyz` instead, which also fails (non-zero
exit) while the database can't serve a request or the server is shutting
down. Wait on that one before sending traffic:

```sh
hush-hush-cli health --ready
```
