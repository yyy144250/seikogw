//go:build darwin && cgo

package credential

import (
	"errors"
	"github.com/keybase/go-keychain"
)

const service = "com.seikogw.provider"

func (Keychain) Put(ref, url, value string) error {
	a, err := account(ref, url)
	if err != nil {
		return err
	}
	item := keychain.NewGenericPassword(service, a, "SeikoGW", []byte(value), "")
	item.SetSynchronizable(keychain.SynchronizableNo)
	item.SetAccessible(keychain.AccessibleWhenUnlockedThisDeviceOnly)
	return keychain.AddItem(item)
}

func (Keychain) Get(ref, url string) (string, error) {
	a, err := account(ref, url)
	if err != nil {
		return "", err
	}
	data, err := keychain.GetGenericPassword(service, a, "SeikoGW", "")
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("keychain entry missing for this provider URL")
	}
	return string(data), nil
}

// Delete 仅在新增引用失败时清理本次写入的条目。
func (Keychain) Delete(ref, url string) error {
	a, err := account(ref, url)
	if err != nil {
		return err
	}
	return keychain.DeleteGenericPasswordItem(service, a)
}
