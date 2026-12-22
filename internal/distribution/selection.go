// Package distribution 按客户端声明的数量限制，从目录中选出要发布的模型。
package distribution

// selection.go 按客户端给出的顺序筛选模型。空选择不会被理解成全选。

import (
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/catalog"
)

// Select 按客户端给出的顺序筛选模型。空选择不会被理解成全选。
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
