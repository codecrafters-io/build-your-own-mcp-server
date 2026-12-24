This is a starting point for {{language_name}} solutions to the
["Build Your Own MCP Server" Challenge](https://codecrafters.io/challenges/mcp-server).

After the last base stage, the learner has a working MCP server, written from
scratch with no SDK, that speaks the 2025-11-25 revision of the protocol over
stdio. It shares the folder named by its first argument. It reads one JSON-RPC
message per line and answers each request with the matching `id`. It returns
parse, invalid request, method not found and invalid params errors where
JSON-RPC calls for them, and it never answers a notification. It completes the
`initialize` handshake, negotiates the protocol version, advertises its
capabilities, and refuses other requests until the handshake is done. It lists
and runs two tools, `read_text_file` and `find_in_files`, checks their arguments
against each tool's input schema, and reports bad input as a tool error without
running the tool. It serves the folder's files as `file://` resources and fills
in a `summarize_file` prompt. The learner can add it to Claude Desktop or open
it in the MCP Inspector, and use it there.

**Note**: If you're viewing this repo on GitHub, head over to
[codecrafters.io](https://codecrafters.io) to try the challenge.

# Passing the first stage

The entry point for your program is in `{{ user_editable_file }}`. Study and
uncomment the relevant code, and then run the command below to execute the tests
on our servers:

```sh
codecrafters submit
```

That's all!

# Stage 2 & beyond

Note: This section is for stages 2 and beyond.

1. Ensure you have `{{ required_executable }}` installed locally
1. Run `./your_program.sh` to run your program, which is implemented in
   `{{ user_editable_file }}`.{{# language_is_rust }} This command compiles your
   Rust project, so it might be slow the first time you run it. Subsequent runs
   will be fast.{{/ language_is_rust}}
1. Run `codecrafters submit` to submit your solution to CodeCrafters. Test
   output will be streamed to your terminal.
