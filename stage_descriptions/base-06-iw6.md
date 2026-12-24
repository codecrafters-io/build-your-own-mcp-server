In this stage, you'll add support for the `tools/call` request and run your two tools on the shared folder.

### The Shared Folder

Your server receives a folder path as its first argument. This is the shared folder, the only place your tools may read from.

A tool's `path` argument is relative to this folder, so if the folder is `/tmp/demo/meadow-folder`, `ladder-47.txt` means `/tmp/demo/meadow-folder/ladder-47.txt`. A `path` must never lead outside the folder: refuse relative escapes like `../marble-39.txt` and absolute paths like `/etc/hosts`.

### Calling a Tool

A client runs a tool with a [`tools/call`](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) request whose `params` hold the tool's `name` and `arguments`:

```bash
# Request from the client
{"jsonrpc":"2.0","id":54,"method":"tools/call","params":{"name":"read_text_file","arguments":{"path":"ladder-47.txt"}}}

# Response from your server
{"jsonrpc": "2.0", "id": 54, "result": {"content": [{"type": "text", "text": "ladder copper peach\npocket banana button\ncandle button peach lantern\nCopper meadow river ribbon\n"}], "isError": false}}
```

The result always includes `content`, and may include `isError`:

- `content`: a list of content items. Your tools return one text item, `{"type": "text", "text": "<text>"}`.
- `isError`: `false` or omitted on success, and `true` on a tool execution error.

### The Two Tools

`read_text_file` returns the file's exact text, including its final `\n`.

`find_in_files` searches every file in the shared folder for lines containing `query` and returns matches in `grep -n` format (`<file_name>:<line_number>:<line>`). For example, for the `query` `copper`:

```
cherry-25.txt:4:copper pear
ladder-47.txt:1:ladder copper peach
ribbon-27.txt:2:apple copper mango
violet-12.txt:3:banana copperfield
```

Notice that:

- Files appear in name order, and lines in file order, with line numbers starting at `1`.
- Matching is case-sensitive (`Copper meadow river ribbon` isn't listed) and matches substrings like `copperfield`.

### Tool Errors

When a tool can't run (such as for a missing or disallowed file), send a normal result with `"isError": true` and a text item explaining what went wrong, not a JSON-RPC error:

```json
{"jsonrpc": "2.0", "id": 63, "result": {"content": [{"type": "text", "text": "Can't read peach-765.txt: No such file or directory"}], "isError": true}}
```

This is a [tool execution error](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#error-handling). The model reads the text and can try again with a different `path`.

### Tests

The tester will write four text files into a new shared folder and two outside it (one next to the folder, one in a sibling folder whose name starts with the shared folder's name), then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

After completing the handshake (`initialize` and `notifications/initialized`), it will call `read_text_file` on one file, `find_in_files` with a random `query`, `read_text_file` on a missing file, and `read_text_file` four times with outside paths: `../<file_name>` for the file next to the shared folder, `../<folder_name>-private/<file_name>` for the file in the sibling folder, and each file's absolute path.

The tester will verify that:

- `read_text_file` returns one text item with the file's exact contents, and `isError` is `false` or absent.
- `find_in_files` returns one text item listing every matching line in the format above (a trailing newline is allowed).
- The missing file and all four outside paths return `"isError": true`, not an error response, without leaking either outside file's text.

### Notes

- Resolve the full joined path before checking containment. Checking only a string prefix lets `/tmp/<parent>/<folder_name>-private` through, and joining an absolute path (like with Python's `os.path.join()`) often returns the absolute path unchanged.
- The shared folder holds only plain text files, with no subfolders.
