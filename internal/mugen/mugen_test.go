package mugen

import (
	"strings"
	"testing"
)

func TestParseDefSectionsAndComments(t *testing.T) {
	src := `
; comentário inteiro
[Info]
name = "Kung Fu"   ; comentário no fim
Author = Fulano

[Files]
anim = k.air
`
	d, err := ParseDef(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := d.Get("info", "name"); v != "Kung Fu" {
		t.Errorf("name = %q", v)
	}
	if v, _ := d.Get("INFO", "author"); v != "Fulano" {
		t.Errorf("author (chave case-insensitive) = %q", v)
	}
	if v, _ := d.Get("files", "anim"); v != "k.air" {
		t.Errorf("anim = %q", v)
	}
	if len(d.Order) != 2 {
		t.Errorf("seções = %v", d.Order)
	}
}

func TestParseDefValueOutsideSectionIsError(t *testing.T) {
	if _, err := ParseDef(strings.NewReader("name = x\n")); err == nil {
		t.Error("esperava erro para valor fora de seção")
	}
}

func TestParseAIRActionsFramesAndClsn(t *testing.T) {
	src := `
[Begin Action 0]
0,0, 0,0, -1

[Begin Action 200]
Clsn2Default: 1
 Clsn2[0] = -10, -70, 20, 0
200,0, 0,0, 5, H
200,1, 0,0, 5
Clsn1[0] = 5, -40, 30, -30
Clsn2[0] = -12, -68, 22, 0
200,2, 0,0, 5
LoopStart
200,3, 0,0, -1
`
	air, err := ParseAIR(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(air.Warnings) != 0 {
		t.Errorf("avisos inesperados: %v", air.Warnings)
	}
	if got := air.SortedActionNos(); len(got) != 2 || got[0] != 0 || got[1] != 200 {
		t.Fatalf("ações = %v", got)
	}
	a := air.Actions[200]
	if len(a.Frames) != 4 {
		t.Fatalf("quadros = %d, quero 4", len(a.Frames))
	}
	if a.Frames[0].Flip != "H" {
		t.Errorf("flip do quadro 0 = %q", a.Frames[0].Flip)
	}
	// quadro 0 e 1 herdam o default de Clsn2
	if len(a.Frames[0].Clsn2) != 1 || a.Frames[0].Clsn2[0] != (Box{-10, -70, 20, 0}) {
		t.Errorf("default Clsn2 não aplicado ao quadro 0: %+v", a.Frames[0].Clsn2)
	}
	// Clsn que vem logo após a linha do quadro pertence a esse quadro (quadro 1):
	// Clsn1 própria e Clsn2 própria, sobrescrevendo o default.
	if len(a.Frames[1].Clsn1) != 1 || a.Frames[1].Clsn1[0] != (Box{5, -40, 30, -30}) {
		t.Errorf("Clsn1 do quadro 1: %+v", a.Frames[1].Clsn1)
	}
	if len(a.Frames[1].Clsn2) != 1 || a.Frames[1].Clsn2[0] != (Box{-12, -68, 22, 0}) {
		t.Errorf("Clsn2 explícita do quadro 1: %+v", a.Frames[1].Clsn2)
	}
	// quadro 2 não tem Clsn próprias: herda o default de Clsn2
	if len(a.Frames[2].Clsn2) != 1 || a.Frames[2].Clsn2[0] != (Box{-10, -70, 20, 0}) {
		t.Errorf("quadro 2 deveria herdar o default de Clsn2: %+v", a.Frames[2].Clsn2)
	}
	if a.LoopStart != 3 {
		t.Errorf("LoopStart = %d, quero 3", a.LoopStart)
	}
	if a.Frames[3].Time != -1 {
		t.Errorf("tempo do último quadro = %d", a.Frames[3].Time)
	}
}

func TestParseAIRGarbageLineWarns(t *testing.T) {
	air, err := ParseAIR(strings.NewReader("[Begin Action 5]\nisso não é quadro\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(air.Warnings) != 1 {
		t.Errorf("esperava 1 aviso, veio %v", air.Warnings)
	}
}
