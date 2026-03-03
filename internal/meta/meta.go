package meta

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func FromFile(filePath string, extension string) (version int, description string, err error) {
	name, found := strings.CutSuffix(filepath.Base(filePath), "."+extension)
	if !found {
		return version, description, fmt.Errorf("unable to parse migration file name %s", filePath)
	}

	fields := strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})

	if len(fields) == 0 {
		return version, description, fmt.Errorf("unable to parse migration file name %s", filePath)
	}

	version, err = strconv.Atoi(fields[0])
	if err != nil {
		return version, description, fmt.Errorf("unable to parse migration file name %s: %w", filePath, err)
	}

	caser := cases.Title(language.AmericanEnglish, cases.NoLower)
	description = caser.String(strings.Join(fields[1:], " "))

	return version, description, nil
}
