package main

import "github.com/yyy144250/seikogw/internal/codexaccount"

func (d *Desktop) CodexAccount() (codexaccount.Snapshot, error) { return codexaccount.Read() }
