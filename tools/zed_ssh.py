"""Forward the camp TUI's file and Agent draft requests to the SSH client."""

import fcntl
import os
from pathlib import Path
import re
import select
import socket
import sys


AGENT_REQUEST = b"CAMP_AGENT "
AGENT_URI = re.compile(rb"zed://agent\?prompt=(?:[-A-Za-z0-9._~+]|%[0-9A-Fa-f]{2})+\n")


def forward(conn, output):
    conn.settimeout(3)
    try:
        with conn.makefile("rb") as stream:
            line = stream.readline(4 * 1024 * 1024)
    except OSError:
        return
    agent = line.startswith(AGENT_REQUEST)
    if agent:
        uri = line[len(AGENT_REQUEST):]
        if len(uri) > 16000 + 1 or not AGENT_URI.fullmatch(uri):
            return
    elif not re.fullmatch(rb"CAMP_OPEN /[!-~]+\n", line):
        return
    output.write(line)
    output.flush()
    if agent:
        try:
            conn.sendall(b"FORWARDED\n")
        except OSError:
            pass  # The caller closed after the request had already gone out.


def relay(listener):
    events = select.poll()
    events.register(listener, select.POLLIN)
    # The SSH server closes its end of stdout when the client disconnects.
    events.register(sys.stdout, 0)
    print("Connected", file=sys.stderr, flush=True)
    while True:
        for fd, _ in events.poll():
            if fd == sys.stdout.fileno():
                return
            conn, _ = listener.accept()
            with conn:
                forward(conn, sys.stdout.buffer)


def main():
    os.umask(0o077)
    state = Path(__file__).resolve().parents[1] / ".camp"
    state.mkdir(exist_ok=True)
    path = state / "zed-open.sock"
    with (state / "zed-open.lock").open("a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise SystemExit("A Zed SSH helper is already connected to this repository.")
        if path.is_socket():
            path.unlink()
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as listener:
            listener.bind(str(path))
            try:
                listener.listen()
                relay(listener)
            finally:
                path.unlink(missing_ok=True)


if __name__ == "__main__":
    try:
        main()
    except (KeyboardInterrupt, BrokenPipeError):
        pass
