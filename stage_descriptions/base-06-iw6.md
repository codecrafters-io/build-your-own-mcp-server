In this stage, you'll add support for the `tools/call` request and run your two tools on the shared folder.

### The Shared Folder

Your server has been started with a folder path as its first argument. This is the shared folder: the only place your tools may read from. In this stage, your server starts using it.

A tool's `path` argument is relative to the shared folder. For example, if the folder is `/tmp/demo/meadow-folder`, the `path` `ladder-47.txt` means `/tmp/demo/meadow-folder/ladder-47.txt`.

A `path` must never lead outside the folder. `../marble-39.txt` points to a file next to the folder, so your server must refuse it. So must an absolute path like `/etc/hosts`.

### Calling a Tool

A client runs a tool with a [`tools/call`](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) request. Its `params` hold the tool's `name` and its `arguments`, an object that matches the tool's `inputSchema`:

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

### The Two Tools

`read_text_file` returns the text of the file at `path`.

`find_in_files` searches every file in the shared folder for lines that contain `query`. It returns one line for each match, as `<file_name>:<line_number>:<line>`. This is the format `grep -n` uses. For example, here's the text it returns for the `query` `copper`:

```
cherry-25.txt:4:copper pear
ladder-47.txt:1:ladder copper peach
ribbon-27.txt:2:apple copper mango
violet-12.txt:3:banana copperfield
```

Notice that:

- Files appear in name order, and lines in the order they appear in each file.
- Line numbers start at `1`.
- The match is case-sensitive: `Copper meadow river ribbon` in `ladder-47.txt` isn't listed.
- The query can be part of a longer word, like `copperfield`.
- The query is plain text, not a pattern: `3.5` doesn't match `345`.

### Tool Errors

When a tool can't do its job, such as when the file doesn't exist, your server doesn't send an error response. It sends a normal result with `"isError": true`, and a text item that explains what went wrong:

```json
{"jsonrpc": "2.0", "id": 63, "result": {"content": [{"type": "text", "text": "Can't read peach-765.txt: No such file or directory"}], "isError": true}}
```

This is a [tool execution error](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling). The model reads the text and can try again with a different `path`.

### Tests

The tester will write four text files with random names and lines into a new folder. It will also write two files outside it: one next to the folder, and one in a sibling folder whose name starts with the shared folder's name. Each has the same name as a file in the shared folder.

It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. Next, it will call `read_text_file` twice, with two different files' names as `path`, and `find_in_files` twice, with a random word and a number like `3.5` as `query`.

It will then call `read_text_file` with the name of a file that doesn't exist. Next, it will call it four more times, once with each outside file's relative path, like `../<file_name>`, and once with each one's absolute path.

The tester will verify that:

- `read_text_file` returns one text item that equals the file's contents, with `isError` `false` or absent. One of the files has no newline at its end.
- `find_in_files` returns one text item listing every matching line in the format above. A trailing newline is allowed.
- The missing file and each of the four outside paths get a result with `"isError": true` and one text item that isn't empty, not an error response.
- Neither outside file's text appears in the response.

### Notes

- Resolve the full path before checking it. A check that the path only starts with the folder's path lets `/tmp/<parent>/<folder_name>-private` through.
- Joining an absolute `path` to the folder often returns the absolute path unchanged, as Python's `os.path.join()` does. Check the joined, resolved path, not the `path` you were given.
- The shared folder holds only plain text files, with no subfolders.
