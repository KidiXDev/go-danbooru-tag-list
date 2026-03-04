package helper

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
)

func WriteToCSV(tags map[string]types.Tag, filename, excluded, dashes string, kaomojis []string) {
	fmt.Println("writing to file")
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, tag := range tags {
		if !strings.Contains(excluded, strconv.Itoa(tag.Category)) {
			writer.Write([]string{tag.Name, strconv.Itoa(tag.Category), strconv.Itoa(tag.PostCount), tag.Aliases})
		}
	}

	fmt.Print("\rProcessing underscores... ")

	if dashes == "y" {
		fmt.Println("Replacing '_' with '-'")
		file.Close()
		readFile, err := os.Open(filename)
		if err != nil {
			fmt.Printf("Error opening file: %v\n", err)
			return
		}
		reader := csv.NewReader(readFile)
		records, err := reader.ReadAll()
		readFile.Close()
		if err != nil {
			fmt.Printf("Error reading CSV: %v\n", err)
			return
		}

		finalFilename := strings.TrimSuffix(filename, "-temp") + ".csv"
		outFile, err := os.Create(finalFilename)
		if err != nil {
			fmt.Printf("Error creating output file: %v\n", err)
			return
		}
		defer outFile.Close()
		outWriter := csv.NewWriter(outFile)
		defer outWriter.Flush()

		for _, record := range records {
			if len(record) > 0 && !Contains(kaomojis, record[0]) {
				record[0] = strings.ReplaceAll(record[0], "_", "-")
				if len(record) > 3 {
					record[3] = strings.ReplaceAll(record[3], "_", "-")
				}
			}
			outWriter.Write(record)
		}
		os.Remove(filename)
		filename = finalFilename
	}

	fmt.Printf("\rData has been written to %s\n", filename)
}
