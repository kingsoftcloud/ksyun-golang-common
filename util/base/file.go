package base

import (
	"io/ioutil"
	"os"
)

type FileUtil struct {
}

func (util FileUtil) FileGetContents(filename string) (string, error) {
	data, err := ioutil.ReadFile(filename)
	return string(data), err
}

func (util FileUtil) FilePutContents(filename string, data string, mode os.FileMode) error {
	return ioutil.WriteFile(filename, []byte(data), mode)
}
