package model

import (
	"slices"
	"testing"
)

func TestMandatoryTypesIgnoreTheSettings(t *testing.T) {
	const typ = "overleaf.project.deletion_pending"
	if !IsMandatory(typ) || IsMandatory("project.ending") {
		t.Fatal("registry")
	}
	p := DefaultPreferences()
	p.Unsubscribed = []string{typ, "project.ending"}
	p.Classes = map[Class]Mode{ClassAction: ModeDigest, ClassDisruption: ModeOff, ClassInfo: ModeOff}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(p.Unsubscribed, typ) || !slices.Contains(p.Unsubscribed, "project.ending") {
		t.Errorf("unsubscribed after Validate: %v", p.Unsubscribed)
	}
	// Even a setting saved before the type became mandatory has no effect.
	p.Unsubscribed = append(p.Unsubscribed, typ)
	if p.IsUnsubscribed(typ) {
		t.Error("a mandatory type counts as unsubscribed")
	}
	for _, c := range Classes {
		if m := p.ModeFor(typ, c); m != ModeImmediate {
			t.Errorf("class %s: mode %s", c, m)
		}
	}
	if !slices.Contains(NoReminderTypes(), typ) || !slices.Contains(MandatoryTypes(), typ) {
		t.Error("lists")
	}
	// A mandatory type cannot be given a mode of its own.
	p.Types = map[string]Mode{typ: ModeDigest}
	if err := p.Validate(); err == nil {
		t.Error("a mode of its own for a mandatory type was accepted")
	}
}
