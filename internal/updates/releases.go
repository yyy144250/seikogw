// Package updates checks public release metadata. It never runs downloaded code.
package updates

// releases.go 查询公开版本信息，并按本机架构拼出下载链接。

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const repo = "yyy144250/seikogw"
const Page = "https://github.com/" + repo + "/releases"

var validTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$`)

type Release struct {
	Tag        string `json:"tag_name"` // 版本标签，例如 v1.2.3
	Draft      bool   // 草稿版本不提示
	Prerelease bool   // 是否为预发布
	Assets     []struct {
		Name  string // 安装包文件名
		State string // 上传状态，uploaded 才可下载
	}
}

type Result struct {
	Latest    string // 可提示的最新版本
	Available bool   // 是否比当前版本新
	Format    string // 建议下载的安装包格式，dmg 或 zip
}

func asset(tag, arch, ext string) string {
	return "SeikoGW-" + tag + "-macOS-" + arch + "." + ext
}

// Construct links from the fixed repository, never a remote URL or a webview-provided URL.
func Link(tag, arch, format string) (string, error) {
	if !validTag.MatchString(tag) || !semver.IsValid(tag) {
		return "", errors.New("版本号无效")
	}
	switch format {
	case "":
		return Page + "/tag/" + tag, nil
	case "dmg", "zip":
		return Page + "/download/" + tag + "/" + asset(tag, arch, format), nil
	default:
		return "", errors.New("安装包格式无效")
	}
}

// Select 按版本通道和本机架构挑选可下载的发布文件。
func Select(list []Release, current, arch string) Result {
	var out Result
	for _, r := range list {
		if r.Draft || !validTag.MatchString(r.Tag) || !semver.IsValid(r.Tag) || semver.Compare(r.Tag, out.Latest) <= 0 {
			continue
		}
		if current != "dev" && semver.Prerelease(current) == "" && (r.Prerelease || semver.Prerelease(r.Tag) != "") {
			continue
		}
		format := ""
		for _, a := range r.Assets {
			if a.State != "uploaded" {
				continue
			}
			if a.Name == asset(r.Tag, arch, "dmg") {
				format = "dmg"
				break
			}
			if a.Name == asset(r.Tag, arch, "zip") {
				format = "zip"
			}
		}
		if format != "" {
			out = Result{r.Tag, current != "dev" && semver.Compare(r.Tag, current) > 0, format}
		}
	}
	return out
}

// Check 查询公开版本信息，判断当前构建是否有可提示的更新。
func Check(current, arch string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	result, err := query(ctx, client, "https://api.github.com/repos/"+repo+"/releases?per_page=100", current, arch)
	if err == nil {
		return result, nil
	}
	return feed(ctx, client, Page+".atom", current, arch)
}

func query(ctx context.Context, client *http.Client, url, current, arch string) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "SeikoGW-Update")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, errors.New("无法连接 GitHub，请稍后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Result{}, fmt.Errorf("GitHub 返回 HTTP %d，请稍后重试", resp.StatusCode)
	}
	var releases []Release
	if json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&releases) != nil {
		return Result{}, errors.New("无法解析 GitHub 版本信息")
	}
	return Select(releases, current, arch), nil
}

// Public feeds do not share the anonymous API quota. They omit assets, so
// confirm the selected file with HEAD without following the CDN redirect.
func feed(ctx context.Context, client *http.Client, url, current, arch string) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Result{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, errors.New("无法连接 GitHub，请稍后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Result{}, fmt.Errorf("无法获取发布列表 (HTTP %d)", resp.StatusCode)
	}
	var f struct {
		XMLName xml.Name `xml:"feed"`
		Entries []struct {
			Links []struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if xml.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&f) != nil {
		return Result{}, errors.New("无法解析发布列表")
	}
	latest := ""
	for _, entry := range f.Entries {
		for _, link := range entry.Links {
			tag, ok := strings.CutPrefix(link.Href, Page+"/tag/")
			if !ok || !validTag.MatchString(tag) || !semver.IsValid(tag) || semver.Compare(tag, latest) <= 0 {
				continue
			}
			if current != "dev" && semver.Prerelease(current) == "" && semver.Prerelease(tag) != "" {
				continue
			}
			latest = tag
		}
	}
	if latest == "" {
		return Result{}, nil
	}
	for _, format := range []string{"dmg", "zip"} {
		address, _ := Link(latest, arch, format)
		probe, err := http.NewRequestWithContext(ctx, "HEAD", address, nil)
		if err != nil {
			return Result{}, err
		}
		r, err := client.Do(probe)
		if err != nil {
			return Result{}, errors.New("暂时无法确认安装包，请稍后重试")
		}
		r.Body.Close()
		switch r.StatusCode {
		case 200, 302, 307:
			return Result{latest, current != "dev" && semver.Compare(latest, current) > 0, format}, nil
		case 404:
			continue
		default:
			return Result{}, fmt.Errorf("无法确认安装包 (HTTP %d)", r.StatusCode)
		}
	}
	return Result{}, nil
}
