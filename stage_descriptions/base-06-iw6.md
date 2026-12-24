In this stage, you'll add support for the `tools/call` request and run your two tools on the shared folder.

### The Shared Folder

Your server has been started with a folder path as its first argument. This is the shared folder: the only place your tools may read from. In this stage, your server starts using it.

A tool's `path` argument is relative to the shared folder. For example, if the folder is `/tmp/demo/meadow-folder`, the `path` `ladder-47.txt` means `/tmp/demo/meadow-folder/ladder-47.txt`.

Your tools must never show a file from outside the folder. That means your server must refuse:

- A `path` like `../marble-39.txt`, which points to a file next to the folder.
- An absolute path like `/etc/hosts`.
- A [symbolic link](https://en.wikipedia.org/wiki/Symbolic_link) in the folder that points to a file outside it. A search must skip that link too.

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

For now, every call names one of your two tools and passes the argument it needs. You'll handle the other calls in a later stage.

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

If no line matches, that isn't an error. The result still has one text item, and its text is empty.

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

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. Next, it will call `read_text_file` twice, with the names of the two unusual files as `path`. It will call `find_in_files` three times, with a random word, a number like `3.5`, and `secret`, which is only in the outside files.

It will then call `read_text_file` with the name of a file that doesn't exist, and with the link's name. Next, it will call it four more times, once with each outside file's relative path, like `../<file_name>`, and once with each one's absolute path.

The tester will verify that:

- `read_text_file` returns one text item that equals the file's contents, with `isError` `false` or absent.
- `find_in_files` returns one text item listing every matching line in the format above, or an empty text when no line matches. A trailing newline is allowed.
- The missing file, the link and each of the four outside paths get a result with `"isError": true` and one text item that isn't empty, not an error response.
- Neither outside file's text appears in the response.

### Notes

- Resolve the full path, links included, before checking it. A check that the path only starts with the folder's path lets `/tmp/<parent>/<folder_name>-private` through.
- Joining an absolute `path` to the folder often returns the absolute path unchanged, as Python's `os.path.join()` does. Check the joined, resolved path, not the `path` you were given.
- Some languages turn `\r\n` into `\n` when they read a file as text. Python's `open()` does, unless you pass `newline=""`.
