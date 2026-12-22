"""Check the extracted package and trace a Linux import without model weights."""

import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path


def inventory(root, studio):
    binary = studio.resolve(strict=True)
    if not binary.is_relative_to(root) or not binary.is_file() or not os.access(binary, os.X_OK):
        sys.exit(f"Invalid Studio executable: {binary}")
    # Reject hidden helpers even if packaging stripped the execute bits.
    native = {"7f454c46", "feedface", "feedfacf", "cafebabe", "cafebabf"}
    for path in root.rglob("*"):
        if path.is_symlink():
            if path != studio:
                sys.exit(f"Unexpected link: {path}")
        elif path.is_file():
            with path.open("rb") as stream:
                magic = stream.read(4)
            code = magic.hex() in native or magic[::-1].hex() in native
            if path == binary:
                if not code:
                    sys.exit(f"Not a native executable: {path}")
            elif code or magic.startswith(b"#!") or path.stat().st_mode & 0o111:
                sys.exit(f"Unexpected executable: {path}")


def inspect(prefix, search, expected, control=False):
    logs = {p.suffix[1:]: p for p in prefix.parent.glob(prefix.name + ".*")}
    children, calls, libraries = set(), [], set()
    lookup = system_probe = False
    for log in logs.values():
        lines = log.read_text().splitlines()
        if not lines or not re.fullmatch(r"\+\+\+ (exited with \d+|killed by SIGTERM) \+\+\+", lines[-1]):
            sys.exit(f"Incomplete trace: {log}")
        for line in lines:
            if '"...' in line or "<unfinished" in line or "detached" in line:
                sys.exit(f"Incomplete event: {line}")
            fork = re.match(r"(?:clone3?|v?fork)\(.*\)\s+= ([1-9]\d*)$", line)
            if fork:
                children.add(fork[1])
            if line.startswith("execve"):
                call = re.fullmatch(r'execve\((".*?"), (\[.*\]), .*\)\s+= (0|-1 ENOENT .*)', line)
                if not call:
                    sys.exit(f"Unexpected launch: {line}")
                calls.append((json.loads(call[1]), json.loads(call[2]), call[3] == "0", lines[-1]))
            elif f'"{search}/' in line or re.search(r'"/(?:usr/(?:local/)?)?s?bin/|\bX_OK\b', line):
                name = "studio-missing" if control else "glxinfo"
                if f'"{search}/{name}"' in line and "ENOENT" in line:
                    lookup = True
                elif '"/usr/bin/glxinfo"' in line and prefix.name == "glx" and line.endswith("= 0"):
                    system_probe |= "X_OK" in line
                else:
                    sys.exit(f"Unexpected lookup: {line}")
            loaded = re.search(r" = \d+<([^>]+\.so(?:\.[\d.]+)?)>$", line)
            if loaded:
                libraries.add(Path(loaded[1]).name)
    if not children.issubset(logs) or len(logs) != len(children) + 1:
        sys.exit(f"Incomplete descendant trace: {prefix}")
    if system_probe != (prefix.name == "glx"):
        sys.exit("Missing system glxinfo lookup")
    if sorted(calls) != sorted(expected) or lookup != (control or prefix.name in ("glx", "egl")):
        sys.exit(f"Unexpected {prefix.name} trace: lookup={lookup}, calls={calls}")
    return libraries


def verify_linux(studio, version, work):
    search = work / "path"
    search.mkdir()
    (search / "true").symlink_to("/usr/bin/true")
    exited = "+++ exited with 0 +++"
    worker = str(Path(studio).resolve())
    check = ["--studio-worker", "check"]
    recordings = [str(work / name) for name in ("fern.wav", "moss.wav")]
    # The model check precedes decoding. No weights or media are needed.
    for path in recordings:
        Path(path).touch()

    def trace(label, args, gui=False):
        prefix = work / label
        env = {"HOME": str(work), "JIVE_STUDIO_ROOT": str(work), "PATH": str(search)}
        if gui:
            env.update(DISPLAY=os.environ["DISPLAY"], XAUTHORITY=os.environ["XAUTHORITY"],
                       LP_NUM_THREADS="2", GOMAXPROCS="2")
        if label == "glx":
            env["PATH"] += ":/usr/bin"
        command = ["/usr/bin/strace", "-ff", "-yy", "-s", "4096", "-e", "trace=%process,%file",
                   "-o", str(prefix), *args]
        if gui:
            # timeout signals the group. strace with -o stays until every tracee exits.
            command = ["/usr/bin/timeout", "-k", "5", "5", *command]
        result = subprocess.run(command, env=env, cwd=work, capture_output=True, text=True, timeout=30, check=False)
        if result.returncode != (124 if gui else 0) or "strace:" in result.stderr:
            sys.exit(f"{label} failed ({result.returncode}): {result.stderr}")
        return prefix, result.stdout

    control = ["/bin/sh", "-c", "command -v studio-missing; /studio-missing; /usr/bin/true"]
    prefix, _ = trace("controls", control)
    inspect(prefix, search, [(control[0], control, True, exited),
                            ("/studio-missing", ["/studio-missing"], False, "+++ exited with 127 +++"),
                            ("/usr/bin/true", ["/usr/bin/true"], True, exited)], control=True)
    for label, args in (("version", ["--version"]), ("worker", check)):
        prefix, output = trace(label, [studio, *args])
        inspect(prefix, search, [(studio, [studio, *args], True, exited)])
        if label == "version" and f"Version: {version}" not in output.splitlines():
            sys.exit(f"Unexpected version: {output}")
        if label == "worker" and not re.match(r"CrispASR [0-9]", output):
            sys.exit(f"Unexpected worker: {output}")
        print(output.strip())

    for label in ("glx", "egl"):
        prefix, _ = trace(label, [studio, *recordings], gui=True)
        sessions = work / "renders/prepared/sessions"
        created = re.findall(r'mkdir(?:at)?\(.*?"(' + re.escape(str(sessions)) + r'/\.preparing-\d+)"',
                             "\n".join(p.read_text() for p in work.glob(label + ".*")))
        if len(created) != 1:
            sys.exit(f"Expected one temporary session, found {created}")
        prepare = [worker, "--studio-worker", "prepare", "cohere", created[0], *recordings]
        expected = [(studio, [studio, *recordings], True, "+++ killed by SIGTERM +++"),
                    (worker, [worker, *check], True, exited),
                    (worker, prepare, True, "+++ exited with 3 +++")]
        if label == "glx":
            expected.append(("/usr/bin/glxinfo", ["glxinfo"], True, exited))
        libraries = inspect(prefix, search, expected)
        if not any(name.startswith(f"lib{label.upper()}.so") for name in libraries):
            sys.exit(f"Missing {label} loader evidence")
        print(f"{label}: {len(libraries)} libraries, worker check and missing weights verified,",
              "/usr/bin/glxinfo (no arguments)" if label == "glx" else "glxinfo not found")


if __name__ == "__main__":
    root, studio = map(Path, sys.argv[1:3])
    inventory(root.resolve(), studio.parent.resolve() / studio.name)
    if sys.platform == "linux":
        with tempfile.TemporaryDirectory() as work:
            verify_linux(str(studio.absolute()), sys.argv[3], Path(work))
