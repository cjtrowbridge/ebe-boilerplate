import hashlib
import json
import unittest
from unittest.mock import patch

import entities
import export


class CourierTests(unittest.TestCase):
    def test_new_trait_and_renamed_entities_survive_reload(self):
        first = entities.create(42, 10, [])
        first["name"] = "François"
        saved = json.dumps([first])
        loaded = json.loads(saved)
        entities.choose(42, 10, "hat", ("flat", "peaked"))
        loaded.append(entities.create(42, 11, loaded))
        self.assertEqual(loaded[0], first)
        self.assertNotEqual(loaded[0]["id"], loaded[1]["id"])

    def test_full_name_pool(self):
        with patch.object(entities, "GIVEN", ("Alder",)), patch.object(entities, "FAMILY", ("Reed",)):
            roster = []
            for i in range(3):
                roster.append(entities.create(42, i, roster))
        self.assertEqual([r["name"] for r in roster], ["Alder Reed", "Alder Reed 2", "Alder Reed 3"])

    def test_checked_sheet_matches_renderer(self):
        root = export.ROOT
        spec = json.loads((root/"manifest.json").read_text())
        art = export.layers((root/"courier.svg").read_bytes())
        rows = export.sheet_rows(art, export.roster())
        self.assertEqual(hashlib.sha256(export.png(rows)).hexdigest(), spec["sheet_sha256"])
        self.assertEqual(export.png(rows), (root/"sheet.png").read_bytes())
        self.assertEqual(export.png(export.render(art, export.roster()[0], 4)), (root/"poster.png").read_bytes())
        self.assertEqual(spec["entities"], export.roster())
