In this stage, you'll make your server refuse tool requests until the `initialize` handshake is done.

### Session State

So far, your server answers `tools/list` and `tools/call` at any time. But a client is only meant to use a server's features after the [handshake](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle). The handshake is the client's `initialize` request, your server's `initialize` result, and the client's `notifications/initialized` notification. Until your server's result arrives, the client doesn't know which protocol version the server speaks or what it supports.

The specification asks clients to send nothing but a `ping` until the server has answered `initialize`. Your server will be a little stricter and wait for `notifications/initialized` too, so a confused client can't run a tool before the session has started.

To do that, your server needs to remember where the session is:

1. When it starts, the session isn't initialized.
2. After `notifications/initialized` arrives, the session is initialized.

Until the session is initialized, your server answers only `initialize` and `ping`. Every other request it knows gets an error response.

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

Before the handshake, it will send a `tools/list` request, then a `tools/call` request for `read_text_file` with one file's name as `path`, then a `ping`.

Next, it will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then send `tools/list` again.

The tester will verify that:

- `tools/list` and `tools/call` before the handshake each get an error response, with no `result`.
- The `tools/call` response doesn't contain the file's text.
- The `ping` before the handshake gets `"result": {}`.
- `tools/list` after the handshake returns your two tools.

### Notes

- A request for a method your server doesn't know still gets `-32601` before the handshake. Check that the method exists before checking the session.
- The tester never sends a request between your `initialize` result and `notifications/initialized`. You can start the session as soon as you've answered `initialize`, if you prefer.
