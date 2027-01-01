package character

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "../../testdata/chars/teste"

func TestLoadFixtureCharacter(t *testing.T) {
	c, err := Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Teste" || c.Author != "SKYLINE GAMES STUDIOS" {
		t.Errorf("info: name=%q author=%q", c.Name, c.Author)
	}
	if c.AIR == nil {
		t.Fatal("AIR não carregado")
	}
	if len(c.AIR.Actions) != 2 {
		t.Errorf("ações = %d", len(c.AIR.Actions))
	}

	status := map[string]Status{}
	for _, f := range c.Files {
		status[f.Key] = f.Status
	}
	if status["anim"] != Loaded {
		t.Errorf("anim: %s", status["anim"])
	}
	if status["cmd"] != Recognized || status["cns"] != Recognized {
		t.Errorf("cmd/cns deveriam estar 'reconhecido': %v", status)
	}
	if status["sprite"] != Missing || status["sound"] != Missing {
		t.Errorf("sprite/sound deveriam estar 'ausente': %v", status)
	}
}

func TestLoadWarnsAboutUnsupportedAndMissing(t *testing.T) {
	c, err := Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	hasWarn := func(sub string) bool {
		for _, w := range c.Warnings {
			if strings.Contains(w, sub) {
				return true
			}
		}
		return false
	}
	if !hasWarn("teste.sff") {
		t.Error("falta aviso do sprite ausente")
	}
	if !hasWarn("ainda não é interpretado") {
		t.Error("falta aviso de arquivo reconhecido mas não interpretado")
	}
}

func TestLoadEmptyFolderFails(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("esperava erro para pasta sem .def")
	}
}

func TestLoadAmbiguousDefFails(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.def", "b.def"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("[Info]\nname=x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(dir); err == nil {
		t.Error("esperava erro: dois .def sem nenhum com o nome da pasta")
	}
}
