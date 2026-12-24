In this stage, you'll match each response to its request and reject methods your server doesn't know.

### Request IDs

So far, your server has answered one `ping` with `"id": 1`. Now it will answer many requests.

A client can send several requests without waiting for the answers. The `id` is how it tells the answers apart, as they can come back in any order. The client picks an `id` for each request, and the server copies it into the response, unchanged.

An `id` is either an integer or a string. For example:

```bash
# Requests from the client
{"jsonrpc": "2.0", "id": 7, "method": "ping"}
{"jsonrpc": "2.0", "id": "7", "method": "ping"}

# Responses from your server
{"jsonrpc": "2.0", "id": 7, "result": {}}
{"jsonrpc": "2.0", "id": "7", "result": {}}
```

Notice that `7` and `"7"` are different IDs. Your server must keep the `id`'s type, so a string stays a string.

### Error Responses

When a server can't carry out a request, it answers with an [error response](https://www.jsonrpc.org/specification#error_object). It has an `error` field in place of `result`, never both.

The `error` field is an object with two fields:

- `code`: an integer that says what went wrong. JSON-RPC defines the codes.
- `message`: a short description for humans.

The code `-32601` means "Method not found". It's the answer to a request whose `method` the server doesn't support. For example:

```bash
# Request from the client
{"jsonrpc": "2.0", "id": 8, "method": "foo/bar"}

# Response from your server
{"jsonrpc": "2.0", "id": 8, "error": {"code": -32601, "message": "Method not found: foo/bar"}}
```

An error response still carries the request's `id`. After sending it, your server keeps reading requests.

### Shutting Down

A client ends the session by closing your server's stdin. The [MCP lifecycle specification](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle) asks the server to exit then. When your server reaches the end of stdin, it should exit with code `0`.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will then send four `ping` requests at once, each on its own line. Their IDs are a random mix of strings and integers below 10,000, and one of them is `0`. Once it has the responses, it will close stdin.

Next, it will start your program again, and send three requests for random unknown methods, such as `cloud/pepper` or `mango`. Their IDs are `0`, another integer and a string that looks like a number. It will then send one more `ping`, and close stdin.

The tester will verify that:

- Each `ping` gets a response with an empty `result` and the same `id` as its request. The four responses can come in any order.
- Each unknown method gets an error response with `code` `-32601`, a `message` that isn't empty and the request's `id`.
- Your server still answers the `ping` that follows the errors.
- Your server exits with code `0` within 3 seconds of stdin closing, both times.

### Notes

- The `message` is for humans, so its wording is up to you. Clients act on the `code`.
- Some string IDs look like numbers, such as `"512"`. Copy them as strings.
- `0` is a valid `id`. Many languages treat it as false, so a check like `if id` skips it.
