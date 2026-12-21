package safbuilder

func MapRow(headings []string, data []string) map[string]string {
	row := make(map[string]string)

	for index, heading := range headings {
		row[heading] = data[index]
	}

	return row
}
