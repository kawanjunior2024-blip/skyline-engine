// Package character carrega uma pasta de personagem no formato MUGEN/Ikemen.
package character

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"skyline-engine/internal/mugen"
)

// Status de cada arquivo referenciado pelo .def.
type Status string

const (
	Loaded      Status = "carregado"   // lido e interpretado pela engine
	Recognized  Status = "reconhecido" // arquivo existe, mas o interpretador ainda não existe
	Missing     Status = "ausente"     // referenciado no .def, não existe no disco
	ParseFailed Status = "erro de leitura"
)

// FileRef é um arquivo referenciado na seção [Files] do .def.
type FileRef struct {
	Key    string // cmd, cns, st, sprite, anim, sound...
	Path   string // caminho absoluto
	Status Status
}

// Character é um personagem importado.
type Character struct {
	Dir         string
	DefPath     string
	Name        string
	DisplayName string
	Author      string
	Def         *mugen.Def
	AIR         *mugen.AIR // nil se não carregado
	Files       []FileRef
	Warnings    []string
}

// fileKeys são as chaves da seção [Files] que a engine tenta resolver.
var fileKeys = []string{"cmd", "cns", "st", "stcommon", "sprite", "anim", "sound", "ai", "pal"}

// Load importa um personagem a partir da pasta dele (ex.: chars/kfm/).
func Load(dir string) (*Character, error) {
	defPath, err := findDef(dir)
	if err != nil {
		return nil, err
	}
	def, err := mugen.ParseDefFile(defPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", defPath, err)
	}

	c := &Character{Dir: dir, DefPath: defPath, Def: def}
	c.Warnings = append(c.Warnings, def.Warnings...)

	c.Name, _ = def.Get("info", "name")
	c.DisplayName, _ = def.Get("info", "displayname")
	c.Author, _ = def.Get("info", "author")
	if c.Name == "" {
		c.Warnings = append(c.Warnings, "[Info] sem 'name'; usando o nome da pasta")
		c.Name = filepath.Base(dir)
	}

	for _, key := range fileKeys {
		val, ok := def.Get("files", key)
		if !ok || val == "" {
			continue
		}
		ref := FileRef{Key: key, Path: filepath.Join(dir, val)}
		switch {
		case !exists(ref.Path):
			ref.Status = Missing
			c.Warnings = append(c.Warnings, fmt.Sprintf("[Files] %s: arquivo '%s' não encontrado", key, val))
		case key == "anim":
			air, err := mugen.ParseAIRFile(ref.Path)
			if err != nil {
				ref.Status = ParseFailed
				c.Warnings = append(c.Warnings, fmt.Sprintf("[Files] anim: %v", err))
			} else {
				ref.Status = Loaded
				c.AIR = air
				c.Warnings = append(c.Warnings, air.Warnings...)
			}
		default:
			ref.Status = Recognized
			c.Warnings = append(c.Warnings, fmt.Sprintf("[Files] %s: existe, mas ainda não é interpretado pela engine", key))
		}
		c.Files = append(c.Files, ref)
	}

	if c.AIR == nil {
		c.Warnings = append(c.Warnings, "nenhum arquivo 'anim' (.air) carregado: personagem sem animações")
	}
	return c, nil
}

// findDef escolhe o .def da pasta. Se houver mais de um, exige o que tem o nome da pasta.
func findDef(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var defs []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".def") {
			defs = append(defs, e.Name())
		}
	}
	sort.Strings(defs)
	switch len(defs) {
	case 0:
		return "", fmt.Errorf("nenhum arquivo .def em %s", dir)
	case 1:
		return filepath.Join(dir, defs[0]), nil
	}
	want := strings.ToLower(filepath.Base(dir)) + ".def"
	for _, d := range defs {
		if strings.ToLower(d) == want {
			return filepath.Join(dir, d), nil
		}
	}
	return "", fmt.Errorf("mais de um .def em %s e nenhum se chama %s", dir, want)
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
