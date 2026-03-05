package helper

import (
	"encoding/csv"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
	"github.com/schollz/progressbar/v3"
)

func WriteToCSV(tags map[string]types.Tag, filename, excluded, dashes string, kaomojis []string) {
	color.White("  -> Creating file %s", filename)
	file, err := os.Create(filename)
	if err != nil {
		color.Red("Error creating file: %v\n", err)
		return
	}

	writer := csv.NewWriter(file)

	bar := progressbar.Default(int64(len(tags)), "Writing tags")
	for _, tag := range tags {
		if !strings.Contains(excluded, strconv.Itoa(tag.Category)) {
			writer.Write([]string{tag.Name, strconv.Itoa(tag.Category), strconv.Itoa(tag.PostCount), tag.Aliases})
		}
		bar.Add(1)
	}

	writer.Flush()
	file.Close()

	if dashes == "y" {
		color.White("\n  -> Replacing '_' with '-'")
		readFile, err := os.Open(filename)
		if err != nil {
			color.Red("Error opening file: %v\n", err)
			return
		}
		reader := csv.NewReader(readFile)
		records, err := reader.ReadAll()
		readFile.Close()
		if err != nil {
			color.Red("Error reading CSV: %v\n", err)
			return
		}

		finalFilename := strings.TrimSuffix(filename, "-temp") + ".csv"
		outFile, err := os.Create(finalFilename)
		if err != nil {
			color.Red("Error creating output file: %v\n", err)
			return
		}
		defer outFile.Close()
		outWriter := csv.NewWriter(outFile)
		defer outWriter.Flush()

		replaceBar := progressbar.Default(int64(len(records)), "Processing underscores")
		for _, record := range records {
			if len(record) > 0 && !Contains(kaomojis, record[0]) {
				record[0] = strings.ReplaceAll(record[0], "_", "-")
				if len(record) > 3 {
					record[3] = strings.ReplaceAll(record[3], "_", "-")
				}
			}
			outWriter.Write(record)
			replaceBar.Add(1)
		}
		os.Remove(filename)
		filename = finalFilename
	}

	color.Green("\nData has been successfully written to %s", filename)
}
