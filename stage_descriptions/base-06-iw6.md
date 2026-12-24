In this stage, you'll add support for the `tools/call` request, so clients can run your `read_text_file` tool.

### The Shared Folder

Your server has been started with a folder path as its first argument. This is the shared folder: the only place your tools may read from. In this stage, your server starts using it.

A tool's `path` argument is relative to the shared folder. For example, if the folder is `/tmp/demo/meadow-folder`, the `path` `ladder-47.txt` means `/tmp/demo/meadow-folder/ladder-47.txt`.

Your tools must never show a file from outside the folder. That means your server must refuse:

- A `path` like `../marble-39.txt`, which points to a file next to the folder.
- An absolute path like `/etc/hosts`.
- A [symbolic link](https://en.wikipedia.org/wiki/Symbolic_link) in the folder that points to a file outside it.

### Calling a Tool

A client runs a tool with a [`tools/call`](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) request. Its `params` hold the tool's `name` and its `arguments`, an object that matches the tool's `inputSchema`. For example, `read_text_file` returns the text of the file at `path`:

```bash
# Request from the client
{"jsonrpc":"2.0","id":54,"method":"tools/call","params":{"name":"read_text_file","arguments":{"path":"ladder-47.txt"}}}

# Response from your server
{"jsonrpc": "2.0", "id": 54, "result": {"content": [{"type": "text", "text": "ladder copper peach\npocket banana button\ncandle button peach lantern\nCopper meadow river ribbon\n"}], "isError": false}}
```

The result has a `content` field, and can have an `isError` field:

- `content`: a list of content items. Each of yours is a text item, `{"type": "text", "text": "<text>"}`, and there's exactly one.
- `isError`: `false` when the tool worked. You can also leave it out.

Notice that the text is the file's contents exactly. Keep its final `\n`, and don't add one if the file has none.

For now, every call is for `read_text_file` and has a `path`. You'll add `find_in_files` and handle broken calls in later stages.

### Tool Errors

When a tool can't do its job, such as when the file doesn't exist, your server doesn't send an error response. It sends a normal result with `"isError": true`, and a text item that explains what went wrong:

```json
{"jsonrpc": "2.0", "id": 63, "result": {"content": [{"type": "text", "text": "Can't read peach-765.txt: No such file or directory"}], "isError": true}}
```

This is a [tool execution error](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling). The model reads the text and can try again with a different `path`.

### Tests

The tester will write five text files with random names and lines into a new folder. One has no `.txt` in its name and no newline at its end, and one has `\r\n` at the end of each line. The folder has no subfolders.

It will also write two files outside the folder: one next to it, and one in a sibling folder whose name starts with the shared folder's name. Each has the same name as a file in the shared folder. Finally, it will add a link inside the shared folder that points to the first of them.

It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then call `read_text_file` with these paths:

- The names of the two unusual files.
- The name of a file that doesn't exist.
- The link's name.
- Each outside file's relative path, like `../<file_name>`, and its absolute path.

The tester will verify that:

- Each of the two unusual files gives one text item that equals the file's contents, with `isError` `false` or absent.
- The missing file, the link and each of the four outside paths get a result with `"isError": true` and one text item that isn't empty, not an error response.
- Neither outside file's text appears in the response.

### Notes

- Resolve the full path, links included, before checking it. A check that the path only starts with the folder's path lets `/tmp/<parent>/<folder_name>-private` through.
- Joining an absolute `path` to the folder often returns the absolute path unchanged, as Python's `os.path.join()` does. Check the joined, resolved path, not the `path` you were given.
- Some languages turn `\r\n` into `\n` when they read a file as text. Python's `open()` does, unless you pass `newline=""`.
