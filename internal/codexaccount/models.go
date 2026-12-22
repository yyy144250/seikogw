package codexaccount

// Model contains only the fields displayed by the native launcher.
type Model struct {
	Model, DisplayName string
	IsDefault          bool
}

func (c client) models() []Model {
	var models []Model
	seen := map[string]bool{}
	params := map[string]any{"modelProvider": "openai", "includeHidden": false, "limit": 100}
	for page := 0; page < 10; page++ {
		var result struct {
			Data []struct {
				Model
				Hidden bool
			}
			NextCursor string
		}
		if c.call(4+page, "model/list", params, &result) != nil {
			return nil
		}
		for _, item := range result.Data {
			id := item.Model.Model
			if !item.Hidden && id != "" && !seen[id] {
				seen[id] = true
				models = append(models, item.Model)
			}
		}
		if result.NextCursor == "" {
			return models
		}
		params["cursor"] = result.NextCursor
	}
	return nil
}
