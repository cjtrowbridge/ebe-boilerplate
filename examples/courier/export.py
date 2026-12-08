"""Export the editable courier as one compact, deterministic Ebitengine sheet."""
from pathlib import Path
import binascii
import hashlib
import json
import struct
import xml.etree.ElementTree as ET
import zlib

from entities import create

ROOT = Path(__file__).resolve().parent
CELL = 64
FRAMES = 12
SVG = "{http://www.w3.org/2000/svg}"


def layers(source):
    root = ET.fromstring(source)
    if root.tag != SVG + "svg" or root.attrib != {"viewBox": "0 0 20 24"}:
        raise ValueError("Expected a 20 by 24 SVG canvas")
    result = {}
    for group in root:
        if group.tag != SVG + "g" or set(group.attrib) != {"id", "fill"}:
            raise ValueError("Use named groups with a solid fill")
        name = group.attrib["id"]
        if name in result:
            raise ValueError(f"Duplicate group {name}")
        fill = bytes.fromhex(group.attrib["fill"].removeprefix("#"))
        if len(fill) != 3:
            raise ValueError("Expected an RGB fill")
        boxes = []
        for rect in group:
            attrs = ("x", "y", "width", "height")
            if rect.tag != SVG + "rect" or set(rect.attrib) != set(attrs) or len(rect):
                raise ValueError("Only integer rectangles are supported")
            x, y, w, h = (int(rect.attrib[k]) for k in attrs)
            if min(x, y) < 0 or min(w, h) < 1 or x+w > 20 or y+h > 24:
                raise ValueError(f"Rectangle outside template in {name}")
            boxes.append((x, y, w, h))
        result[name] = (fill, boxes)
    required = {"coat", "mark", "arm", "far-leg", "near-leg", "parcel", "tape"}
    if not required <= result.keys():
        raise ValueError("Missing an animated or identity layer")
    return result


def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", binascii.crc32(kind + data))


def png(rows):
    header = struct.pack(">IIBBBBB", len(rows[0])//3, len(rows), 8, 2, 0, 0, 0)
    raw = b"".join(b"\0" + row for row in rows)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b"")


def render(art, person, phase):
    """A parcel goes from the left counter to the hand, then the right counter."""
    rows = [bytearray(bytes.fromhex("f3e9d6") * CELL) for _ in range(CELL)]

    def box(x, y, w, h, ink):
        for row in rows[y:y+h]:
            row[x*3:(x+w)*3] = ink*w

    travel = (0, 0, 0, 4, 11, 18, 25, 28, 28, 21, 14, 7)[phase]
    x, y = 5+travel, 26
    for counter in (18, 49):
        box(counter, 47, 9, 3, bytes.fromhex("937257"))
    box(0, 50, CELL, 1, bytes.fromhex("937257"))
    carrying = 2 <= phase <= 7
    for name, (ink, rects) in art.items():
        dx, dy = x, y
        if name in ("parcel", "tape"):
            dx, dy = (x+14, y+12) if carrying else ((49, 41) if phase >= 8 else (18, 41))
        elif name == "coat":
            ink = bytes.fromhex(person["coat"][1:])
        elif name == "mark":
            dy += person["stripe"]
        elif name == "arm" and carrying:
            dx += 1
            dy -= 1
        elif name in ("far-leg", "near-leg") and travel and phase % 2:
            dx += 1 if name == "near-leg" else -1
        for bx, by, w, h in rects:
            box(dx+bx, dy+by, w, h, ink)
    return rows


def roster():
    people = []
    for entity_id in (1, 2, 3, 4):
        people.append(create("harbor", entity_id, people))
    return people


def sheet_rows(art, people):
    sheet = []
    for person in people:
        frames = [render(art, person, phase) for phase in range(FRAMES)]
        sheet.extend(b"".join(frame[y] for frame in frames) for y in range(CELL))
    return sheet


def export():
    source = (ROOT/"courier.svg").read_bytes()
    art = layers(source)
    people = roster()
    sheet = sheet_rows(art, people)
    data = png(sheet)
    (ROOT/"sheet.png").write_bytes(data)
    (ROOT/"poster.png").write_bytes(png(render(art, people[0], 4)))
    recipe = (ROOT/"export.py").read_bytes().replace(b"\r\n", b"\n")
    recipe += (ROOT/"entities.py").read_bytes().replace(b"\r\n", b"\n")
    manifest = {"version": 1, "cell": CELL, "frames": FRAMES, "fps": 4, "entities": people,
                "source_sha256": hashlib.sha256(source.replace(b"\r\n", b"\n")+recipe).hexdigest(),
                "sheet_sha256": hashlib.sha256(data).hexdigest(),
                "poster_sha256": hashlib.sha256((ROOT/"poster.png").read_bytes()).hexdigest()}
    (ROOT/"manifest.json").write_text(json.dumps(manifest, indent=2)+"\n", encoding="utf-8")


if __name__ == "__main__":
    export()
