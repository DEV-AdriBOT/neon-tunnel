# Neon Tunnel

Outbound connector for publishing a local HTTP service on the private `neon://` network without opening inbound ports.

## Enroll

Create a one-time enrollment token in `domains.neon`, then run:

```sh
neon-tunnel enroll \
  --token 'one-time-token' \
  --service default=http://127.0.0.1:3000
neon-tunnel run
```

Repeat `--service name=http://host:port` to expose several services through one agent. Associate a domain TUNNEL record with `tunnel-uuid/service-name`.

The client credential is written to the operating system's user configuration directory with owner-only permissions. Tokens and request bodies are never logged.

## License

Mozilla Public License 2.0.
