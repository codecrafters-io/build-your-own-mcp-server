import json  # noqa: F401
import sys


def main():
    # You can use print statements as follows for debugging, they'll be visible when running tests.
    print("Logs from your program will appear here!", file=sys.stderr)

    # TODO: Uncomment the code below to pass the first stage
    # for line in sys.stdin:
    #     request = json.loads(line)
    #     response = {"jsonrpc": "2.0", "id": request["id"], "result": {}}
    #     print(json.dumps(response), flush=True)


if __name__ == "__main__":
    main()
