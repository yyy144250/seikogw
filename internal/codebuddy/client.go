// Package codebuddy 仅为明确选择的企业端点适配目录和 Chat，不转发登录态。
package codebuddy

// client.go 识别企业端点，改写 Chat 地址，并查询该端点的模型目录。

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const Base = "https://copilot.tencent.com/v2"
const Catalog = "https://copilot.tencent.com/v3/config"
const Usage = "https://openapi.token.woa.com/api/v1"

// Match 判断地址是否为需要特殊适配的企业端点。
func Match(url string) bool { return strings.TrimRight(url, "/") == Base }

// ChatKey 判断密钥是否为企业 Chat 接口要求的格式。
func ChatKey(key string) bool { return strings.HasPrefix(key, "ck_") && len(key) > 3 }

// Identify 为企业 Chat 请求补上该端点需要的识别头。
func Identify(r *http.Request) { r.Header.Set("User-Agent", "SeikoGW CLI/2.164.0 CodeBuddy/2.164.0") }

var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var denied = errors.New("鉴权失败，请检查密钥和账号权限")
var unavailable = errors.New("服务暂不可用，请检查网络或稍后重试")

func get(ctx context.Context, url, key string, out any) error {
	r, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	r.Header.Set("Authorization", "Bearer "+key)
	if url == Catalog {
		Identify(r)
		r.Header.Set("X-Api-Key", key)
	}
	res, err := client.Do(r)
	if err != nil {
		return unavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return denied
	}
	if res.StatusCode != 200 {
		return unavailable
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	var env struct {
		Code *int
		Data json.RawMessage
	}
	if err != nil || len(b) > 4<<20 || json.Unmarshal(b, &env) != nil || env.Code == nil {
		return unavailable
	}
	if *env.Code >= 100001 && *env.Code <= 100004 {
		return denied
	}
	if *env.Code != 0 || json.Unmarshal(env.Data, out) != nil {
		return unavailable
	}
	return nil
}

// Models 查询企业端点的模型目录。
func Models(ctx context.Context, key string) ([]string, error) {
	if !ChatKey(key) {
		return nil, errors.New("请添加 ck_ 开头的 CodeBuddy API 密钥")
	}
	var data struct {
		Agents []struct {
			Name   string
			Models []string
		}
	}
	if err := get(ctx, Catalog, key, &data); err != nil {
		return nil, err
	}
	ids := []string{}
	seen := map[string]bool{"echo": true, "": true}
	for _, a := range data.Agents {
		if a.Name == "cli" {
			for _, id := range a.Models {
				if !seen[id] {
					ids = append(ids, id)
					seen[id] = true
				}
			}
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("没有可用的 CLI 模型，请确认账号授权")
	}
	sort.Strings(ids)
	return ids, nil
}
