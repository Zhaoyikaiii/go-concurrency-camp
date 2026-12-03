"""Forward the camp TUI's open-file requests to the SSH client's stdout."""

import fcntl
import os
from pathlib import Path
import re
import select
import socket
import sys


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
                conn.settimeout(2)
                try:
                    with conn.makefile("rb") as stream:
                        line = stream.readline(16 * 1024)
                except OSError:
                    continue
            if re.fullmatch(rb"CAMP_OPEN /[!-~]+\n", line):
                sys.stdout.buffer.write(line)
                sys.stdout.buffer.flush()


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
