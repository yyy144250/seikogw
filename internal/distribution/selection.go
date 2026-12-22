package distribution

import (
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/catalog"
)

// Select uses the order supplied by the client. An empty selection never means all.
func Select(spec agent.Spec, available []catalog.Model, ids []string) ([]catalog.Model, error) {
	if len(ids) == 0 || !spec.Multiple && len(ids) != 1 {
		return nil, errors.New("请检查所选模型数量")
	}
	byID := make(map[string]catalog.Model, len(available))
	for _, m := range available {
		byID[m.ID] = m
	}
	var result []catalog.Model
	for _, id := range ids {
		m, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("模型已失效或重复：%s", id)
		}
		if !(spec.Protocol == "chat" && m.Chat || spec.Protocol == "messages" && m.Messages || spec.Protocol == "responses" && m.Responses) {
			return nil, fmt.Errorf("%s 不支持此模型的协议", spec.Name)
		}
		delete(byID, id)
		result = append(result, m)
	}
	return result, nil
}
