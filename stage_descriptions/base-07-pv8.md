In this stage, you'll add a check that rejects tool requests before the `initialize` handshake.

### Session State

So far, your server answers `tools/list` and `tools/call` at any time. In MCP's [lifecycle specification](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle), the handshake has three messages: the client's `initialize` request, your server's `initialize` result, and the client's `notifications/initialized` notification. Until your server answers `initialize`, the client doesn't know which protocol version the server speaks or what it supports.

The specification asks clients not to send requests other than `initialize` and `ping` before the server responds to `initialize`. It also asks servers not to send requests other than pings and logging until `notifications/initialized` arrives. To guard against a client that skips initialization, your server needs to track whether the session is initialized:

1. When it starts, the session isn't initialized.
2. Once your server answers `initialize` (or, if you prefer to wait for the full handshake, once `notifications/initialized` arrives after that), the session is initialized.

A `notifications/initialized` that arrives before `initialize` doesn't count. Your server ignores it, and the session stays uninitialized.

Until the session is initialized, your server returns a successful result only for `initialize` and `ping`. Every other request it knows gets an error response.

The specification doesn't name a code for this case. `-32600` (Invalid Request) is a good fit. For example:

```bash
# Request before the handshake
{"jsonrpc":"2.0","id":5,"method":"tools/list"}

# Response from your server
{"jsonrpc": "2.0", "id": 5, "error": {"code": -32600, "message": "The server isn't initialized yet"}}
```

A `ping` before the handshake still gets its empty result, because clients use it to check that the server is alive.

### Tests

The tester will write a few text files into a new folder. It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

Before the handshake, it will send a `tools/list` request, a `ping`, a request for a random unknown method, a notification like `notifications/mango`, and a `notifications/initialized`. It will then send two `tools/call` requests: for `read_text_file` with one file's name as `path`, and for `find_in_files` with a word from that file as `query`.

Next, it will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then send `tools/list`, and `tools/call` for `read_text_file`, again.

The tester will verify that:

- `tools/list` and both `tools/call` requests before the handshake each get an error response, with no `result`.
- Neither `tools/call` response contains the file's text.
- The `ping` before the handshake gets `"result": {}`.
- The unknown method gets an error response with `code` `-32601`.
- After the handshake, `tools/list` returns your two tools, and `tools/call` returns the file's text.

### Notes

- A request for a method your server doesn't know still gets `-32601` before initialization. Check that the method exists before checking the session.
- The tester sends no requests between `initialize` and `notifications/initialized`, so marking the session initialized on either `initialize` or `notifications/initialized` works here.
