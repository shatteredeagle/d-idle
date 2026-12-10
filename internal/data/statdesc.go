package data

import (
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

// statFallbacks counts the property lines worded by the generic fallback ("Unknown property ...") since the process started.
var statFallbacks atomic.Int64

// StatFallbacks is how many property lines had no wording and were shown by the generic fallback line instead (each one is also
// logged at debug level), so a gap in the descfunc table is visible instead of a silently shorter tooltip.
func StatFallbacks() int64 { return statFallbacks.Load() }

// StatLines words an item's property list, d2d's "stat:param:value;..." (value as the game keeps it), with the game's own
// itemstatcost columns (descpriority, descfunc, descval, descstrpos/neg, descstr2) and string table, the way the item
// tooltip does. One function for every page that shows an item's properties (the Vault page uses it).
//
// S: the descfunc meanings are the community table of itemstatcost.txt (1-5, 12 plain and percent forms; 6-10 the same with
// a per-level value; 13 class skills, 14 skill tabs, 15 chance to cast, 16 aura, 19 a printf string, 20 and 21 negated, 24
// charges, 27 and 28 one skill), plus the grouped lines the game builds out of several stats (All Resistances, the damage
// ranges, poison over time). U: the string KEYS of the grouped lines and of 13 and 14 were not read from a real install here.
// A stat or a descfunc this file does not know is never worded by guess: it gets the plain line "Unknown property <name>: <value>"
// (counted by StatFallbacks, logged at debug), so the tooltip never looks complete when it is not. A zero value is not shown.
func (db *DB) StatLines(props string) []string {
	type ent struct {
		s          *StatCost
		param, val int
		used       bool
	}
	var ents []*ent
	var unknown []string
	byName := map[string]*ent{}
	for _, p := range strings.Split(props, ";") {
		f := strings.Split(p, ":")
		if len(f) != 3 {
			continue
		}
		id, e1 := strconv.Atoi(f[0])
		par, e2 := strconv.Atoi(f[1])
		val, e3 := strconv.Atoi(f[2])
		if e1 != nil || e2 != nil || e3 != nil {
			continue
		}
		// A zero value is never rolled; dropped so no line reads "+0 to Life".
		if val == 0 {
			continue
		}
		s := db.StatByID(id)
		if s == nil {
			unknown = append(unknown, fmt.Sprintf("Unknown property %d: %d", id, val))
			continue
		}
		// No ValShift undo: the list comes from the save reader (item.decode), whose life and mana are already in whole
		// points (S: fixtures "7:0:20" = +20 Life); shifting by 8 turned every value below 256 into 0.
		e := &ent{s: s, param: par, val: val}
		ents = append(ents, e)
		if _, dup := byName[lc(s.Name)]; !dup {
			byName[lc(s.Name)] = e
		}
	}
	type line struct {
		prio int
		text string
	}
	var out []line
	add := func(prio int, t string) {
		if t != "" {
			out = append(out, line{prio, t})
		}
	}
	str := func(key string) string {
		v, ok := db.Str(key)
		if !ok {
			return ""
		}
		return strings.TrimSpace(CleanString(v))
	}

	// the lines the game builds from several stats
	if r := [4]*ent{byName["fireresist"], byName["lightresist"], byName["coldresist"], byName["poisonresist"]}; r[0] != nil && r[1] != nil && r[2] != nil && r[3] != nil &&
		r[0].val == r[1].val && r[1].val == r[2].val && r[2].val == r[3].val {
		if s := str("strModAllResistances"); s != "" {
			// the install's string already holds the value ("All Resistances +%d"); a string without a verb gets it appended
			t, ok := gfmt(s, r[0].val)
			if !ok {
				t = s + " " + signedInt(r[0].val)
			}
			add(r[0].s.DescPriority, t)
			for _, e := range r {
				e.used = true
			}
		}
	}
	for _, g := range [][4]string{
		{"mindamage", "maxdamage", "strModMinDamageRange", "strModMinDamage"},
		{"firemindam", "firemaxdam", "strModFireDamageRange", "strModFireDamage"},
		{"lightmindam", "lightmaxdam", "strModLightningDamageRange", "strModLightningDamage"},
		{"coldmindam", "coldmaxdam", "strModColdDamageRange", "strModColdDamage"},
		{"magicmindam", "magicmaxdam", "strModMagicDamageRange", "strModMagicDamage"},
	} {
		lo, hi := byName[g[0]], byName[g[1]]
		if lo == nil || hi == nil {
			continue
		}
		var t string
		if lo.val == hi.val {
			t, _ = gfmt(str(g[3]), lo.val)
		}
		if t == "" {
			t, _ = gfmt(str(g[2]), lo.val, hi.val)
		}
		if t != "" {
			add(lo.s.DescPriority, t)
			lo.used, hi.used = true, true
		}
	}
	if lo, hi, ln := byName["poisonmindam"], byName["poisonmaxdam"], byName["poisonlength"]; lo != nil && hi != nil && ln != nil && ln.val > 0 {
		// the stored value is damage per frame times 256; the length is in frames (25 a second)
		if t, ok := gfmt(str("strModPoisonDamage"), (lo.val*ln.val+hi.val*ln.val)/512, ln.val/25); ok {
			add(lo.s.DescPriority, t)
			lo.used, hi.used, ln.used = true, true, true
		}
	}

	for _, e := range ents {
		if e.used || e.s.DescFunc == 0 {
			continue
		}
		if t := db.statLine(e.s, e.param, e.val, str); t != "" {
			add(e.s.DescPriority, t)
		} else {
			unknown = append(unknown, fmt.Sprintf("Unknown property %s: %d", e.s.Name, e.val))
		}
	}
	for _, u := range unknown {
		statFallbacks.Add(1)
		slog.Debug("statdesc: no wording for a property line", "line", u)
		add(-1, u)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].prio > out[j].prio })
	lines := make([]string, 0, len(out))
	seen := map[string]bool{}
	for _, l := range out {
		// the same stat listed twice (an item property and an affix) words to one identical line; show it once
		if !seen[l.text] {
			seen[l.text] = true
			lines = append(lines, l.text)
		}
	}
	return lines
}

// statLine words one stat; "" when the function or its data is not known.
func (db *DB) statLine(s *StatCost, param, val int, str func(string) string) string {
	key := s.DescStrPos
	if val < 0 && s.DescStrNeg != "" {
		key = s.DescStrNeg
	}
	text := str(key)
	if text == "" && s.DescFunc != 27 && s.DescFunc != 28 { // those two build the line in code, the table has no string
		return ""
	}
	// Some installs' strings are printf formats that already hold the value ("+%d magic damage"): the format is filled once and
	// the number is not added a second time.
	if hasVerb(text) {
		switch s.DescFunc {
		case 1, 2, 3, 4, 12:
			if t, ok := gfmt(text, val); ok {
				return t
			}
			return ""
		case 20, 21:
			if t, ok := gfmt(text, -val); ok {
				return t
			}
			return ""
		}
	}
	with := func(v string) string { // descval: 0 no value, 1 value first, 2 value after the text
		switch s.DescVal {
		case 0:
			return text
		case 2:
			return text + " " + v
		}
		return v + " " + text
	}
	skill := func(id int) string {
		if sk := db.SkillByID(id); sk != nil && sk.Name != "" {
			return sk.Name
		}
		return ""
	}
	switch s.DescFunc {
	case 1, 12:
		return with(signedInt(val))
	case 2:
		return with(strconv.Itoa(val) + "%")
	case 3:
		return with(strconv.Itoa(val))
	case 4:
		return with(signedInt(val) + "%")
	case 5:
		return with(strconv.Itoa(val*100/128) + "%")
	case 6, 7, 8, 9, 10: // per character level: the value is in eighths per level (S); the game shows the value for the hero's level and
		// tags it with descstr2 ("(Based on Character Level)"); a vaulted item has no hero level, so the rate is shown with the same tag
		per := strconv.FormatFloat(float64(val)/8, 'f', -1, 64)
		if s.DescFunc == 10 {
			per = strconv.FormatFloat(float64(val*100/128)/8, 'f', -1, 64)
		}
		if s.DescFunc == 6 || s.DescFunc == 8 {
			per = "+" + per
		}
		if s.DescFunc >= 7 && s.DescFunc != 9 {
			per += "%"
		}
		out := with(per) + " per level"
		if tag := str(s.DescStr2); tag != "" {
			out += " " + tag
		}
		return out
	case 13: // class skill levels: the param is the class id, the string is charstats StrAllSkills of that class
		if c := db.classByID(param); c != nil {
			if cs := str(c.StrAllSkills); cs != "" {
				return signedInt(val) + " " + cs
			}
		}
	case 14: // skill tab: param is tab + 8 * class (U), the string is charstats StrSkillTab1..3 of that class and holds the %d
		if c := db.classByID(param >> 3); c != nil && param&7 < 3 {
			if t, ok := gfmt(str(c.StrSkillTab[param&7]), val); ok {
				return t
			}
		}
	case 15: // chance to cast: param is skill*64 + level
		if n := skill(param >> 6); n != "" {
			if t, ok := gfmt(text, val, param&63, n); ok {
				return t
			}
		}
	case 16: // aura on the item
		if n := skill(param); n != "" {
			if t, ok := gfmt(text, val, n); ok {
				return t
			}
		}
	case 19: // the string is itself a format for the value
		if t, ok := gfmt(text, val); ok {
			return t
		}
	case 17, 18: // by time of day: the plain (17) or percent (18) line plus the period tag, param = the period
		tag := str(timeOfDayKey(param))
		if tag == "" {
			return ""
		}
		v := signedInt(val)
		if s.DescFunc == 18 {
			v += "%"
		}
		return with(v) + " " + tag
	case 20:
		return with(strconv.Itoa(-val) + "%")
	case 21:
		return with(strconv.Itoa(-val))
	case 11: // repair: the value is a percent of one durability point per second
		if val > 0 {
			if t, ok := gfmt(str("ModStre9u"), 1, (100+val-1)/val); ok {
				return t
			}
		}
	case 22: // damage or attack rating versus a monster type: param is the montype.txt row (U: sign and percent)
		if param >= 0 && param < len(db.MonTypeNames) {
			n := db.MonTypeNames[param]
			if strings.HasPrefix(n, "=") { // a literal type name, not a string key
				n = n[1:]
			} else {
				n = str(n)
			}
			if n != "" {
				return signedInt(val) + "% " + text + " " + n
			}
		}
	case 23: // reanimate: param is the monster class id (U: percent form)
		if m := db.MonsterByClassID(param); m != nil && m.Name != "" {
			return strconv.Itoa(val) + "% " + text + " " + m.Name
		}
	case 24: // charges: param is skill*64 + level, value is current + 256 * maximum; text is the "(%d/%d Charges)" tail
		if n := skill(param >> 6); n != "" {
			if t, ok := gfmt(text, val&255, val>>8); ok {
				return fmt.Sprintf("Level %d %s %s", param&63, n, t)
			}
		}
	case 27, 28: // +N to one skill; 27 adds the owner class as "(<Class> Only)"
		sk := db.SkillByID(param)
		if sk == nil || sk.Name == "" {
			return ""
		}
		out := signedInt(val) + " to " + sk.Name
		if s.DescFunc == 27 {
			// a skill no class owns has no "(<Class> Only)" tail
			if c := db.ClassByCode(sk.Class); c != nil {
				if co := str(c.StrClassOnly); co != "" {
					out += " " + co
				}
			}
		}
		return out
	}
	return ""
}

// timeOfDayKey is the string-table key of the tag the game puts after a by-time-of-day line. S: the four tags are the strings
// ModStre9d..g ("(Increases During Nighttime)", "...Daytime", "Near Dawn", "Near Dusk"); the only rows that use the stats
// in the real tables are of Sunlight (param 0) and of Dawn (param 3), so 0 = day and 3 = dawn are read from data (V); U: 1 = dusk
// and 2 = night follow the day cycle, no row carries them. Any other param has no tag and falls to the generic line.
func timeOfDayKey(param int) string {
	switch param {
	case 0:
		return "ModStre9e"
	case 1:
		return "ModStre9g"
	case 2:
		return "ModStre9d"
	case 3:
		return "ModStre9f"
	}
	return ""
}

// ClassByCode finds a class by its three-letter skills.txt code, nil when unknown.
func (db *DB) ClassByCode(code string) *CharClass {
	for _, c := range db.Classes {
		if code != "" && c.Code == code {
			return c
		}
	}
	return nil
}

// classByID finds a class by its charstats row index, nil when unknown.
func (db *DB) classByID(id int) *CharClass {
	for _, c := range db.Classes {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// hasVerb reports whether a string-table entry holds a printf verb (a % that is not %%).
func hasVerb(f string) bool {
	for i := 0; i+1 < len(f); i++ {
		if f[i] == '%' {
			if f[i+1] == '%' {
				i++
				continue
			}
			return true
		}
	}
	return false
}

func signedInt(v int) string {
	if v >= 0 {
		return fmt.Sprintf("+%d", v)
	}
	return strconv.Itoa(v)
}

// gfmt fills a string-table format (%d, %+d, %s, %%) in order; ok is false when the verbs do not fit the arguments, so a
// string the table does not word the way we assume is dropped instead of printed half filled.
func gfmt(f string, args ...any) (string, bool) {
	if f == "" {
		return "", false
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			b.WriteByte(f[i])
			continue
		}
		i++
		plus := false
		if i < len(f) && f[i] == '+' {
			plus = true
			i++
		}
		if i >= len(f) {
			return "", false
		}
		switch f[i] {
		case '%':
			b.WriteByte('%')
		case 'd', 'i':
			v, ok := argAt(args, n).(int)
			if !ok {
				return "", false
			}
			if plus {
				b.WriteString(signedInt(v))
			} else {
				b.WriteString(strconv.Itoa(v))
			}
			n++
		case 's':
			v, ok := argAt(args, n).(string)
			if !ok {
				return "", false
			}
			b.WriteString(v)
			n++
		default:
			return "", false
		}
	}
	return b.String(), n == len(args)
}

func argAt(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return nil
}
