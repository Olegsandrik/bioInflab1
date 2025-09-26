package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Protein struct {
	Sequence string
	Weight   int
}

type scored struct {
	P     Protein
	Score float64
}

func main() {
	targetSeq, err := readTarget("input.txt")
	if err != nil {
		fmt.Printf("Ошибка чтения input.txt: %v\n", err)
		return
	}
	targetSeq = strings.ToUpper(strings.TrimSpace(targetSeq))
	targetW := sumWeight(targetSeq)

	cands, err := readProteinsTSV("closest_1000.tsv")
	if err != nil {
		fmt.Printf("Ошибка чтения closest_1000.tsv: %v\n", err)
		return
	}

	// Предвычисления по цели
	targetCounts := letterCounts(targetSeq)
	targetChunks := chunkSums(targetSeq, 4)

	s := make([]scored, 0, len(cands))
	for _, p := range cands {
		seq := strings.ToUpper(p.Sequence)

		// 1) разница весов (0..1)
		wdiff := float64(absInt(targetW-p.Weight)) / float64(1+maxInt(targetW, p.Weight))

		// 2) разница длин (0..1)
		ldiff := float64(absInt(len(targetSeq)-len(seq))) / float64(1+maxInt(len(targetSeq), len(seq)))

		// 3) разница по составу (L1 по частотам, нормированная)
		comp := compDiffNormalized(targetCounts, letterCounts(seq), maxInt(len(targetSeq), len(seq)))

		// 4) профиль по кускам (4 куска)
		chunks := chunkSums(seq, 4)
		chunk := chunkDiffNormalized(targetChunks, chunks, sumWeight(targetSeq), sumWeight(seq))

		// 5) бонус за совпадения на концах (0..1)
		term := terminalBonus(targetSeq, seq, 5)

		score := 0.40*wdiff + 0.10*ldiff + 0.30*comp + 0.20*chunk - 0.05*term
		s = append(s, scored{P: p, Score: score})
	}

	sort.Slice(s, func(i, j int) bool {
		if s[i].Score == s[j].Score {
			di := absInt(len(s[i].P.Sequence) - len(targetSeq))
			dj := absInt(len(s[j].P.Sequence) - len(targetSeq))
			if di == dj {
				wi := absInt(sumWeight(s[i].P.Sequence) - targetW)
				wj := absInt(sumWeight(s[j].P.Sequence) - targetW)
				return wi < wj
			}
			return di < dj
		}
		return s[i].Score < s[j].Score
	})

	top := 100
	// Берём 100 ЛУЧШИХ, КРОМЕ ТОЧНОГО СОВПАДЕНИЯ С ЦЕЛЕВОЙ
	out := make([]Protein, 0, top)
	for _, it := range s {
		// пропускаем, если последовательность совпадает с исходной (без учёта регистра)
		if strings.EqualFold(it.P.Sequence, targetSeq) {
			continue
		}
		out = append(out, it.P)
		if len(out) == top {
			break
		}
	}

	// На случай, если кандидатов без точного совпадения меньше 100 — просто запишем сколько есть
	if len(out) < top {
		fmt.Printf("Предупреждение: найдено только %d белков без точного совпадения с целевым\n", len(out))
	}

	// 1) TSV (вес + последовательность)
	if err := writeProteinsTSV("closest_100.tsv", out); err != nil {
		fmt.Printf("Ошибка записи closest_100.tsv: %v\n", err)
		return
	}
	// 2) Только последовательности (по одной в строке)
	if err := writeSequences("closest_100_sequences.txt", out); err != nil {
		fmt.Printf("Ошибка записи closest_100_sequences.txt: %v\n", err)
		return
	}

	fmt.Printf("Сохранено %d белков в closest_100.tsv и closest_100_sequences.txt\n", len(out))
}

/********** утилиты чтения/записи **********/

func readTarget(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var last string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ">") {
			continue
		}
		last = line
	}
	return last, sc.Err()
}

func readProteinsTSV(path string) ([]Protein, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var res []Protein
	sc := bufio.NewScanner(f)
	first := true
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		// пропускаем заголовок
		if first && (strings.HasPrefix(line, "weight") || strings.Contains(line, "\tsequence")) {
			first = false
			continue
		}
		first = false

		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		w, _ := strconv.Atoi(parts[0])
		seq := parts[1]
		res = append(res, Protein{Sequence: seq, Weight: w})
	}
	return res, sc.Err()
}

func writeProteinsTSV(path string, proteins []Protein) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	fmt.Fprintln(w, "weight\tsequence")
	for _, p := range proteins {
		fmt.Fprintf(w, "%d\t%s\n", p.Weight, strings.ToUpper(p.Sequence))
	}
	return w.Flush()
}

// НОВОЕ: пишем только последовательности по одной в строке
func writeSequences(path string, proteins []Protein) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, p := range proteins {
		if _, err := fmt.Fprintln(w, strings.ToUpper(strings.TrimSpace(p.Sequence))); err != nil {
			return err
		}
	}
	return w.Flush()
}

/********** метрики (простые и «домашние») **********/

func sumWeight(s string) int {
	sum := 0
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' {
			sum += int(r-'A') + 1
		}
	}
	return sum
}

func letterCounts(s string) [26]int {
	var c [26]int
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' {
			c[int(r-'A')]++
		}
	}
	return c
}

// Нормированная разница по составу: сумма |ca[i]-cb[i]| делим на maxLen
func compDiffNormalized(a, b [26]int, maxLen int) float64 {
	diff := 0
	for i := 0; i < 26; i++ {
		if a[i] > b[i] {
			diff += a[i] - b[i]
		} else {
			diff += b[i] - a[i]
		}
	}
	den := 1
	if maxLen > 0 {
		den = maxLen
	}
	return float64(diff) / float64(den)
}

// Делим на parts кусков и считаем сумму весов по каждому
func chunkSums(s string, parts int) []int {
	if parts <= 0 {
		parts = 1
	}
	n := len(s)
	if n == 0 {
		return make([]int, parts)
	}
	chunk := n / parts
	if chunk == 0 {
		chunk = 1
	}
	out := make([]int, 0, parts)
	for i := 0; i < n; i += chunk {
		j := i + chunk
		if len(out) == parts-1 || j > n {
			j = n
		}
		out = append(out, sumWeight(s[i:j]))
		if len(out) == parts {
			break
		}
	}
	for len(out) < parts {
		out = append(out, 0)
	}
	return out
}

// Нормированная разница профилей кусков
func chunkDiffNormalized(a, b []int, sumA, sumB int) float64 {
	if len(a) != len(b) {
		m := minInt(len(a), len(b))
		a = a[:m]
		b = b[:m]
	}
	diff := 0
	for i := range a {
		diff += absInt(a[i] - b[i])
	}
	den := 1 + maxInt(sumA, sumB)
	return float64(diff) / float64(den)
}

// Бонус за совпадения первых k и последних k символов (0..1)
func terminalBonus(a, b string, k int) float64 {
	a = strings.ToUpper(a)
	b = strings.ToUpper(b)
	m := minInt(minInt(len(a), len(b)), k)
	if m == 0 {
		return 0
	}
	match := 0
	for i := 0; i < m; i++ {
		if a[i] == b[i] {
			match++
		}
		if a[len(a)-1-i] == b[len(b)-1-i] {
			match++
		}
	}
	return float64(match) / float64(2*m)
}

/********** мелочь **********/

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
