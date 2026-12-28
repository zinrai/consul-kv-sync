# consul-kv-sync

Compares the keys given as JSON on standard input with Consul KV, and writes the ones that differ. It leaves every other key alone.

## Usage

```bash
$ export CONSUL_HTTP_ADDR=http://consul.example.com:8500
$ consul-kv-sync < kv.json          # print the differences
$ consul-kv-sync -apply < kv.json   # make the changes
```

```
http://consul.example.com:8500: 2 change(s)
create "app/server/host": "0.0.0.0"
update "app/server/port": "9090" -> "8080"
```

Exit status:

- `0`: every key in the input has its value in Consul
- `1`: there are differences; with `-apply`, there still are after the writes
- `2`: an error occurred

## Input

One JSON object that maps each key to its value:

```json
{
  "app/server/host": "0.0.0.0",
  "app/server/port": "8080"
}
```

Values are strings, as they are in Consul KV. Anything else is an error. See `example.json` for a longer one.

## Behaviour

- **Only the keys in the input are read and written.** Consul KV is shared, so a key that is not in the input is neither reported nor deleted.
- A key that is taken out of the input stays in Consul as it is. Delete it by hand.
- Values are printed. Do not keep secrets in Consul KV, or in the input.
- A key that someone else writes during a run is not overwritten: the transaction fails.
- A key with flags is a difference, because the input cannot declare them. `-apply` sets them to 0.
- `-apply` prints the differences, makes the changes, then reads the keys again and prints what still differs.
- Changes are written in transactions of up to 128 keys. Consul rejects a transaction larger than its `txn_max_req_len`. A run that fails midway keeps the transactions made so far. Running it again writes the rest.
- Runs do not lock each other out. Start them one at a time, or an older input may be applied last.

## Requires

Consul 1.14 or later.

When ACLs are enabled, `CONSUL_HTTP_TOKEN` needs `key:read` on every key in the input, and `key:write` with `-apply`.

## License

This project is licensed under the [MIT License](./LICENSE).
