package deathknight

import (
	"os"
	"regexp"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// Glyph of Army of the Dead (Whitemane 2026-11-23): a new minor glyph, item 1401731, client glyph 917, spell 9251217.
// The sim has no ghoul taunt, so the glyph changes no result; it must exist so that a Death Knight who uses it
// can be imported: by name (the legacy export) the importer throws on an unknown glyph, by spell id it drops it.
func TestWhitemaneGlyphOfArmyOfTheDead(t *testing.T) {
	if proto.DeathknightMinorGlyph_GlyphOfArmyOfTheDead != 1401731 {
		t.Errorf("minor glyph id %d, want the glyph item 1401731", proto.DeathknightMinorGlyph_GlyphOfArmyOfTheDead)
	}

	db, err := os.ReadFile("../../assets/database/db.json")
	if err != nil {
		t.Fatalf("read db.json: %v", err)
	}
	if !regexp.MustCompile(`\{"itemId":1401731,"spellId":9251217\}`).Match(db) {
		t.Errorf("db.json glyphIds: no entry for item 1401731 with spell 9251217 (import by spell id)")
	}

	ui, err := os.ReadFile("../../ui/core/talents/deathknight.ts")
	if err != nil {
		t.Fatalf("read deathknight.ts: %v", err)
	}
	if !regexp.MustCompile(`\[DeathknightMinorGlyph\.GlyphOfArmyOfTheDead\]: \{\s*name: 'Glyph of Army of the Dead',`).Match(ui) {
		t.Errorf("deathknight.ts: no minor glyph entry named 'Glyph of Army of the Dead' (import by name)")
	}
}
