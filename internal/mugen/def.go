// Package mugen implementa leitores dos formatos de texto do MUGEN/Ikemen GO.
package mugen

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Def é um arquivo .def/.cns-like em formato INI: seções, chaves e valores.
// Nomes de seção e de chave são normalizados para minúsculas.
type Def struct {
	Sections map[string]map[string]string
	Order    []string // ordem de aparecimento das seções
	Warnings []string
}

// ParseDefFile lê um arquivo .def do disco.
func ParseDefFile(path string) (*Def, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseDef(f)
}

// ParseDef lê um .def a partir de um io.Reader.
func ParseDef(r io.Reader) (*Def, error) {
	d := &Def{Sections: map[string]map[string]string{}}
	cur := ""
	sc := bufio.NewScanner(r)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		s := strings.TrimSpace(stripComment(sc.Text()))
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			cur = strings.ToLower(strings.TrimSpace(s[1 : len(s)-1]))
			if _, ok := d.Sections[cur]; !ok {
				d.Sections[cur] = map[string]string{}
				d.Order = append(d.Order, cur)
			}
			continue
		}
		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			d.Warnings = append(d.Warnings, fmt.Sprintf("linha %d ignorada (sem '='): %q", lineNo, s))
			continue
		}
		if cur == "" {
			return nil, fmt.Errorf("linha %d: valor fora de nenhuma seção", lineNo)
		}
		key := strings.ToLower(strings.TrimSpace(s[:eq]))
		val := strings.Trim(strings.TrimSpace(s[eq+1:]), `"`)
		d.Sections[cur][key] = val
	}
	return d, sc.Err()
}

// Get devolve o valor de [section] key, se existir.
func (d *Def) Get(section, key string) (string, bool) {
	sec, ok := d.Sections[strings.ToLower(section)]
	if !ok {
		return "", false
	}
	v, ok := sec[strings.ToLower(key)]
	return v, ok
}

// stripComment remove o comentário iniciado por ';' no fim da linha.
// Limitação conhecida: não respeita ';' dentro de valores entre aspas.
func stripComment(s string) string {
	if i := strings.IndexByte(s, ';'); i >= 0 {
		return s[:i]
	}
	return s
}
