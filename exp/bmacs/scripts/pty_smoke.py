#!/usr/bin/env python3
"""PTY smoke test: open a file, edit, split, save, quit."""
import os, pty, select, signal, sys, tempfile, time

BIN = os.path.join(os.path.dirname(__file__), "..", "bin", "bmacs")
BIN = os.path.abspath(BIN)

def drain(fd, seconds=0.6):
    out = b""
    end = time.time() + seconds
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.1)
        if r:
            try:
                chunk = os.read(fd, 65536)
            except OSError:
                break
            if not chunk:
                break
            out += chunk
    return out

def main():
    with tempfile.TemporaryDirectory() as d:
        path = os.path.join(d, "note.txt")
        with open(path, "w") as f:
            f.write("hi\n")
        pid, fd = pty.fork()
        if pid == 0:
            os.environ["TERM"] = "xterm-256color"
            os.execv(BIN, [BIN, path])
        screen = drain(fd)
        assert b"note.txt" in screen, screen[-2000:]
        os.write(fd, b"X")            # type at 0,0 -> Xhi
        os.write(fd, b"\x05")         # C-e end of line
        os.write(fd, b"!")            # -> Xhi!
        os.write(fd, b"\x18\x32")     # C-x 2 split
        screen += drain(fd)
        os.write(fd, b"\x18\x13")     # C-x C-s save
        drain(fd)
        os.write(fd, b"\x18\x03")     # C-x C-c quit
        deadline = time.time() + 5
        status = None
        while time.time() < deadline:
            wpid, st = os.waitpid(pid, os.WNOHANG)
            if wpid == pid:
                status = st
                break
            time.sleep(0.1)
        if status is None:
            os.kill(pid, signal.SIGKILL)
            os.waitpid(pid, 0)
            print("FAIL: bmacs did not exit", file=sys.stderr)
            return 1
        code = os.waitstatus_to_exitcode(status)
        with open(path) as f:
            content = f.read()
        print(f"exit={code} content={content!r}")
        assert code == 0, code
        assert content == "Xhi!\n", content
        print("PTY SMOKE OK")
        return 0

if __name__ == "__main__":
    sys.exit(main())
