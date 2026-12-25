In this stage, you'll add support for resources, so clients can list and read the shared folder's files.

### Resources

A [resource](https://modelcontextprotocol.io/specification/2025-11-25/server/resources) is a piece of data your server shares with a client, named by a [URI](https://developer.mozilla.org/en-US/docs/Web/URI). Your server's resources are the files in the shared folder.

Resources differ from tools in who uses them. A model decides when to call a tool. A resource is picked by the app or the user, such as from a file picker in the client, and its text is added to the conversation.

Each of your resources is named by a `file://` URI: `file://` followed by the file's absolute path. For example, if the shared folder is `/tmp/demo/lantern-folder`, the file `apple-50.txt` has this URI:

```
file:///tmp/demo/lantern-folder/apple-50.txt
```

Notice the three slashes. Two belong to `file://`, and the third starts the absolute path.

A server that offers resources must advertise a `resources` object in its `capabilities`, just like `tools`. And like your tool requests, resource requests that arrive before the handshake get an error response.

### Listing Resources

A client asks for the list with a `resources/list` request. The result has a `resources` array, with one item for each file. Each item has the file's `uri`, and its `name`, which is the file name:

```bash
# Request from the client
{"jsonrpc":"2.0","id":15,"method":"resources/list"}

# Response from your server, shortened to one resource
{"jsonrpc": "2.0", "id": 15, "result": {"resources": [{"uri": "file:///tmp/demo/lantern-folder/apple-50.txt", "name": "apple-50.txt", "mimeType": "text/plain"}]}}
```

The `mimeType` field is optional. It tells the client what kind of data the resource holds.

### Reading a Resource

A client reads a resource with a `resources/read` request, passing its `uri`. The result has a `contents` array with one item: the same `uri`, and the file's contents as `text`:

```bash
# Request from the client
{"jsonrpc":"2.0","id":22,"method":"resources/read","params":{"uri":"file:///tmp/demo/lantern-folder/mango-45.txt"}}

# Response from your server
{"jsonrpc": "2.0", "id": 22, "result": {"contents": [{"uri": "file:///tmp/demo/lantern-folder/mango-45.txt", "mimeType": "text/plain", "text": "pear copper garden violet marble\norange banana apple\norange silver grape\ngarden orange peach rocket ribbon\n"}]}}
```

A URI that isn't one of your resources gets an error response with `code` `-32002` (Resource not found). That includes a URI for a real file outside the shared folder, or for a link in the folder that points to one. `resources/list` leaves such a link out too. Unlike a tool, which reports failures with `isError`, a resource request reports them as error responses.

Newer versions of MCP use `-32602` for a missing resource instead of `-32002`. You can send either code.

### Tests

The tester will write a few text files into a new folder. One has no `.txt` in its name and no newline at its end, and one has `\r\n` at the end of each line. The folder has no subfolders.

It will also write two files outside the folder, each with the same name as a file inside, and add a link inside the folder that points to one of them. It will then execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

Before the handshake, it will send `resources/list`, then `resources/read` with the URI of one of the files.

Next, it will complete the handshake: it sends `initialize`, reads the result, and sends `notifications/initialized`. It will then send `resources/list`, and read the URIs of the two unusual files with `resources/read`.

After that, it will send `resources/read` with a `uri` that isn't one of your resources:

- The URI of a file that doesn't exist.
- The URI of a shared file's name, but in a folder that doesn't exist.
- The URI of the link, and of each of the two files outside the folder.
- A URI that starts with the folder's path but leads out of it with `..`, such as `file:///tmp/<parent>/<folder_name>/../<file_name>`.
- A shared file's absolute path, with no `file://`.

The tester will verify that:

- Both requests before the handshake get an error response, without the file's text.
- The `initialize` result's `capabilities` contains a `resources` object.
- `resources/list` lists each file exactly once and leaves out the link. Each item has a `uri` of `file://` followed by its absolute path, and its file name as `name`.
- `resources/read` returns one item in `contents`, with the same `uri` and the file's exact contents as `text`.
- Each `uri` that isn't one of your resources gets an error response with `code` `-32002` or `-32602`, without the outside file's text.

### Notes

- When you start your server yourself, such as from the MCP Inspector, you might pass a relative folder path like `docs`. Turn it into an absolute path before building URIs, since a `file://` URI needs one.
- The simplest safe lookup is to accept only URIs that `resources/list` would return.
- In a standard `file://` URI, some characters are [percent-encoded](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding), so a space becomes `%20`. You can skip that in this stage, as the tester's paths have no such characters.
