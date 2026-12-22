package store

// project.go 保存任务与仓库目录名、提交 ID 的关联，不记录绝对路径和源代码。

import (
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"path/filepath"
	"regexp"
	"strings"
)

func projects(tx *sql.Tx) error {
	_, e := tx.Exec("CREATE TABLE project_links(task TEXT PRIMARY KEY, project TEXT NOT NULL, revision TEXT NOT NULL)")
	return e
}

// 只保存项目目录的最后一段与完整提交 ID，不记录绝对路径和源代码。
func (s *Store) LinkProject(task, project, revision string) error {
	if _, err := uuid.Parse(task); err != nil {
		return err
	}
	if project == "" && revision == "" {
		_, e := s.db.Exec("DELETE FROM project_links WHERE task=?", task)
		return e
	}
	ok, _ := regexp.MatchString("^[0-9a-f]{40}([0-9a-f]{24})?$", revision)
	if !ok || strings.TrimSpace(project) == "" || filepath.Base(project) != project || project == "/" {
		return errors.New("项目或提交编号无效")
	}
	_, e := s.db.Exec("INSERT INTO project_links VALUES (?,?,?) ON CONFLICT(task) DO UPDATE SET project=excluded.project,revision=excluded.revision", task, project, revision)
	return e
}
