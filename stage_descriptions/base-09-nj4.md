In this stage, you'll handle broken `tools/call` requests by sending an error response.

### Protocol Errors

So far, your server has assumed every `tools/call` request names one of your tools and has an object as its `arguments`. A client can get either wrong, such as by asking for a tool your server doesn't have.

MCP calls this a [protocol error](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling). Your server answers with an error response, with `code` `-32602` (Invalid params). For example:

```bash
# Request for a tool that doesn't exist
{"jsonrpc":"2.0","id":60,"method":"tools/call","params":{"name":"write_ribbon","arguments":{}}}

# Response from your server
{"jsonrpc": "2.0", "id": 60, "error": {"code": -32602, "message": "Unknown tool: write_ribbon"}}
```

This isn't the same as a missing file. There, the request is fine but the tool can't do its job, so your server still sends a result with `"isError": true`.

### Checking the Request

A `tools/call` request is broken when:

- It has no `params`.
- `name` is missing, isn't a string, or isn't one of your tools.
- `arguments` is there, but isn't a JSON object. It could be a string, an array, a number or `null`.

The `arguments` field is optional, so a request without it isn't broken. You'll check what's inside `arguments` in later stages.

### Tests

The tester will write a few text files into a new folder. It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`.

Next, it will send `tools/call` requests that are broken:

- With an unknown tool name, with no `name`, and with an array or an object as `name`.
- With no `params` at all.
- With `arguments` set to a string, and to an array, a number or `true`.
- With `arguments` set to `[]`, to `null`, and to `0`, `false` or `""`.

Finally, it will call `read_text_file` with one file's name as `path`.

The tester will verify that:

- Each broken request gets an error response with `code` `-32602`, not a result.
- The last call returns the file's text.

### Notes

- Check that `name` is a string before looking the tool up. In some languages, looking up an array or an object crashes.
- Empty values like `[]`, `0` and `null` aren't the same as a missing `arguments`. Code like `arguments or {}` in Python treats them as if they were.
