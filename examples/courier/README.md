# Parcel couriers

Change the coat or sleeve rectangles in [courier.svg](courier.svg), then run `python3 examples/courier/export.py` from the project root. Compare [the sheet](sheet.png) before and after. Each row is one courier. Columns show pickup, movement, handoff and return. The final delivered parcel is the end of one example delivery. The loop begins a new delivery with a new parcel at the source.

To play in a disposable configured fork, replace its demo in `cmd/app` with this directory’s `main.go`, `manifest.json` and `sheet.png`. Run the ordinary build and launch. Right arrow or a tap changes individual; Space pauses. An app shipping a recording needs only its chosen payload. The default EBE application imports none of this example.

The [entity factory](entities.py) mints permanent IDs, unique display names, coats and stripe positions using separate seeded choices. The exporter records resolved traits in the manifest. Keep those records in a saved game and persist player renames. The four rows demonstrate one world seed. Run `python3 -m unittest discover -s examples/courier` for collision, reload and rendering checks. For larger generated populations and renameable characters, follow [entity templates](../../docs/entity-templates.md).
