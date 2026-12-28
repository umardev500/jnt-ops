package user

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrInvalidCSV = errors.New("invalid user CSV")

var userCSVColumns = map[string]struct{}{
	"name": {}, "username": {}, "email": {}, "phone": {}, "role_names": {},
	"age": {}, "bio": {}, "job_title": {},
}

var requiredUserCSVColumns = []string{"username", "email", "phone", "role_names"}

func parseUserCSV(source io.Reader) ([]UserCSVRow, error) {
	reader := csv.NewReader(source)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w: CSV is empty", ErrInvalidCSV)
		}
		return nil, fmt.Errorf("%w: read CSV header: %v", ErrInvalidCSV, err)
	}

	columns := make(map[string]int, len(header))
	for index, value := range header {
		name := strings.TrimSpace(strings.TrimPrefix(value, "\uFEFF"))
		name = strings.ToLower(name)
		if name == "" {
			return nil, fmt.Errorf("%w: CSV header contains an empty column name", ErrInvalidCSV)
		}
		if _, supported := userCSVColumns[name]; !supported {
			return nil, fmt.Errorf("%w: unsupported CSV column %q", ErrInvalidCSV, name)
		}
		if _, duplicate := columns[name]; duplicate {
			return nil, fmt.Errorf("%w: duplicate CSV column %q", ErrInvalidCSV, name)
		}
		columns[name] = index
	}
	for _, name := range requiredUserCSVColumns {
		if _, exists := columns[name]; !exists {
			return nil, fmt.Errorf("%w: required CSV column %q is missing", ErrInvalidCSV, name)
		}
	}
	reader.FieldsPerRecord = len(header)

	rows := make([]UserCSVRow, 0)
	for rowNumber := 2; ; rowNumber++ {
		values, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: read CSV row %d: %v", ErrInvalidCSV, rowNumber, err)
		}
		value := func(name string) string {
			index, exists := columns[name]
			if !exists {
				return ""
			}
			return strings.TrimSpace(values[index])
		}
		rows = append(rows, UserCSVRow{
			RowNumber: rowNumber,
			Name:      value("name"), Username: value("username"), Email: value("email"),
			Phone: value("phone"), RoleNames: value("role_names"), Age: value("age"),
			Bio: value("bio"), JobTitle: value("job_title"),
		})
	}
	return rows, nil
}
