package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/kidixdev/go-danbooru-tag-list/internal/exec"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/helper"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
)

func main() {
	var skip = flag.Bool("skip", false, "skip CLI input and use defaults")
	flag.Parse()

	scanner := bufio.NewScanner(os.Stdin)

	csvFilename := fmt.Sprintf("danbooru_%s.csv", time.Now().Format("060102"))
	minimumCount := 50
	dashes := "n"
	exclude := ""
	dateStr := ""

	if !*skip {
		fmt.Print("Output filename: ")
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		if input != "" {
			csvFilename = input
		}

		fmt.Print("Minimum tag count (> 50 is preferable): ")
		scanner.Scan()
		minimumCountStr := strings.TrimSpace(scanner.Text())
		if mc, err := strconv.Atoi(minimumCountStr); err == nil && mc != 0 {
			minimumCount = mc
		}

		fmt.Print("replace '_' with '-'? (often better for prompt following) (Y/n): ")
		scanner.Scan()
		d := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if d == "y" {
			dashes = "y"
		}

		fmt.Print("enter categories to exclude: (general,artist,copyright,character,post) (press enter for none): \n")
		scanner.Scan()
		exclude = strings.TrimSpace(scanner.Text())

		fmt.Print("Enter cutoff date. ex: 2024-09-03 for september 3rd 2024.: ")
		scanner.Scan()
		dateStr = strings.TrimSpace(scanner.Text())
	}

	if dashes == "y" {
		csvFilename += "-temp"
	}

	baseName := csvFilename
	if strings.HasSuffix(strings.ToLower(baseName), ".csv") {
		baseName = baseName[:len(baseName)-4]
	}
	for i := 1; ; i++ {
		if _, err := os.Stat(csvFilename); err == nil {
			csvFilename = fmt.Sprintf("%s(%d).csv", baseName, i)
			continue
		}
		break
	}

	var maxDate time.Time
	if dateStr != "" {
		maxDate, _ = time.Parse("2006-01-02", dateStr[:10])
		fmt.Printf("Using date: %s\n", maxDate)
	} else {
		maxDate = time.Now()
		fmt.Printf("Using todays date: %s\n", maxDate)
	}

	excluded := ""
	if strings.Contains(exclude, "general") {
		excluded += "0"
	}
	if strings.Contains(exclude, "artist") {
		excluded += "1"
	}
	if strings.Contains(exclude, "copyright") {
		excluded += "3"
	}
	if strings.Contains(exclude, "character") {
		excluded += "4"
	}
	if strings.Contains(exclude, "post") {
		excluded += "5"
	}

	kaomojis := []string{
		"0_0", "(o)_(o)", "+_+", "+_-", "._.", "<o>_<o>", "<|>_<|>", "=_=", ">_<",
		"3_3", "6_9", ">_o", "@_@", "^_^", "o_o", "u_u", "x_x", "|_|", "||_||",
	}

	if !strings.Contains(csvFilename, ".csv") {
		csvFilename += ".csv"
	}

	baseURL := "https://danbooru.donmai.us/tags.json?limit=1000&search[hide_empty]=yes&search[is_deprecated]=no&search[order]=count"
	aliasURL := "https://danbooru.donmai.us/tag_aliases.json?commit=Search&limit=1000&search[order]=tag_count"

	client := &http.Client{}

	danTags := make(map[string]types.Tag)
	var danAliases map[string][]types.Alias

	// Fetch tags
	fmt.Print("Fetching tags... ")
	page := 1
	for page < 1001 {
		url := fmt.Sprintf("%s&page=%d", baseURL, page)
		resp, err := client.Get(url)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			time.Sleep(5 * time.Second)
			continue
		}
		if resp.StatusCode != 200 {
			fmt.Printf("Couldn't reach server, Status: %d. Retrying in 5 seconds\n", resp.StatusCode)
			time.Sleep(5 * time.Second)
			continue
		}
		var data []map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		if len(data) == 0 {
			fmt.Printf("No more data found at page %d. Stopping.\n", page)
			break
		}
		for _, item := range data {
			postCount := int(item["post_count"].(float64))
			if postCount < minimumCount {
				goto complete
			}
			category := int(item["category"].(float64))
			if !strings.Contains(excluded, strconv.Itoa(category)) {
				danTags[item["name"].(string)] = types.Tag{
					Name:      item["name"].(string),
					Category:  category,
					PostCount: postCount,
					CreatedAt: item["created_at"].(string),
				}
			}
		}
		fmt.Printf("\rFetching tags... Page %d", page)
		time.Sleep(100 * time.Millisecond)
		page++
	}
complete:

	fmt.Printf("\rFetched %d tags.                    \n", len(danTags))

	// Get aliases
	fmt.Print("Fetching aliases... ")
	danAliases = exec.GetAliases(client, aliasURL, "d", minimumCount)

	// Backdate
	fmt.Print("Backdating... ")
	exec.Backdate(danTags, danAliases, maxDate)
	fmt.Println("Done.")

	// Write to CSV
	fmt.Print("Writing CSV... ")
	helper.WriteToCSV(danTags, csvFilename, excluded, dashes, kaomojis)
}
