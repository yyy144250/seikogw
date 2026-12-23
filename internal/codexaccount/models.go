package codexaccount

// models.go 读取 Codex 原生模型目录中供启动器展示的字段。

// Model 只保留原生启动器需要展示的字段。
type Model struct {
	Model       string // 模型 ID
	DisplayName string // 展示名
	IsDefault   bool   // 是否为 Codex 默认模型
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
