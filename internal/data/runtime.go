package data

import (
	"fmt"
	"strconv"
)

type Runtime int

func (r Runtime) MarshalJSON() ([]byte, error) {
	formated := fmt.Sprintf("%d mins", r)
	jsonQuoted := strconv.Quote(formated) // the string has to be surrounded by double quotes, to be encoded correctly, otherwise it will return an error
	return []byte(jsonQuoted), nil
}
