# Capture and play game previews

Use for recorded gameplay cards, attract loops and still variants. Open the real renderer with a known seed and isolated demonstration state. Drive it with legal inputs, include the result, pick a legible poster, and check the loop seam. Capturing must leave player saves and play counts alone.

Export locally during development. Record frame dimensions, count, ordering, duration or rate, style, source fingerprints and payload checksums. Normalize source paths and text line endings. Validate dimensions and the complete manifest before replacing good captures. The [courier export](../examples/courier/README.md) provides a small source-to-PNG example.

Display the poster immediately. Advance only visible cards at the intended rate, suspend while covered or unfocused, and bound concurrent decoding, uploads and retained decoded pixels. Protect visible sheets from eviction. Keep excess cards on posters when the viewport exceeds the budget. Compare cold loading, warm scrolling, tail stalls, retained memory and encoded size for the same viewport before changing resolution or encoding.

Review still, first, handoff and final frames at actual card size. Switch between still and animated modes, scroll rapidly, enter an item and return. Use [interaction testing](interaction-testing.md) for those navigation checks.
