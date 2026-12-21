package safbuilder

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
		return
	}

	rows, err := ReadCsv(filename)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(rows) == 0 {
		fmt.Println("No rows found in CSV file")
		return
	}

	mappedRows := []map[string]string{}
	for _, row := range rows[1:] {
		mappedRows = append(mappedRows, MapRow(rows[0], row))
	}

	error := CreateMetadataFolders(mappedRows, dirname)
	if error != nil {
		fmt.Println(error)
		return
	}

	fmt.Println("Press `enter` when finished.")

	fmt.Scanln()

}
