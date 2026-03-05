package exec

import (
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/kidixdev/go-danbooru-tag-list/pkg/types"
)

func Backdate(tags map[string]types.Tag, aliases map[string][]types.Alias, date time.Time) {
	color.White("  -> Clearing older aliases...")
	filteredAliases := make(map[string][]string)
	for key, aliasList := range aliases {
		var kept []string
		for _, item := range aliasList {
			entryDate, _ := time.Parse("2006-01-02", item.CreatedAt[:10])
			if entryDate.Before(date) || entryDate.Equal(date) {
				kept = append(kept, item.AntecedentName)
			}
		}
		filteredAliases[key] = kept
	}

	for key := range tags {
		tag := tags[key]
		entryDate, _ := time.Parse("2006-01-02", tag.CreatedAt[:10])
		if entryDate.After(date) {
			if len(filteredAliases[key]) > 0 {
				newKey := filteredAliases[key][0]
				filteredAliases[key] = filteredAliases[key][1:]
				tag.Name = newKey
				delete(tags, key)
				tags[newKey] = tag
			}
		}
	}

	// Add aliases
	for key, aliasList := range filteredAliases {
		if tag, exists := tags[key]; exists {
			tag.Aliases = strings.Join(aliasList, ",")
			tags[key] = tag
		}
	}
}
