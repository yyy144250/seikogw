package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/credential"
	"github.com/yyy144250/seikogw/internal/store"
)

func modelsCommand() *cobra.Command {
	return action("models PROVIDER", "查询供应商的 OpenAI 兼容模型列表", cobra.ExactArgs(1), func(c *cobra.Command, db *store.Store, a []string) error {
		id, err := identifier(a[0])
		if err != nil {
			return err
		}
		rows, err := db.Catalog(c.Context())
		if err != nil {
			return err
		}
		for _, r := range rows {
			if r.ID != id {
				continue
			}
			names, err := discover(c.Context(), r, credential.Keychain{})
			if err != nil {
				return err
			}
			for _, name := range names {
				c.Printf("%q\n", name)
			}
			return nil
		}
		return store.ErrProviderNotFound
	})
}

// 只做发现，不改路由。禁止重定向，避免把授权头带往另一个地址。
func discover(ctx context.Context, p config.SavedProvider, secrets config.SecretReader) ([]string, error) {
	key, err := p.DiscoveryKey(secrets)
	if err != nil {
		return nil, err
	}
	if codebuddy.Match(p.URL) {
		return codebuddy.Models(ctx, key)
	}
	base := strings.TrimSuffix(strings.TrimRight(p.URL, "/"), "/v1")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("model discovery HTTP %d", res.StatusCode)
	}
	// 限制响应大小，避免错误地址返回大文件或把上游错误正文打印到终端。
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	var result struct{ Data []struct{ ID string } }
	if err != nil || len(data) > limit || json.Unmarshal(data, &result) != nil || result.Data == nil {
		return nil, errors.New("invalid or oversized model list")
	}
	seen := map[string]bool{}
	var names []string
	for _, m := range result.Data {
		if strings.TrimSpace(m.ID) != "" && !seen[m.ID] {
			seen[m.ID] = true
			names = append(names, m.ID)
		}
	}
	sort.Strings(names)
	return names, nil
}
