package exec

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
)

func GetAliases(client *http.Client, baseURL, typ string, minimumCount int) map[string][]types.Alias {
	aliases := make(map[string][]types.Alias)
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
			if typ == "e" {
				postCount := int(item["post_count"].(float64))
				if postCount < minimumCount {
					goto completeAliases
				}
			}
			consequent := item["consequent_name"].(string)
			aliases[consequent] = append(aliases[consequent], types.Alias{
				AntecedentName: item["antecedent_name"].(string),
				CreatedAt:      item["created_at"].(string),
			})
		}
		fmt.Printf("\rFetching aliases... Page %d", page)
		time.Sleep(100 * time.Millisecond)
		page++
	}
completeAliases:
	fmt.Printf("\rFetched %d alias groups.                    \n", len(aliases))
	return aliases
}
