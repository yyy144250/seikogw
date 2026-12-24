package main

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/localfile"
)

type exportIdentity struct {
	ID       string
	Revision int64
}
type OfflineReport struct {
	Origins map[string]deviceusage.Totals
	Local   string
	Export  string
	Exits   map[string]deviceusage.Totals
	Total   deviceusage.Totals
}

var exportLock sync.Mutex

// OfflineUsage builds a temporary comparison. Imported snapshots never enter
// local history and are never included in the next export.
func (d *Desktop) OfflineUsage(day string, others []string) (OfflineReport, error) {
	var report OfflineReport
	date, e := time.Parse(time.DateOnly, day)
	if e != nil || date.Year() < 1970 || date.Year() > 2100 || len(others) > 32 {
		return report, errors.New("请选择有效的 UTC 日期，最多比较 32 份外部摘要")
	}
	exportLock.Lock()
	defer exportLock.Unlock()
	path, e := databasePath()
	if e != nil {
		return report, e
	}
	path += ".usage-device.json"
	var device exportIdentity
	if e = localfile.Read(path, &device); e != nil {
		return report, e
	}
	if device.ID == "" {
		device.ID = uuid.NewString()
	}
	peers := deviceusage.Day{}
	for _, raw := range others {
		var s deviceusage.Snapshot
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if len(raw) > 1<<20 || !json.Valid([]byte(raw)) || dec.Decode(&s) != nil {
			return report, errors.New("仅支持 SeikoGW 用量摘要，每份不超过 1 MiB")
		}
		if s.Exit == device.ID {
			return report, errors.New("本机数据已自动计入，请移除本机摘要")
		}
		if _, e = peers.Merge(day, s); e != nil {
			return report, e
		}
	}
	db, e := openStore()
	if e != nil {
		return report, e
	}
	defer db.Close()
	device.Revision++
	local, e := db.DeviceDay(device.ID, date, device.Revision)
	if e != nil {
		return report, e
	}
	if _, e = peers.Merge(day, local); e != nil {
		return report, e
	}
	b, e := json.Marshal(local)
	if e != nil {
		return report, e
	}
	if e = localfile.Write(path, device); e != nil {
		return report, e
	}
	report.Local = device.ID
	report.Export = string(b)
	report.Origins = peers.Report(true)
	report.Exits = peers.Report(false)
	for _, v := range report.Exits {
		report.Total.Add(v)
	}
	return report, nil
}

// Use the same opaque installation ID as offline usage. Never send a host name.
func usageOrigin() (string, error) {
	exportLock.Lock()
	defer exportLock.Unlock()
	path, e := databasePath()
	if e != nil {
		return "", e
	}
	path += ".usage-device.json"
	var device exportIdentity
	if e = localfile.Read(path, &device); e != nil {
		return "", e
	}
	if device.ID == "" {
		device.ID = uuid.NewString()
		e = localfile.Write(path, device)
	}
	return device.ID, e
}
