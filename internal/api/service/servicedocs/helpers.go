package servicedocs

import ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"

func findFieldIdx(fields []FieldDoc, target ts.FieldName) int {
	for i := range len(fields) {
		if fields[i].Field == target {
			return i
		}
	}

	return -1
}