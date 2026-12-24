In this stage, you'll add support for the `tools/list` request and advertise your server's two tools.

### Tools

A [tool](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) is a named function that your server offers and a language model can decide to call. Your server will share a folder, and it'll offer two tools for it:

- `read_text_file` returns the text of one file in the folder.
- `find_in_files` returns every line in the folder's files that contains some text.

A client discovers tools with a `tools/list` request. For this stage, your server only lists them. We'll get to running them in later stages.

### The `tools` Capability

So far, your server's `capabilities` in the `initialize` result have been empty. A server that offers tools must say so there, with a `tools` key set to an object:

```json
"capabilities": {"tools": {}}
```

Clients read `capabilities` to learn which features your server offers.

### Describing a Tool

Each tool in the list has three fields:

- `name`: the name a client uses to call it.
- `description`: a sentence that tells the model what the tool does.
- `inputSchema`: a [JSON Schema](https://json-schema.org/understanding-json-schema/reference/object) that describes the tool's arguments.

JSON Schema is a standard way to describe what a JSON value must look like. For example, here's the `inputSchema` for `read_text_file`:

```json
{
  "type": "object",
  "properties": {
    "path": {"type": "string"}
  },
  "required": ["path"]
}
```

Notice that:

- `"type": "object"` says the arguments form a JSON object.
- `"properties"` lists each argument and its type. Here, `path` is a string.
- `"required"` lists the arguments a call must include.

`find_in_files` has the same shape, with a required string argument called `query` in place of `path`.

Here's a `tools/list` exchange, shortened to one tool:

```bash
# Request from the client
{"jsonrpc":"2.0","id":51,"method":"tools/list"}

# Response from your server
{"jsonrpc": "2.0", "id": 51, "result": {"tools": [{"name": "read_text_file", "description": "Read the text of a file in the shared folder.", "inputSchema": {"type": "object", "properties": {"path": {"type": "string"}}, "required": ["path"]}}]}}
```

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will then complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`.

Next, it will send two `tools/list` requests, the second with an empty `params` object, and close stdin.

The tester will verify that:

- The `initialize` result's `capabilities` contains a `tools` object.
- Each `tools/list` result has a `tools` array with exactly two tools, `read_text_file` and `find_in_files`, each with a `description` that isn't empty.
- `read_text_file`'s `inputSchema` has `"type": "object"`, `path` as its only property, of type `string`, and `path` as the only name in `required`.
- `find_in_files`'s `inputSchema` has the same shape, with `query` in place of `path`.

### Notes

- The descriptions are for the model, so their wording is up to you. Say what each tool does and what its argument means.
- A property can have its own `description` too, such as `"The file's path, relative to the shared folder."`.
