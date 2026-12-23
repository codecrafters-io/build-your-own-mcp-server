import json
import sys

METHOD_NOT_FOUND = -32601


def send(message):
    print(json.dumps(message), flush=True)


def handle(request):
    method = request["method"]
    if method == "ping":
        return {"jsonrpc": "2.0", "id": request["id"], "result": {}}
    return {
        "jsonrpc": "2.0",
        "id": request["id"],
        "error": {"code": METHOD_NOT_FOUND, "message": f"Method not found: {method}"},
    }


def main():
    # You can use print statements as follows for debugging, they'll be visible when running tests.
    print("Logs from your program will appear here!", file=sys.stderr)

    for line in sys.stdin:
        send(handle(json.loads(line)))


if __name__ == "__main__":
    main()
