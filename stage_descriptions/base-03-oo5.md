In this stage, you'll handle broken messages and notifications without crashing or answering wrongly.

### Malformed Messages

So far, every line your server has read was a well-formed request. A real client, or a buggy one, can send anything. Your server must answer a broken message with an error, then carry on.

JSON-RPC defines an [error code](https://www.jsonrpc.org/specification#error_object) for each kind of broken message:

| Code     | Name            | When to use it                                   |
| -------- | --------------- | ------------------------------------------------ |
| `-32700` | Parse error     | The line isn't valid JSON.                       |
| `-32600` | Invalid Request | The line is valid JSON, but not a valid message. |

For example, each of these lines gets an error:

```bash
# Not valid JSON (single quotes): -32700
{'jsonrpc': '2.0', 'id': 690, 'method': 'ping'}

# No "jsonrpc": -32600
{"id": 421, "method": "ping"}

# "method" isn't a string: -32600
{"jsonrpc": "2.0", "id": 368, "method": 66}

# Not a JSON object: -32600
true
```

A message is valid only when it's a JSON object, its `"jsonrpc"` is exactly `"2.0"` and its `"method"` is a string.

When your server can't read the message's `id`, the error has no `id` field. (Plain JSON-RPC sends `"id": null` here, but MCP doesn't allow a null `id`.) For example, here's the answer to the first line above:

```json
{"jsonrpc": "2.0", "error": {"code": -32700, "message": "Parse error"}}
```

When the message is an object with a readable `id`, you can copy that `id` into the error instead.

### Notifications

A [notification](https://modelcontextprotocol.io/specification/2025-11-25/basic) is a valid message that has no `id`. It tells the receiver something and expects no answer. For example:

```json
{"jsonrpc": "2.0", "method": "notifications/mango"}
```

Unlike a request, a notification must never get a response, not even an error. Without an `id`, the client couldn't match a response to anything. Your server reads the notification and moves on to the next line.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will then send a line that isn't valid JSON, such as one with single quotes or a missing closing brace.

Next, it will send JSON that isn't a valid request:

- An object with no `"method"`.
- An object with `"jsonrpc": "1.0"`, and one that also has no `id`.
- An object with the number `2.0` as `"jsonrpc"`.
- An object with no `"jsonrpc"`.
- An object with a number as `"method"`, and one with an array or an object there.
- Values that aren't objects: one like `true`, `"ping"` or a number, then an array holding a request, and then `null`.

It will then send three notifications, each followed by a `ping` request, and close stdin. One has a method like `notifications/mango`, one has a method like `cloud/pepper`, and one is a `ping` with no `id`.

The tester will verify that:

- The invalid JSON gets an error with `code` `-32700` and no `id`.
- Each invalid request gets an error with `code` `-32600`. It has no `id`, or the request's `id` when it had one.
- The next line after each notification is the response to the `ping` request.
- Your server exits with code `0` after stdin closes.

### Notes

- Check that a message is an object before reading its fields. Reading `"method"` from `true` crashes many programs.
- A notification for a method your server doesn't know still gets no response. `-32601` is only for requests.
