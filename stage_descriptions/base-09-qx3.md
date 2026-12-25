In this stage, you'll implement validation for each `tools/call` request and its arguments before running the tool.

### Two Kinds of Errors

So far, your server has assumed every `tools/call` request names a known tool and passes sensible arguments. A model can get either wrong. In [MCP's tool error-handling rules](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling), these mistakes fall into two kinds, and each gets a different answer.

A protocol error means the request itself is broken. Your server answers with an error response, with `code` `-32602` (Invalid params). This covers a `tools/call` request where:

- `name` is missing, isn't a string, or names a tool your server doesn't have.
- `arguments` is present, but isn't a JSON object (such as a string or an array). That includes `null`, and empty values like `[]` and `0`.

The `arguments` field itself is optional on `tools/call`. Treat a call without `arguments` like one with `"arguments": {}`, so a missing required argument still gets a tool execution error rather than `-32602`.

For example:

```bash
# Request for a tool that doesn't exist
{"jsonrpc":"2.0","id":60,"method":"tools/call","params":{"name":"write_ribbon","arguments":{}}}

# Response from your server
{"jsonrpc": "2.0", "id": 60, "error": {"code": -32602, "message": "Unknown tool: write_ribbon"}}
```

A tool execution error means the request itself is well-formed, but the tool couldn't run with those arguments, either because they don't match the tool's `inputSchema` or because the operation failed at runtime (like a missing file). As before, your server answers with a result with `"isError": true`. For schema errors, the model reads the text to fix its arguments and try again, so the text must name the argument that's wrong.

### Checking Arguments Against the Schema

Your tools' `inputSchema`s use two rules from JSON Schema:

- Every name in `required` must be a key in `arguments`.
- Each argument listed in `properties` must have the JSON type given by its `type`.

For example, here are two calls that break those rules, with the results your server could send:

```bash
# "path" is missing
{"jsonrpc":"2.0","id":37,"method":"tools/call","params":{"name":"read_text_file","arguments":{}}}
{"jsonrpc": "2.0", "id": 37, "result": {"content": [{"type": "text", "text": "Missing required argument: path"}], "isError": true}}

# "query" is a number, not a string
{"jsonrpc":"2.0","id":46,"method":"tools/call","params":{"name":"find_in_files","arguments":{"query":4480}}}
{"jsonrpc": "2.0", "id": 46, "result": {"content": [{"type": "text", "text": "Argument query must be a string"}], "isError": true}}
```

Notice that the tool never runs. Even if `4480` appears in a file, the result doesn't list that line.

Your server should check the arguments against each tool's own `inputSchema`, the one it returns from `tools/list`. That way both tools follow the same rules.

For this stage, you only need `required` and the `string` type. Full JSON Schema has many more rules, which your tools don't use.

### Tests

The tester will write a few text files into a new folder. One holds a line with a random number. Another is named after a second number.

It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then call:

- `read_text_file` with no `path`.
- `find_in_files` with the first number as `query`.
- `find_in_files` with no `query`.
- `read_text_file` with the second number as `path`.
- `find_in_files` with an array or an object as `query`, with `null`, with `true`, and with `false`.
- `read_text_file` with an array or an object as `path`, with `null`, with `true`, and with `false`.
- `read_text_file` with no `arguments` field at all.

Next, it will send `tools/call` requests that are broken:

- With an unknown tool name, with no `name`, and with an array or an object as `name`.
- With no `params` at all.
- With `arguments` set to a string, and to an array, a number or `true`.
- With `arguments` set to `[]`, to `null`, and to `0`, `false` or `""`.

Finally, it will call `read_text_file` with one file's name as `path`.

The tester will verify that:

- Each call in the first list gets a result with `"isError": true` whose text contains the argument's name as a separate word, in any letter case.
- Neither number call returns text from the files.
- Each broken `tools/call` request in the second list gets an error response with `code` `-32602`.
- The last call returns the file's text.

### Notes

- In JSON, `4480` and `"4480"` are different types. Check the type of the parsed value, and don't convert it.
- Check `name` and, when present, `arguments` before checking the arguments against the schema. A string `arguments` has no keys to look up.
