In this stage, you'll make your server answer a `ping` request over stdin and stdout.

### The Model Context Protocol

The [Model Context Protocol](https://modelcontextprotocol.io/specification/2025-11-25) (MCP) is a standard way for AI apps to use tools and data from other programs. An app like Claude Desktop is the client. The program that offers the tools and data is the server. That's what you'll build.

A local MCP server talks to its client over [stdio](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports): the client starts your program, writes messages to its standard input (stdin), and reads replies from its standard output (stdout).

### Messages

Each message is a JSON object written on a single line. MCP messages follow [JSON-RPC 2.0](https://www.jsonrpc.org/specification), a small format for asking another program to run a method and send back the answer.

A message that asks for an answer is a request. For example, here's a `ping` request, which a client sends to check that the server is still alive:

```json
{"jsonrpc": "2.0", "id": 1, "method": "ping"}
```

The server answers with a response:

```json
{"jsonrpc": "2.0", "id": 1, "result": {}}
```

Notice that:

- `"jsonrpc": "2.0"` appears in every message.
- `"method"` names what the client wants done. `"ping"` asks for nothing but an answer.
- The response carries the request's `"id"`, and its `"result"` is an empty object. It has only these three fields.

Your server must write only MCP messages to stdout, each ending with a newline (`\n`). Anything else on stdout, like a debug line, breaks the protocol. Write logs to standard error (stderr) instead.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will then send this line to your server's stdin:

```json
{"jsonrpc": "2.0", "id": 1, "method": "ping"}
```

The tester will verify that:

- Your server writes one line to stdout, `{"jsonrpc": "2.0", "id": 1, "result": {}}`. Spacing inside the JSON doesn't matter.
- Your server writes nothing else to stdout.

### Notes

- The folder path is the folder your server will share with clients. You can ignore it for now. We'll get to it in later stages.
- Flush stdout after each message. A buffered reply never reaches the client.
