package codebuddy

// quota.go 用用户当场输入的令牌查询企业额度，结果不写入本地数据库。

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Quota struct {
	Used         *float64  // 已用额度。查询失败时为空
	Total        *float64  // 总额度
	Daily        *float64  // 当日已用
	DailyEnabled *bool     // 是否启用日限额
	Products     []Product // 分产品额度
}
type Product struct {
	Name  string   // 产品名
	Limit *float64 // 该产品上限
}

var decimal = regexp.MustCompile("^[0-9]+([.][0-9]+)?$")

func amount(s string) *float64 {
	s = strings.TrimSpace(s)
	if !decimal.MatchString(s) {
		return nil
	}
	n, e := strconv.ParseFloat(s, 64)
	if e != nil {
		return nil
	}
	return &n
}

// 用量密钥只发给固定的额度服务，不加入模型池。辅助查询失败仍保留月消费。
func Balance(ctx context.Context, key string) (Quota, error) {
	var q Quota
	if !strings.HasPrefix(key, "tai") || len(key) <= 3 {
		return q, errors.New("请使用 tai 开头的用量查询密钥")
	}
	var usage struct{ Cost string }
	if err := get(ctx, Usage+"/usage/total", key, &usage); err != nil {
		return q, err
	}
	q.Used = amount(usage.Cost)
	var wg sync.WaitGroup
	for _, part := range []string{"total", "daily", "products"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var data struct {
				Quota    string
				Enabled  *bool
				Products []struct{ Name, Quota string }
			}
			if get(ctx, Usage+"/quota/"+part, key, &data) != nil {
				return
			}
			switch part {
			case "total":
				q.Total = amount(data.Quota)
			case "daily":
				q.DailyEnabled = data.Enabled
				q.Daily = amount(data.Quota)
			case "products":
				if data.Products != nil {
					q.Products = []Product{}
					for _, p := range data.Products {
						q.Products = append(q.Products, Product{p.Name, amount(p.Quota)})
					}
				}
			}
		}()
	}
	wg.Wait()
	return q, nil
}
