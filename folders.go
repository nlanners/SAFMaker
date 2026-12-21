package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	Reset = "\033[0m"
	Red   = "\033[31m"
)

func writeValues(row map[string]string) string {
	valueStrings := []string{}

	for heading, value := range row {
		if heading == "filename" {
			continue
		}
		headingParts := strings.Split(heading, ".")
		if len(headingParts) > 2 {
			valueStrings = append(valueStrings, `<dcvalue element="`+headingParts[1]+`"`+` qualifier="`+headingParts[2]+`">`+value+`</dcvalue>`)
		} else {
			valueStrings = append(valueStrings, `<dcvalue element="`+headingParts[1]+`">`+value+`</dcvalue>`)
		}
	}
	return strings.Join(valueStrings, "")
}

func writeXml(row map[string]string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><dublin_core>` + writeValues(row) + `</dublin_core>`
}

func writeContentsFile(folderName string, fileName string) error {
	contentsFile, err := os.Create(folderName + "/contents")
	if err != nil {
		return err
	}
	defer contentsFile.Close()
	contentsFile.WriteString(fileName)

	return nil
}

func writeXmlFile(folderName string, row map[string]string) error {
	xmlFile, err := os.Create(folderName + "/dublin_core.xml")
	if err != nil {
		return err
	}

	defer xmlFile.Close()
	xmlFile.WriteString(writeXml(row))

	return nil
}

func CreateMetadataFolders(rows []map[string]string, dirName string) error {
	SAFFolderName := dirName + "-SAF"
	SAFExists, _ := FileExists(SAFFolderName)
	if SAFExists {
		os.RemoveAll(SAFFolderName)
	}

	err := os.Mkdir(SAFFolderName, 0766)
	if err != nil {
		return err
	}

	files, err := os.ReadDir(dirName)
	if err != nil {
		return err
	}

	var pdfFileNames []string
	var moved []string
	var missing []string

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".pdf") {
			pdfFileNames = append(pdfFileNames, file.Name())
		}
	}

	for index, row := range rows {
		itemFolder := SAFFolderName + "/item_" + strconv.Itoa(index+1)
		rowFilename := row["filename"]
		err := os.Mkdir(itemFolder, 0766)
		if err != nil {
			return err
		}

		writeContentsFile(itemFolder, rowFilename)
		writeXmlFile(itemFolder, row)

		rowFilenameBase := filepath.Base(rowFilename)
		fullCopyPath := filepath.Join(dirName, rowFilenameBase)

		err = CopyFile(fullCopyPath, itemFolder)
		if err != nil {
			missing = append(missing, rowFilename)
			continue
		}
		moved = append(moved, rowFilename)
	}
	if len(missing) > 0 {
		fmt.Println(Red + "These files from the CSV could not be moved:" + Reset)
		for _, file := range missing {
			fmt.Println(file)
		}
		fmt.Println("Please check the filename field and ensure it matches the name of the actual file.\n")
	}

	if len(moved) < len(pdfFileNames) {
		fmt.Println(Red + "These PDF files where not moved into a SAF folder:" + Reset)
		for _, file := range pdfFileNames {
			if !slices.Contains(moved, file) {
				fmt.Println(file)
			}
		}
		fmt.Println("Please check the filename matches a record in the CSV file.\n")
	}
	return nil
}
