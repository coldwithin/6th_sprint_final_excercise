package service

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) bool {
	return !strings.ContainsFunc(
		s,
		func(r rune) bool {
			return r != '-' && r != '.' && r != ' '
		},
	)
}

func Convert(src io.Reader) ([]byte, error) {
	scanner := bufio.NewScanner(src)
	buf := new(bytes.Buffer)

	for scanner.Scan() {
		var s string

		if isMorse(scanner.Text()) {
			s = morse.ToText(scanner.Text())
		} else {
			s = morse.ToMorse(scanner.Text())
		}
		_, err := fmt.Fprintln(buf, s)

		if err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}
