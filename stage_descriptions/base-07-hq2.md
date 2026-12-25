In this stage, you'll add support for calling `find_in_files`, which searches every file in the shared folder.

### Searching the Folder

Your server already lists `find_in_files`, but can't run it yet. A client calls it with `tools/call`, like your other tool, and passes the text to look for as `query`:

```bash
# Request from the client
{"jsonrpc":"2.0","id":58,"method":"tools/call","params":{"name":"find_in_files","arguments":{"query":"copper"}}}

# Response from your server
{"jsonrpc": "2.0", "id": 58, "result": {"content": [{"type": "text", "text": "cherry-25.txt:4:copper pear\nladder-47.txt:1:ladder copper peach\nribbon-27.txt:2:apple copper mango\nviolet-12.txt:3:banana copperfield"}], "isError": false}}
```

The result has the same shape as before, with exactly one text item. Its text has one line for each line that contains `query`, as `<file_name>:<line_number>:<line>`. This is the format `grep -n` uses. Here's the same text with its line breaks:

```
cherry-25.txt:4:copper pear
ladder-47.txt:1:ladder copper peach
ribbon-27.txt:2:apple copper mango
violet-12.txt:3:banana copperfield
```

Notice that:

- Files appear in name order, and lines in the order they appear in each file.
- Line numbers start at `1`, and empty lines count too.
- The match is case-sensitive. A line with `Copper` isn't listed.
- The query can be part of a longer word, like `copperfield`.
- The query is plain text, not a pattern: `3.5` doesn't match `345`.

### No Matches

If no line contains the `query`, that isn't an error. The search worked, and it found nothing. The result still has one text item, and its text is empty:

```json
{"jsonrpc": "2.0", "id": 61, "result": {"content": [{"type": "text", "text": ""}], "isError": false}}
```

### Links in the Folder

A search must not show text from outside the shared folder either. If the folder has a symbolic link that points to a file outside it, skip that link.

### Tests

The tester will write five text files with random names and lines into a new folder. One has no `.txt` in its name and no newline at its end, and one has `\r\n` at the end of each line. The folder has no subfolders.

It will also write two files outside the folder, and add a link inside the folder that points to one of them. It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then call `find_in_files` three times, with these queries:

- A random word, which is in several of the files, including the one with `\r\n`.
- A number like `3.5`.
- `secret`, which is only in the outside files.

The tester will verify that:

- The word and the number each give one text item that lists every matching line in the format above. A trailing newline is allowed.
- `secret` gives one text item with an empty text.
- `isError` is `false` or absent in each result.

### Notes

- Search every file in the folder, not only the ones that end in `.txt`.
- In a file with `\r\n` line endings, you can keep or drop the `\r` at the end of a line you list.
