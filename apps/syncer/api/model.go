package main

import (
	"fmt"
	"regexp"
	"strings"
)

// License states of a model. Stored exactly like this in the database.
const (
	LicCOM    = "Com"    // the source says the printed pieces may be sold (was COM)
	LicNotCOM = "NotCom" // the source forbids it, or the model shows a brand / character (was NOT_COM)
	LicNotSet = "NotSet" // nothing is said about it (was Not_Set)
)

// Vortex Code: vtx<source>-<category:03d>-<number:03d>. Example: vtx1-003-012.
// source = source code (no padding), category = generic category code, number = consecutive inside
// the category (shared by all sources). Category and number are zero-padded to 3 digits.
func formatVortexCode(source, category, number int) string {
	return fmt.Sprintf("vtx%d-%03d-%03d", source, category, number)
}

// publiclyVisible is the rule of the public site. The manual enabled switches (model, category,
// catalog row) win over everything: a disabled item is never public, whatever its license.
// Only among enabled items the license matters (the show settings pick which licenses; Com only by default) and the model must be active.
func publiclyVisible(show ShowSettings, license, status string, modelEnabled, catalogEnabled, categoryEnabled bool) bool {
	return modelEnabled && catalogEnabled && categoryEnabled && status == "active" && show[license]
}

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "ã", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "õ", "o", "ô", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ñ", "n", "ç", "c",
)

var spaces = regexp.MustCompile(`\s+`)
var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// normKey is the comparison key of a name or a category: lower case, no accents, single spaces.
// "Existing model" means the same (source, category key, name key).
func normKey(s string) string {
	s = accents.Replace(strings.ToLower(strings.TrimSpace(s)))
	return spaces.ReplaceAllString(s, " ")
}

func slugify(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(normKey(s), "-"), "-")
}

// RawModel is what a source adapter returns for one model.
type RawModel struct {
	Category string         `json:"category"`
	Name     string         `json:"name"`
	Ref      string         `json:"ref,omitempty"`     // id of the model inside the source
	License  string         `json:"license,omitempty"` // Com, NotCom or empty (not said)
	Evidence string         `json:"licenseEvidence,omitempty"`
	STLURL   string         `json:"stlUrl,omitempty"`
	ImageURL string         `json:"imageUrl,omitempty"`
	PageURL  string         `json:"pageUrl,omitempty"`
	Extra    map[string]any `json:"extra,omitempty"`
}

var brandCats = map[string]bool{
	"pokemon": true, "dragon ball": true, "marvel": true, "mario": true, "one piece": true, "disney": true, "dc": true,
	"star wars": true, "naruto": true, "sonic": true, "minecraft": true, "harry potter": true, "stlflix": true,
	"superheroes": true, "anime": true, "videojuegos": true, "stranger things": true, "zelda": true, "fortnite": true,
	"hello kitty": true, "simpsons": true, "spiderman": true,
}

var brandWords = regexp.MustCompile(`\b(gta|dragon ball|goku|vegeta|gohan|saiyan|roshi|marvel|iron man|spider-?man|batman|superman|joker|pokemon|pikachu|mario|luigi|zelda|sonic|naruto|one piece|luffy|disney|mickey|minnie|frozen|rapunzel|star wars|yoda|vader|harry potter|minecraft|bugs bunny|looney|simpsons?|stitch|hello kitty|fortnite|among us|barbie|transformers|lego|nintendo|playstation|the last of us|shrek|minions?|garfield|hulk|pantera rosa|el chavo)\b`)

// classify decides the license state. An explicit statement of the source wins; without one,
// brands and characters are NotCom (Pablo's rule: hidden from the site, still available on request);
// everything else stays NotSet.
func classify(r RawModel) (state, evidence string) {
	// Case-insensitive, ignoring '-' and '_': COM, Com, not_com, NotCom, NOT-COM all work.
	switch strings.ToLower(strings.NewReplacer("-", "", "_", "", " ", "").Replace(r.License)) {
	case "com":
		return LicCOM, r.Evidence
	case "notcom":
		return LicNotCOM, r.Evidence
	}
	if brandCats[normKey(r.Category)] || brandWords.MatchString(normKey(r.Name)) {
		return LicNotCOM, "brand or character (keyword rule)"
	}
	return LicNotSet, ""
}
