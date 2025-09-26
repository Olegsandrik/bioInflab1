package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

type Protein struct {
	Sequence string
	Weight   int
}

type ProteinWithDiff struct {
	Protein Protein
	Diff    int
}

func main() {
	proteins, err := readProteinsFromFile("input.fasta")
	if err != nil {
		fmt.Printf("Ошибка при чтении файла: %v\n", err)
		return
	}

	protein, err := readProteinFromFile("input.txt")
	if err != nil {
		fmt.Printf("Ошибка при чтении файла: %v\n", err)
		return
	}

	fmt.Println("Вес исходного протеина", protein.Weight)

	closestProteins := FindClosestProteins(protein.Weight, proteins)

	for i, closest := range closestProteins {
		fmt.Printf("%d. Вес: %d, Последовательность: %s\n",
			i+1, closest.Weight, closest.Sequence)
	}
	if err := writeProteinsTSV("closest_1000.tsv", closestProteins); err != nil {
		fmt.Printf("Ошибка записи closest_1000.tsv: %v\n", err)
	} else {
		fmt.Printf("Сохранено %d белков в файл closest_1000.tsv\n", len(closestProteins))
	}
}

// FindClosestProteins: Возьмем и отсортим по близости веса к исходному протеину, нужна 1000
func FindClosestProteins(targetWeight int, allProteins []Protein) []Protein {

	proteinsWithDiff := make([]ProteinWithDiff, len(allProteins))

	for i, protein := range allProteins {
		diff := int(math.Abs(float64(targetWeight) - float64(protein.Weight)))
		proteinsWithDiff[i] = ProteinWithDiff{
			Protein: protein,
			Diff:    diff,
		}
	}

	// сорт по дифу весов
	sort.Slice(proteinsWithDiff, func(i, j int) bool {
		return proteinsWithDiff[i].Diff < proteinsWithDiff[j].Diff
	})

	result := make([]Protein, 1000)
	for i := 0; i < 1000; i++ {
		result[i] = proteinsWithDiff[i].Protein
	}

	return result
}

func readProteinFromFile(filename string) (Protein, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Protein{}, fmt.Errorf("не удалось открыть файл %s: %w", filename, err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var protein Protein
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		protein = Protein{
			Sequence: line,
			Weight:   getSumFromSeq(line),
		}
	}
	return protein, nil
}

func getSumFromSeq(seq string) int {
	seqRunes := []rune(seq)
	sum := 0
	for i := 0; i < len(seqRunes); i++ {
		sum += getWeightFromRune(seqRunes[i])
	}
	return sum
}

func getWeightFromRune(r rune) int {
	return int(r-'A') + 1
}

func readProteinsFromFile(filename string) ([]Protein, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл %s: %w", filename, err)
	}
	defer file.Close()

	var proteins []Protein
	var currentProtein *Protein

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, ">") {
			if currentProtein != nil {
				proteins = append(proteins, *currentProtein)
			}

			currentProtein = &Protein{
				Sequence: "",
				Weight:   0,
			}
		} else if currentProtein != nil {
			cleanedSequence := strings.ReplaceAll(line, " ", "")
			currentProtein.Sequence += cleanedSequence
			currentProtein.Weight += getSumFromSeq(cleanedSequence)
		}
	}

	if currentProtein != nil {
		proteins = append(proteins, *currentProtein)
	}

	return proteins, nil
}

func writeProteinsTSV(filename string, proteins []Protein) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	// заголовок
	if _, err := fmt.Fprintln(w, "weight\tsequence"); err != nil {
		return err
	}
	for _, p := range proteins {
		if _, err := fmt.Fprintf(w, "%d\t%s\n", p.Weight, p.Sequence); err != nil {
			return err
		}
	}
	return w.Flush()
}
