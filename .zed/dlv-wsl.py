#!/usr/bin/env python3
"""DAP proxy between Zed (Windows) and Delve (WSL).

Zed calls:  dlv-wsl.cmd dap --listen 127.0.0.1:<port> --headless
This script listens on <port> itself, starts the real dlv on a private port,
and forwards DAP traffic both ways. In the client->Delve direction it rewrites
the `launch` request: Windows paths in `program`/`cwd` become /mnt/<drive>/...,
and a substitutePath entry is added so breakpoints and stack frames map between
Zed's Windows paths and Delve's Linux paths.

Why a proxy: Zed uses the debug config's `cwd` both as the Windows working
directory of the adapter process and as the `cwd` sent to Delve, so the config
can't contain a Linux path. The proxy converts it in flight.
"""
import json
import os
import re
import socket
import subprocess
import sys
import threading

WIN_PATH = re.compile(r"^([A-Za-z]):[\\/](.*)$")


def to_linux(path):
    m = WIN_PATH.match(path) if isinstance(path, str) else None
    if not m:
        return path
    return "/mnt/%s/%s" % (m.group(1).lower(), m.group(2).replace("\\", "/"))


def rewrite_launch(args):
    win_cwd = args.get("cwd")
    for key in ("program", "cwd", "output"):
        if key in args:
            args[key] = to_linux(args[key])
    # Map the drive root, e.g. E:\ <-> /mnt/e/, so any file on that drive resolves.
    src = win_cwd or args.get("program")
    m = WIN_PATH.match(src) if isinstance(src, str) else None
    if m:
        drive = m.group(1)
        subs = args.setdefault("substitutePath", [])
        subs.append({"from": "%s:\\" % drive.upper(), "to": "/mnt/%s/" % drive.lower()})
    return args


def read_msg(f):
    length = None
    while True:
        line = f.readline()
        if not line:
            return None
        line = line.strip()
        if not line:
            break
        k, _, v = line.decode("ascii").partition(":")
        if k.lower() == "content-length":
            length = int(v)
    return f.read(length) if length is not None else None


def write_msg(sock, body):
    sock.sendall(b"Content-Length: %d\r\n\r\n" % len(body) + body)


def client_to_dlv(cf, dlv):
    while True:
        body = read_msg(cf)
        if body is None:
            break
        msg = json.loads(body)
        if msg.get("type") == "request" and msg.get("command") == "launch":
            msg["arguments"] = rewrite_launch(msg.get("arguments") or {})
            body = json.dumps(msg).encode()
        write_msg(dlv, body)
    dlv.shutdown(socket.SHUT_WR)


def pipe_raw(src, dst):
    while True:
        data = src.recv(65536)
        if not data:
            break
        dst.sendall(data)
    try:
        dst.shutdown(socket.SHUT_WR)
    except OSError:
        pass


def main(argv):
    # argv: dap --listen 127.0.0.1:<port> [--headless] ...
    args = list(argv)
    listen = "127.0.0.1:0"
    if "--listen" in args:
        i = args.index("--listen")
        listen = args[i + 1]
        del args[i : i + 2]
    else:
        for i, a in enumerate(args):
            if a.startswith("--listen="):
                listen = a.split("=", 1)[1]
                del args[i]
                break
    host, port = listen.rsplit(":", 1)

    server = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    server.bind((host, int(port)))
    server.listen(1)

    probe = socket.socket()
    probe.bind(("127.0.0.1", 0))
    dlv_port = probe.getsockname()[1]
    probe.close()
    dlv_proc = subprocess.Popen(["dlv"] + args + ["--listen", "127.0.0.1:%d" % dlv_port])

    # Same message Delve prints; Zed's terminal shows it.
    print("DAP server listening at: %s:%s (proxy -> dlv :%d)" % (host, port, dlv_port), flush=True)

    client, _ = server.accept()
    server.close()
    for _ in range(100):
        try:
            dlv = socket.create_connection(("127.0.0.1", dlv_port))
            break
        except OSError:
            if dlv_proc.poll() is not None:
                sys.exit(dlv_proc.returncode or 1)
            threading.Event().wait(0.1)
    else:
        sys.exit("could not connect to dlv on port %d" % dlv_port)

    cf = client.makefile("rb")
    t1 = threading.Thread(target=client_to_dlv, args=(cf, dlv), daemon=True)
    t2 = threading.Thread(target=pipe_raw, args=(dlv, client), daemon=True)
    t1.start()
    t2.start()
    t2.join()
    try:
        dlv_proc.wait(timeout=10)
    except subprocess.TimeoutExpired:
        dlv_proc.terminate()
    sys.exit(dlv_proc.returncode or 0)


if __name__ == "__main__":
    main(sys.argv[1:])
