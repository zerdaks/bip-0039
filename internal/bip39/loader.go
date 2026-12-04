package bip39

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// LoadWordList returns the words in the named file in fsys, one per line,
// with surrounding whitespace and any byte order mark removed.
func LoadWordList(fsys fs.FS, name string) ([]string, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, fmt.Errorf("failed to open word list: %w", err)
	}

	scanner := bufio.NewScanner(f)
	var words []string
	for scanner.Scan() {
		words = append(words, strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff")))
	}

	if err := errors.Join(scanner.Err(), f.Close()); err != nil {
		return nil, fmt.Errorf("failed to read word list: %w", err)
	}

	return words, nil
}
