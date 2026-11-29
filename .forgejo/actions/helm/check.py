#!/usr/bin/env python3
import os, subprocess, sys, tempfile, pathlib

def installer(path):
    start = None
    for line in pathlib.Path(path).read_text().splitlines():
        if line == "    - shell: bash":
            start = []
        elif start is not None:
            start.append(line)
    if start is None:
        return []
    return [l[8:] for l in start if l.startswith("        ")]

actions, argv, it = [], [], iter(sys.argv[1:])
for a in it:
    if a == "--":
        argv = list(it)
        break
    actions.append(a)

tmp = tempfile.mkdtemp()
path_file = pathlib.Path(tmp, "path")
path_file.write_text("")
env = dict(os.environ, RUNNER_TEMP=tmp, GITHUB_PATH=str(path_file))
shim = pathlib.Path(tmp, "jq")
shim.write_text("#!/bin/sh\n")
shim.chmod(0o755)
env["PATH"] = f"{tmp}:{env['PATH']}"

for a in actions:
    script = installer(f".forgejo/actions/{a}/action.yml")
    if not script:
        sys.exit(f"{a}: no install script")
    subprocess.run(["bash", "-ec", "\n".join(script)], env=env, check=True)
    env["PATH"] = ":".join(path_file.read_text().split() + [env["PATH"]])
    print(f"+ {a}", file=sys.stderr)

sys.exit(subprocess.run(argv, env=env).returncode)
