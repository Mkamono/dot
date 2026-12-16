#!/usr/bin/python3
"""Run one new local task, then open its exact ChatGPT desktop conversation."""
import json
from pathlib import Path
import subprocess
import sys
from uuid import UUID


def main():
    folder = Path(sys.argv[1] if len(sys.argv) > 1 else "~/Documents/Codex/Rayvy").expanduser()
    folder.mkdir(parents=True, exist_ok=True)
    cli = Path.home() / ".local/share/mise/installs/codex/latest/bin/codex"
    thread = None
    completed = False
    # Opening before the CLI finishes can leave the desktop showing an empty thread.
    with subprocess.Popen(
        [str(cli), "exec", "--json", "--skip-git-repo-check", "--sandbox", "workspace-write", "-"],
        cwd=folder, stdin=sys.stdin.buffer, stdout=subprocess.PIPE,
    ) as task:
        for line in task.stdout:
            event = json.loads(line)
            if event.get("type") == "thread.started":
                thread = UUID(event["thread_id"])
            elif event.get("type") == "turn.completed":
                completed = True
        status = task.wait()
    if thread is None:
        return 1
    opened = subprocess.call(["/usr/bin/open", "-b", "com.openai.codex", f"codex://threads/{thread}"])
    return status or opened or int(not completed)


if __name__ == "__main__":
    sys.exit(main())
