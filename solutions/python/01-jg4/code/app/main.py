import json  # noqa: F401
import sys


def main():
    for line in sys.stdin:
        request = json.loads(line)
        response = {"jsonrpc": "2.0", "id": request["id"], "result": {}}
        print(json.dumps(response), flush=True)


if __name__ == "__main__":
    main()
