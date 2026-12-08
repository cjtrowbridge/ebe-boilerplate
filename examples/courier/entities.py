"""Mint a small named roster. Persist these records in a fork with saved entities."""
import hashlib

COATS = ("#296a73", "#bd604a", "#775d97", "#717743")
GIVEN = ("Alder", "Rowan", "Cedar", "Willow")
FAMILY = ("Reed", "Lane", "Hart", "Lake")


def choose(world, entity_id, trait, choices):
    key = f"v1/{world}/{entity_id}/{trait}".encode()
    value = int.from_bytes(hashlib.sha256(key).digest()[:4], "big")
    return choices[value % len(choices)]


def create(world, entity_id, existing):
    if any(entity["id"] == entity_id for entity in existing):
        raise ValueError("Repeated permanent entity ID")
    base = choose(world, entity_id, "given", GIVEN) + " " + choose(world, entity_id, "family", FAMILY)
    names = {entity["name"] for entity in existing}
    name = base
    suffix = 2
    while name in names:
        name = f"{base} {suffix}"
        suffix += 1
    return {"id": entity_id, "name": name, "coat": choose(world, entity_id, "coat", COATS),
            "stripe": choose(world, entity_id, "stripe", (0, 1, 2))}
