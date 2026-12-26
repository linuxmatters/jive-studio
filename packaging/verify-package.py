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
    cut_clones = 0
    for log in logs.values():
        lines = log.read_text().splitlines()
        if not lines or not re.fullmatch(r"\+\+\+ (exited with \d+|killed by SIGTERM) \+\+\+", lines[-1]):
            sys.exit(f"Incomplete trace: {log}")
        # Stopping Studio can cut off the last call of a thread. A cut-off execve
        # still fails below.
        stopped = len(lines) - 2 if "SIGTERM" in lines[-1] else -1
        for i, line in enumerate(lines):
            if '"...' in line or "detached" in line or ("<unfinished" in line and i != stopped):
                sys.exit(f"Incomplete event: {line}")
            if "<unfinished" in line and line.startswith("clone"):
                cut_clones += 1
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
    # A cut-off clone can start a thread without reporting its number.
    if not children.issubset(logs) or not 0 <= len(logs) - len(children) - 1 <= cut_clones:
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
    recordings = [str(work / name) for name in ("fern.wav", "moss.wav")]
    # The model check precedes decoding. No weights or media are needed.
    for path in recordings:
        Path(path).touch()
    prepare = ["--studio-worker", "prepare", "cohere", "en", str(work / "prepared"), *recordings]

    def trace(label, args, gui=False, code=0):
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
        if result.returncode != (124 if gui else code) or "strace:" in result.stderr:
            sys.exit(f"{label} failed ({result.returncode}): {result.stderr}")
        return prefix, result.stdout

    control = ["/bin/sh", "-c", "command -v studio-missing; /studio-missing; /usr/bin/true"]
    prefix, _ = trace("controls", control)
    inspect(prefix, search, [(control[0], control, True, exited),
                            ("/studio-missing", ["/studio-missing"], False, "+++ exited with 127 +++"),
                            ("/usr/bin/true", ["/usr/bin/true"], True, exited)], control=True)
    # Exit status 3 reports a missing model.
    for label, args, code in (("version", ["--version"], 0), ("worker", ["--studio-worker", "check"], 0),
                              ("prepare", prepare, 3)):
        prefix, output = trace(label, [studio, *args], code=code)
        inspect(prefix, search, [(studio, [studio, *args], True, f"+++ exited with {code} +++")])
        if label == "version" and f"Version: {version}" not in output.splitlines():
            sys.exit(f"Unexpected version: {output}")
        if label == "worker" and not re.match(r"CrispASR [0-9]", output):
            sys.exit(f"Unexpected worker: {output}")
        print(output.strip())

    for label in ("glx", "egl"):
        prefix, _ = trace(label, [studio, *recordings], gui=True)
        # New project opens with the recordings. Nothing is prepared before Create project.
        expected = [(studio, [studio, *recordings], True, "+++ killed by SIGTERM +++")]
        if label == "glx":
            expected.append(("/usr/bin/glxinfo", ["glxinfo"], True, exited))
        libraries = inspect(prefix, search, expected)
        if not any(name.startswith(f"lib{label.upper()}.so") for name in libraries):
            sys.exit(f"Missing {label} loader evidence")
        print(f"{label}: {len(libraries)} libraries,",
              "/usr/bin/glxinfo (no arguments)" if label == "glx" else "glxinfo not found")


if __name__ == "__main__":
    root, studio = map(Path, sys.argv[1:3])
    inventory(root.resolve(), studio.parent.resolve() / studio.name)
    if sys.platform == "linux":
        with tempfile.TemporaryDirectory() as work:
            verify_linux(str(studio.absolute()), sys.argv[3], Path(work))
