"""Serve the configured project's built app and Go runtime on loopback."""
import functools
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import shutil
import subprocess
import tempfile

import build


def main():
    wasm = build.RELEASE_DIR / "js/wasm/app/latest.wasm"
    if not wasm.is_file():
        raise SystemExit("Build the configured project with scripts/build.py first.")
    goroot = subprocess.check_output([build._detect_go_toolchain(), "env", "GOROOT"],
                                     env=build._go_environment(), text=True).strip()
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        shutil.copyfile(wasm, root/"app.wasm")
        shutil.copyfile(Path(goroot)/"lib/wasm/wasm_exec.js", root/"wasm_exec.js")
        (root/"index.html").write_text("""<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
<style>body{margin:0}</style><script src="wasm_exec.js"></script><script>
const go=new Go(); WebAssembly.instantiateStreaming(fetch("app.wasm"),go.importObject)
.then(r=>go.run(r.instance)).catch(e=>document.body.textContent=String(e));</script>""")
        handler = functools.partial(SimpleHTTPRequestHandler, directory=temp)
        with ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
            print(f"http://127.0.0.1:{server.server_port}/", flush=True)
            try:
                server.serve_forever()
            except KeyboardInterrupt:
                pass


if __name__ == "__main__":
    main()
