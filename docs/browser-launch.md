# Run a built WASM app locally

From a configured fork run the canonical build. Run `python3 scripts/serve_web.py` and open the printed loopback address. The launcher stages the verified-path WASM file with the Go installation’s matching wasm_exec.js and an HTML host in a temporary directory. Use the same Go toolchain for building and serving. Stop with Ctrl+C. To test the optional HTML chat fixture, serve the project root with `python3 -m http.server 8000 --bind 127.0.0.1` and open `/examples/chat/`.
