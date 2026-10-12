package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/fatih/color"
	"github.com/go-resty/resty/v2"
	"github.com/kidixdev/go-danbooru-tag-list/internal/exec"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/helper"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	baseURL  = "https://danbooru.donmai.us/tags.json?limit=1000&search[hide_empty]=yes&search[is_deprecated]=no&search[order]=count"
	aliasURL = "https://danbooru.donmai.us/tag_aliases.json?commit=Search&limit=1000&search[order]=tag_count"
)

func main() {
	var skip bool
	var csvFilename string
	var minimumCount int
	var dashes string
	var exclude string
	var dateStr string

	cobra.MousetrapHelpText = ""

	rootCmd := &cobra.Command{
		Use:   "go-danbooru-tag-list",
		Short: "Fetch and export Danbooru tags to CSV",
		Run: func(cmd *cobra.Command, args []string) {
			run(skip, csvFilename, minimumCount, dashes, exclude, dateStr)
			if !skip && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
				fmt.Fprint(color.Output, "\nPress Enter to close...")
				_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
			}
		},
	}

	rootCmd.Flags().BoolVar(&skip, "skip", false, "skip CLI input and use defaults")
	rootCmd.Flags().StringVarP(&csvFilename, "output", "o", "", "Output filename")
	rootCmd.Flags().IntVarP(&minimumCount, "min-count", "m", 50, "Minimum tag count")
	rootCmd.Flags().StringVarP(&dashes, "dashes", "d", "n", "replace '_' with '-'? (y/n)")
	rootCmd.Flags().StringVarP(&exclude, "exclude", "e", "", "categories to exclude (general,artist,copyright,character,post)")
	rootCmd.Flags().StringVar(&dateStr, "date", "", "Cutoff date (e.g., 2024-09-03)")

	if err := rootCmd.Execute(); err != nil {
		color.Red(err.Error())
		os.Exit(1)
	}
}

func run(skip bool, csvFilename string, minimumCount int, dashes, exclude, dateStr string) {
	if csvFilename == "" {
		csvFilename = fmt.Sprintf("danbooru_%s.csv", time.Now().Format("060102"))
	}

	if !skip {
		var (
			csvFilenameInput string
			minCountInput    string = strconv.Itoa(minimumCount)
			dashesInput      bool
			excludeInput     []string
			dateInput        string = dateStr
		)

		if strings.ToLower(dashes) == "y" || strings.ToLower(dashes) == "true" {
			dashesInput = true
		}

		if strings.Contains(exclude, "general") {
			excludeInput = append(excludeInput, "general")
		}
		if strings.Contains(exclude, "artist") {
			excludeInput = append(excludeInput, "artist")
		}
		if strings.Contains(exclude, "copyright") {
			excludeInput = append(excludeInput, "copyright")
		}
		if strings.Contains(exclude, "character") {
			excludeInput = append(excludeInput, "character")
		}
		if strings.Contains(exclude, "post") {
			excludeInput = append(excludeInput, "post")
		}

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Output filename").
					Placeholder(csvFilename).
					Value(&csvFilenameInput),
			),
			huh.NewGroup(
				huh.NewInput().
					Title("Minimum tag count").
					Value(&minCountInput),
			),
			huh.NewGroup(
				huh.NewConfirm().
					Title("Replace '_' with '-'?").
					Value(&dashesInput),
			),
			huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Categories to exclude").
					Options(
						huh.NewOption("general", "general"),
						huh.NewOption("artist", "artist"),
						huh.NewOption("copyright", "copyright"),
						huh.NewOption("character", "character"),
						huh.NewOption("post", "post"),
					).
					Value(&excludeInput),
			),
			huh.NewGroup(
				huh.NewInput().
					Title("Cutoff date").
					Description("ex: 2024-09-03 for september 3rd 2024. [default: today]").
					Value(&dateInput),
			),
		)

		err := form.Run()
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		if csvFilenameInput != "" {
			csvFilename = csvFilenameInput
		}
		if mc, err := strconv.Atoi(minCountInput); err == nil && mc != 0 {
			minimumCount = mc
		}
		if dashesInput {
			dashes = "y"
		} else {
			dashes = "n"
		}
		exclude = strings.Join(excludeInput, ",")
		if dateInput != "" {
			dateStr = dateInput
		}
	}

	if term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprint(color.Output, "\x1b[?25l")
		interrupt := make(chan os.Signal, 1)
		done := make(chan struct{})
		signal.Notify(interrupt, os.Interrupt)
		go func() {
			select {
			case <-interrupt:
				fmt.Fprint(color.Output, "\r\x1b[2K\x1b[?25h\nCancelled.\n")
				os.Exit(130)
			case <-done:
			}
		}()
		defer func() {
			signal.Stop(interrupt)
			close(done)
			fmt.Fprint(color.Output, "\x1b[?25h")
		}()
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
		color.Green("Cutoff date: %s", maxDate.Format("2006-01-02"))
	} else {
		maxDate = time.Now()
		color.Green("Cutoff date: %s (today)", maxDate.Format("2006-01-02"))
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

	client := resty.New().SetRetryCount(3).SetRetryWaitTime(5 * time.Second)

	danTags := make(map[string]types.Tag)
	var danAliases map[string][]types.Alias

	color.Cyan("\n[1/4] Fetch tags")
	bar := helper.NewProgressBar(-1, "Pages fetched")

	page := 1
	for page < 1001 {
		url := fmt.Sprintf("%s&page=%d", baseURL, page)

		var data []map[string]interface{}
		resp, err := client.R().SetResult(&data).Get(url)
		if err != nil {
			bar.Finish()
			color.Red("Error: %v", err)
			break
		}
		if resp.StatusCode() != 200 {
			bar.Finish()
			color.Red("Couldn't reach server, Status: %d.", resp.StatusCode())
			break
		}

		if len(data) == 0 {
			break
		}

		shouldStop := false
		for _, item := range data {
			postCount := int(item["post_count"].(float64))
			if postCount < minimumCount {
				shouldStop = true
				break
			}
			category := int(item["category"].(float64))
			if !strings.Contains(excluded, strconv.Itoa(category)) {
				name := item["name"].(string)
				danTags[name] = types.Tag{
					Name:      name,
					Category:  category,
					PostCount: postCount,
					CreatedAt: item["created_at"].(string),
				}
			}
		}

		bar.Add(1)
		if shouldStop {
			break
		}
		page++
	}
	bar.Finish()
	color.Green("Fetched %d tags.", len(danTags))

	color.Cyan("\n[2/4] Fetch aliases")
	danAliases = exec.GetAliases(client, aliasURL, "d", minimumCount)

	color.Cyan("\n[3/4] Apply cutoff date")
	exec.Backdate(danTags, danAliases, maxDate)
	color.Green("Done.")

	color.Cyan("\n[4/4] Export CSV")
	helper.WriteToCSV(danTags, csvFilename, excluded, dashes, kaomojis)
}
