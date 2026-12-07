package main

import (
	"encoding/json"
	"strings"

	"d2lod-bot/internal/plandata"
)

// areaTable is id -> name and act from the plan data; the ledger and the walk report share it.
type areaInfo struct {
	Name string
	Act  int
	Town bool
}

var areaByID = map[int]areaInfo{}
var areaByName = map[string]int{}

func normName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.ReplaceAll(s, " level ", " ")
}

func init() {
	var f struct {
		Areas []struct {
			ID   int
			Name string
			Act  int
			Town bool
		}
	}
	b, err := plandata.FS.ReadFile("areas.json")
	if err != nil || json.Unmarshal(b, &f) != nil {
		return
	}
	for _, a := range f.Areas {
		areaByID[a.ID] = areaInfo{a.Name, a.Act, a.Town}
		areaByName[normName(a.Name)] = a.ID
	}
}

func areaLabel(id int) string {
	if id == 0 {
		return "?"
	}
	if a, ok := areaByID[id]; ok {
		return a.Name
	}
	return "L" + itoa(id)
}

func actOf(id int) int { return areaByID[id].Act }
