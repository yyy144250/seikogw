package extensions

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const (
	maxBundle   = 4 << 20
	maxScript   = 2 << 20
	maxStyle    = 512 << 10
	maxHTML     = 64 << 10
	maxManifest = 32 << 10
	maxTemplate = 16 << 10
)

var (
	errDirectory = errors.New("无法打开本地扩展目录，请重新选择")
	errAsset     = errors.New("扩展资源缺失、路径不安全、非 UTF-8 或超过大小限制")
	errPage      = errors.New("页面入口需要本地模块脚本和可选的单个样式表，请使用相对路径构建")
	assetPath    = regexp.MustCompile(`^([a-zA-Z0-9_-]+/)*[a-zA-Z0-9_-][a-zA-Z0-9_.-]*\.(js|css)$`)
)

type snapshot struct {
	manifest Manifest
	digest   string
	pages    map[string]pageSource
	actions  map[string]string
}
type pageSource struct{ js, css string }

// bundleReader 只读取当次声明过的静态资源。摘要绑定文件名、长度与原始字节，
// 打开页面时使用同一份内存内容，避免重新按路径从磁盘取未授权的代码。
type bundleReader struct {
	open  func(string) (fs.File, error)
	sum   hash.Hash
	bytes int
}

func discover(dir string) (snapshot, error) {
	var s snapshot
	if !filepath.IsAbs(dir) {
		return s, errDirectory
	}
	info, err := os.Lstat(filepath.Clean(dir))
	if err != nil || !info.IsDir() {
		return s, errDirectory
	}
	root, err := os.OpenRoot(filepath.Clean(dir))
	if err != nil {
		return s, errDirectory
	}
	defer root.Close()
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		return s, errDirectory
	}
	return readBundle(func(name string) (fs.File, error) {
		return openLocal(root, name)
	})
}

// 内置资源和本地目录只在打开文件时有区别，清单、大小限制和内容摘要保持一致。
func readBundle(open func(string) (fs.File, error)) (snapshot, error) {
	var s snapshot
	r := bundleReader{open: open, sum: sha256.New()}
	data, err := r.read(ManifestFile, maxManifest)
	if err != nil {
		return s, err
	}
	s.manifest, err = parseManifest(data)
	if err != nil {
		return s, err
	}
	s.pages = map[string]pageSource{}
	for _, p := range s.manifest.Contributes.Pages {
		page, err := r.page(p.Entry)
		if err != nil {
			return s, err
		}
		s.pages[p.ID] = page
	}
	s.actions = map[string]string{}
	for _, a := range s.manifest.Contributes.Actions {
		text, err := r.read(a.Template, maxTemplate)
		if err != nil || len(bytes.TrimSpace(text)) == 0 {
			return s, errAsset
		}
		// Only one substitution. No template interpreter or arbitrary fields.
		raw := string(text)
		rest := strings.Replace(raw, "{{evidence}}", "", 1)
		if rest == raw || strings.Contains(rest, "{{") || strings.Contains(rest, "}}") ||
			strings.IndexFunc(raw, func(c rune) bool {
				return unicode.Is(unicode.Cf, c) || unicode.IsControl(c) && !strings.ContainsRune("\r\n\t", c)
			}) != -1 {
			return s, errors.New("工单模板须为纯文本，且仅包含一个 {{evidence}} 占位符")
		}
		s.actions[a.ID] = raw
	}
	s.digest = hex.EncodeToString(r.sum.Sum(nil))
	return s, nil
}

func openLocal(root *os.Root, name string) (fs.File, error) {
	// os.Root 固定根目录边界，逐段检查进一步拒绝目录内软链与特殊文件。
	for i, c := range name {
		if c != '/' {
			continue
		}
		st, err := root.Lstat(name[:i])
		if err != nil || !st.IsDir() {
			return nil, errAsset
		}
	}
	st, err := root.Lstat(name)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errAsset
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, errAsset
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(st, actual) {
		f.Close()
		return nil, errAsset
	}
	return f, nil
}

func (r *bundleReader) read(name string, limit int) ([]byte, error) {
	if len(name) > 256 || !fs.ValidPath(name) || !filepath.IsLocal(name) {
		return nil, errAsset
	}
	limit = min(limit, maxBundle-r.bytes)
	f, err := r.open(name)
	if err != nil {
		return nil, errAsset
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > int64(limit) {
		return nil, errAsset
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit || int64(len(data)) != st.Size() || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, errAsset
	}
	r.bytes += len(data)
	fmt.Fprintf(r.sum, "%d:%s:%d:", len(name), name, len(data))
	r.sum.Write(data)
	return data, nil
}

func (r *bundleReader) page(entry string) (pageSource, error) {
	var s pageSource
	data, err := r.read(entry, maxHTML)
	if err != nil {
		return s, err
	}
	js, css, err := references(data)
	if err != nil {
		return s, err
	}
	script, err := r.read(js, maxScript)
	if err != nil || len(bytes.TrimSpace(script)) == 0 {
		return s, errAsset
	}
	s.js = string(script)
	if css != "" {
		style, err := r.read(css, maxStyle)
		if err != nil {
			return s, err
		}
		s.css = string(style)
	}
	return s, nil
}

// HTML 仅用于发现构建结果的文件名，任何原始标签与属性都不交给窗口渲染。
func references(data []byte) (string, string, error) {
	var js, css string
	z := html.NewTokenizer(bytes.NewReader(data))
	script := false
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			if z.Err() != io.EOF || script || js == "" {
				return "", "", errPage
			}
			return js, css, nil
		}
		if script {
			if kind != html.EndTagToken || z.Token().Data != "script" {
				return "", "", errPage
			}
			script = false
			continue
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		switch t.Data {
		case "meta", "div", "title", "head", "html", "body":
			continue
		case "script", "link":
		default:
			return "", "", errPage
		}
		attrs := map[string]string{}
		for _, a := range t.Attr {
			if _, dupe := attrs[a.Key]; dupe {
				return "", "", errPage
			}
			attrs[a.Key] = a.Val
		}
		if t.Data == "script" {
			if js != "" || kind != html.StartTagToken || attrs["type"] != "module" {
				return "", "", errPage
			}
			js = asset(attrs["src"], ".js")
			if js == "" {
				return "", "", errPage
			}
			script = true
		} else {
			if css != "" || attrs["rel"] != "stylesheet" {
				return "", "", errPage
			}
			css = asset(attrs["href"], ".css")
			if css == "" {
				return "", "", errPage
			}
		}
	}
}

func asset(ref, extension string) string {
	path := strings.TrimPrefix(ref, "./")
	if !strings.HasSuffix(path, extension) || !assetPath.MatchString(path) {
		return ""
	}
	return "dist/" + path
}
