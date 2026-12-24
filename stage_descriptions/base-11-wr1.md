In this stage, you'll add support for prompts and serve a `summarize_file` prompt template.

### Prompts

A [prompt](https://modelcontextprotocol.io/specification/2025-11-25/server/prompts) is a reusable message template that your server offers. The user picks it, often as a slash command in the client, and fills in its arguments. Your server then builds the messages to send to the model.

So far, your server has offered tools, which the model picks, and resources, which the app picks. Prompts are the third kind of feature, and the user picks them.

Your server will offer one prompt, `summarize_file`. It takes one argument, `path`, and asks the model to summarize that file.

A server that offers prompts must advertise a `prompts` object in its `capabilities`, just like `tools` and `resources`. Prompt requests that arrive before the handshake get an error response, like your other feature requests.

### Listing Prompts

A client asks for the list with a `prompts/list` request. Each prompt has a `name`, an optional `description`, and an `arguments` list. Each argument has a `name`, and `"required": true` if the user must fill it in:

```bash
# Request from the client
{"jsonrpc":"2.0","id":18,"method":"prompts/list"}

# Response from your server
{"jsonrpc": "2.0", "id": 18, "result": {"prompts": [{"name": "summarize_file", "description": "Summarize a file in the shared folder.", "arguments": [{"name": "path", "description": "The file's path, relative to the shared folder.", "required": true}]}]}}
```

Notice that a prompt's `arguments` is a plain list, not a JSON Schema like a tool's `inputSchema`.

### Getting a Prompt

A client fills in a prompt with a `prompts/get` request, passing its `name` and `arguments`. The result has a `messages` list. Each message has a `role` and a text `content` item. The `role` says who the message is from in the conversation: `user` for the person talking to the model, or `assistant` for the model itself:

```bash
# Request from the client
{"jsonrpc":"2.0","id":19,"method":"prompts/get","params":{"name":"summarize_file","arguments":{"path":"mango-82.txt"}}}

# Response from your server
{"jsonrpc": "2.0", "id": 19, "result": {"description": "Summarize mango-82.txt", "messages": [{"role": "user", "content": {"type": "text", "text": "Please summarize the file mango-82.txt:\n\nviolet copper ribbon cloud river\ncopper harbor marble stone\npeach forest banana silver\nmeadow grape banana river forest\n"}}]}}
```

Notice that `content` is a single object here, not a list as in a tool result. The message must ask for a summary, with the word `summarize` or `summary` in it, as well as hold the file's text. The rest of the wording is up to you.

Prompts report bad requests as error responses with `code` `-32602` (Invalid params), not as results with `isError`. That covers:

- A prompt name your server doesn't have.
- A missing required argument.
- A `path` that doesn't name a file in the shared folder. That's a file that doesn't exist, a folder, or a path that leads outside the shared folder, like `../<file_name>`, an absolute path or a link to an outside file. This way the prompt never leaks a file from outside the folder.

### Tests

The tester will write a few text files into a new folder, and two files outside it, each with the same name as a file inside. It will add a link inside the folder that points to one of the outside files. It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

Before the handshake, it will send `prompts/list`, then `prompts/get` for `summarize_file` with one file's name as `path`.

Next, it will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then send `prompts/list`, and `prompts/get` for `summarize_file` twice, with two different files as `path`. The second one is written as `./<file_name>`, which names the same file.

After that, it will send `prompts/get` requests that should fail:

- For `summarize_file` with no `path`, and with no `arguments` at all.
- For a prompt that doesn't exist.
- For `summarize_file` with the name of a file that doesn't exist.
- For `summarize_file` with `.`, which is the shared folder itself.
- For `summarize_file` with the link's name.
- For `summarize_file` with each outside file's relative path, like `../<file_name>`, and with each one's absolute path.

The tester will verify that:

- Both requests before the handshake get an error response, without the file's text.
- The `initialize` result's `capabilities` contains a `prompts` object.
- `prompts/list` returns exactly one prompt, `summarize_file`, with one argument, `path`, that has `"required": true`.
- `prompts/get` returns exactly one message, with `role` `user` and a `text` content item that contains the file's contents. Outside the file's contents, it has the word `summarize` or `summary`.
- Each failing `prompts/get` gets an error response with `code` `-32602`, without the outside files' text.

### Notes

- You can reuse the file reading and path checks from your `read_text_file` tool.
- The file's final newline may be dropped from the message text.
