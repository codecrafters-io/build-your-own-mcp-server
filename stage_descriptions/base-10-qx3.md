In this stage, you'll check a tool's arguments against its `inputSchema` before running it.

### Checking Arguments Against the Schema

A `tools/call` request can be well-formed and still have arguments the tool can't use. A model can leave out `path`, or send a number where the tool needs a string.

Your tools' `inputSchema`s already say what they accept, using two rules from [JSON Schema](https://json-schema.org/understanding-json-schema/reference/object):

- Every name in `required` must be a key in `arguments`.
- Each argument listed in `properties` must have the JSON type given by its `type`.

Your server should check the arguments against each tool's own `inputSchema`, the one it returns from `tools/list`. That way both tools follow the same rules.

For this stage, you only need `required` and the `string` type. Full JSON Schema has many more rules, which your tools don't use.

### Naming the Wrong Argument

A wrong argument gets a [tool execution error](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling), like a missing file does: a result with `"isError": true`. It doesn't get an error response with `-32602`. The model reads the text to fix its arguments and try again, so the text must name the argument that's wrong.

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

The `arguments` field itself is optional. Treat a call without it like one with `"arguments": {}`, so its missing `path` or `query` gets a tool execution error too.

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

Finally, it will call `read_text_file` with one file's name as `path`.

The tester will verify that:

- Each call in the list gets a result with `"isError": true` whose text contains the argument's name as a separate word, in any letter case.
- Neither number call returns text from the files.
- The last call returns the file's text.

### Notes

- In JSON, `4480` and `"4480"` are different types. Check the type of the parsed value, and don't convert it.
