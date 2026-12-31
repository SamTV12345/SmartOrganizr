package domain

import (
	"testing"

	"api_go/kernel"
)

var parts = []Part{
	{ID: "score", Name: "Partitur"},
	{ID: "kl1", Name: "1. Klarinette", Section: "clarinets"},
	{ID: "kl2", Name: "2. Klarinette", Section: "clarinets"},
	{ID: "tuba", Name: "Tuba", Section: "brass"},
}

func TestSelectPart(t *testing.T) {
	for name, c := range map[string]struct {
		section kernel.SectionID
		chosen  kernel.PartID
		want    kernel.PartID
	}{
		"first of the own section":               {"clarinets", "", "kl1"},
		"chosen before":                          {"clarinets", "kl2", "kl2"},
		"chosen from another section":            {"clarinets", "tuba", "tuba"},
		"what was chosen is gone":                {"clarinets", "deleted", "kl1"},
		"no section, although one part has none": {"", "", ""},
		"nothing for the section":                {"flutes", "", ""},
	} {
		got := Select(parts, c.section, c.chosen)
		var id kernel.PartID
		if got.Part != nil {
			id = got.Part.ID
		}
		if id != c.want || len(got.Options) != len(parts) {
			t.Errorf("%s: %q, %d options", name, id, len(got.Options))
		}
	}
	options := Select(parts, "clarinets", "").Options
	if options[0].ID != "kl1" || options[1].ID != "kl2" || !options[0].OwnSection || options[2].OwnSection {
		t.Errorf("own parts come first: %+v", options)
	}
}
