package mugen

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Box é uma caixa de colisão (Clsn1 = ataque, Clsn2 = hurtbox), em pixels relativos ao sprite.
type Box struct{ X1, Y1, X2, Y2 int }

// Frame é um quadro de uma ação do arquivo .air.
type Frame struct {
	Group, Index int
	X, Y         int
	Time         int // -1 = segura até a próxima ação
	Flip         string
	Blend        string
	Clsn1        []Box
	Clsn2        []Box
	exp1, exp2   bool // se o quadro tem Clsn próprias (senão usa os Default)
}

// Action é uma ação (ex.: [Begin Action 200]).
type Action struct {
	No        int
	Frames    []Frame
	LoopStart int // índice do quadro onde o loop recomeça; -1 = sem LoopStart
}

// AIR guarda todas as ações de um arquivo .air.
type AIR struct {
	Actions  map[int]*Action
	Warnings []string
}

var (
	reBegin   = regexp.MustCompile(`(?i)^\[\s*begin\s+action\s+(-?\d+)`)
	reClsn    = regexp.MustCompile(`(?i)^clsn([12])\[\s*(\d+)\s*\]\s*=\s*(-?\d+)\s*,\s*(-?\d+)\s*,\s*(-?\d+)\s*,\s*(-?\d+)`)
	reDefault = regexp.MustCompile(`(?i)^clsn([12])default\s*:\s*(\d+)`)
)

// ParseAIRFile lê um arquivo .air do disco.
func ParseAIRFile(path string) (*AIR, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseAIR(f)
}

// ParseAIR lê um .air a partir de um io.Reader.
func ParseAIR(r io.Reader) (*AIR, error) {
	air := &AIR{Actions: map[int]*Action{}}
	var (
		cur        *Action
		curFrame   *Frame
		defMode    int   // 0 nenhum, 1 = Clsn1Default, 2 = Clsn2Default
		def1, def2 []Box // defaults em vigor
		lineNo     int
	)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lineNo++
		s := strings.TrimSpace(stripComment(sc.Text()))
		if s == "" {
			continue
		}

		// Início de ação
		if m := reBegin.FindStringSubmatch(s); m != nil {
			n, _ := strconv.Atoi(m[1])
			cur = &Action{No: n, LoopStart: -1}
			air.Actions[n] = cur
			curFrame, defMode, def1, def2 = nil, 0, nil, nil
			continue
		}

		if cur == nil {
			air.Warnings = append(air.Warnings, fmt.Sprintf("linha %d fora de ação ignorada: %q", lineNo, s))
			continue
		}

		// Cabeçalho de default de Clsn
		if m := reDefault.FindStringSubmatch(s); m != nil {
			defMode = int(m[1][0] - '0')
			if defMode == 1 {
				def1 = nil
			} else {
				def2 = nil
			}
			continue
		}

		// Caixa de colisão: pertence ao quadro atual, ou ao default se estiver nele
		if m := reClsn.FindStringSubmatch(s); m != nil {
			which := m[1]
			box := Box{atoi(m[3]), atoi(m[4]), atoi(m[5]), atoi(m[6])}
			if defMode != 0 && (which == "1") == (defMode == 1) {
				if defMode == 1 {
					def1 = append(def1, box)
				} else {
					def2 = append(def2, box)
				}
				continue
			}
			if curFrame == nil {
				air.Warnings = append(air.Warnings, fmt.Sprintf("linha %d: Clsn sem quadro antes: %q", lineNo, s))
				continue
			}
			if which == "1" {
				if !curFrame.exp1 {
					curFrame.Clsn1, curFrame.exp1 = nil, true
				}
				curFrame.Clsn1 = append(curFrame.Clsn1, box)
			} else {
				if !curFrame.exp2 {
					curFrame.Clsn2, curFrame.exp2 = nil, true
				}
				curFrame.Clsn2 = append(curFrame.Clsn2, box)
			}
			continue
		}

		if strings.HasPrefix(strings.ToLower(s), "loopstart") {
			cur.LoopStart = len(cur.Frames)
			continue
		}

		// Linha de quadro: group, index, x, y, time[, flip[, blend]]
		fields := splitFields(s)
		if len(fields) < 5 || !isInt(fields[0]) || !isInt(fields[1]) || !isInt(fields[2]) || !isInt(fields[3]) || !isInt(fields[4]) {
			air.Warnings = append(air.Warnings, fmt.Sprintf("linha %d não reconhecida: %q", lineNo, s))
			continue
		}
		f := Frame{
			Group: atoi(fields[0]),
			Index: atoi(fields[1]),
			X:     atoi(fields[2]),
			Y:     atoi(fields[3]),
			Time:  atoi(fields[4]),
			Clsn1: append([]Box(nil), def1...),
			Clsn2: append([]Box(nil), def2...),
		}
		if len(fields) > 5 {
			f.Flip = fields[5]
		}
		if len(fields) > 6 {
			f.Blend = fields[6]
		}
		cur.Frames = append(cur.Frames, f)
		curFrame = &cur.Frames[len(cur.Frames)-1]
		defMode = 0
	}
	return air, sc.Err()
}

// SortedActionNos devolve os números das ações em ordem crescente.
func (a *AIR) SortedActionNos() []int {
	nos := make([]int, 0, len(a.Actions))
	for n := range a.Actions {
		nos = append(nos, n)
	}
	sort.Ints(nos)
	return nos
}

func splitFields(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

func isInt(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
