package sources

// What the sources command asks of the list: which sources a call
// names, which the research data cites, and where the shelf is.

import (
	"fmt"
	"path/filepath"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/slayer-engine/scrith/slayerconfig"
)

// treeFolder is the folder beside the list that holds the committed
// sources.
const treeFolder = "shelf"

// Choose is the sources named by keys, or every source when none is
// named. A key the list does not hold is refused.
func (list List) Choose(keys []string) ([]Source, error) {
	if len(keys) == 0 {
		return list.Sources(), nil
	}
	var picked []Source
	for _, key := range keys {
		source, found := list.Find(key)
		if !found {
			return nil, fmt.Errorf("%s is not in the list", key)
		}
		picked = append(picked, source)
	}
	return picked, nil
}

// Citations is the sources the research data cites, each once, in the
// order they are first cited. A number that cites a source the list does
// not hold is refused.
func Citations(list List, data numbers.Numbers) ([]Source, error) {
	seen := make(map[string]bool)
	var picked []Source
	for _, number := range data {
		source, err := Cited(list, number)
		if err != nil {
			return nil, err
		}
		if !seen[source.Key()] {
			picked = append(picked, source)
			seen[source.Key()] = true
		}
	}
	return picked, nil
}

// ShelfFor is the directory of the citation shelf for a list: the one
// SLAYER_SHELF names, which wins, or the shelf folder beside the list
// when it is unset. A value that is set and not usable is refused.
func ShelfFor(list string) (string, error) {
	dir, err := Here()
	if err == nil {
		return dir, nil
	}
	if slayerconfig.Getenv(Placed) == "" {
		return filepath.Join(filepath.Dir(list), treeFolder), nil
	}
	return "", err
}
