package exec

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/go-resty/resty/v2"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
	"github.com/schollz/progressbar/v3"
)

func GetAliases(client *resty.Client, baseURL, typ string, minimumCount int) map[string][]types.Alias {
	aliases := make(map[string][]types.Alias)

	bar := progressbar.NewOptions(-1,
		progressbar.OptionSetDescription("Fetching aliases pages"),
		progressbar.OptionShowCount(),
		progressbar.OptionClearOnFinish(),
	)

	page := 1
	for page < 1001 {
		url := fmt.Sprintf("%s&page=%d", baseURL, page)

		var data []map[string]interface{}
		resp, err := client.R().SetResult(&data).Get(url)
		if err != nil {
			color.Red("Error: %v", err)
			break
		}
		if resp.StatusCode() != 200 {
			color.Red("Couldn't reach server, Status: %d.", resp.StatusCode())
			break
		}

		if len(data) == 0 {
			break
		}

		shouldStop := false
		for _, item := range data {
			if typ == "e" {
				postCount := int(item["post_count"].(float64))
				if postCount < minimumCount {
					shouldStop = true
					break
				}
			}
			consequent := item["consequent_name"].(string)
			aliases[consequent] = append(aliases[consequent], types.Alias{
				AntecedentName: item["antecedent_name"].(string),
				CreatedAt:      item["created_at"].(string),
			})
		}

		bar.Add(1)
		if shouldStop {
			break
		}
		page++
	}
	bar.Close()
	color.Green("Fetched %d alias groups.", len(aliases))
	return aliases
}
