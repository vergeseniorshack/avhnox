// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package app

import (
	"io/ioutil"
	"os"
)

func WriteFile(filename string, data []byte, perm os.FileMode) error {
	return ioutil.WriteFile(filename, data, perm)
}
