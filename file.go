package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func FileExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
	}

	return true, nil
}

func FindCsv(dirpath string) (bool, string, error) {
	files, err := os.ReadDir(dirpath)
	if err != nil {
		return false, "", err
	}

	for _, file := range files {
		filename := dirpath + "/" + file.Name()
		if strings.HasSuffix(filename, ".csv") {
			return true, filename, nil
		}
	}

	return false, "", errors.New("No csv file found")

}

func StripBOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)

	bom, err := br.Peek(3)
	if err == nil && bom[0] == 0xEF && bom[1] == 0xBB && bom[2] == 0xBF {
		_, _ = br.Discard(3)
	}
	return br
}

func ReadCsv(filename string) ([][]string, error) {
	file, err := os.OpenFile(filename, os.O_RDONLY, 0666)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	r := csv.NewReader(StripBOM(file))

	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	return records, nil
}

func CopyFile(filePath string, destDir string) error {
	err := os.MkdirAll(destDir, os.ModePerm)
	if err != nil {
		return err
	}

	in, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(filepath.Join(destDir, filepath.Base(filePath)), os.O_CREATE|os.O_RDWR, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	return nil
}
