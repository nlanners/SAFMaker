package main

import (
	"fmt"
)

func main() {
	dirname := ""
	fmt.Printf("Directory name: ")
	fmt.Scanln(&dirname)

	_, filename, err := FindCsv(dirname)
	if err != nil {
		fmt.Println(err)
	}

	rows, err := ReadCsv(filename)
	if err != nil {
		fmt.Print(err)
	}

	if len(rows) == 0 {
		fmt.Print("No rows found in CSV file")
	}

	mappedRows := []map[string]string{}
	for _, row := range rows[1:] {
		mappedRows = append(mappedRows, MapRow(rows[0], row))
	}

	error := CreateMetadataFolders(mappedRows, dirname)
	if error != nil {
		fmt.Print(error)
	}

}
