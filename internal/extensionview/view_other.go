//go:build !darwin || !cgo

package extensionview

type View uint64

func Show(_ string, _ Page, _ func(string), closed func()) View { go closed(); return 0 }
func (View) Close()                                             {}
func (View) Reply(string)                                       {}
