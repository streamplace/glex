package lexicon

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bluesky-social/indigo/atproto/syntax"
)

const spaceURIPrefix = "at:space/"

// validateSpaceURI implements the addressing rules in proposal 0016.
// A space-ref ends at the space key; at-uri also accepts a complete record
// address. Neither format accepts a space repo or collection on its own.
func validateSpaceURI(raw string, allowRecord bool) error {
	if len(raw) > 8192 {
		return errors.New("space URI is too long (8192 chars max)")
	}
	path, ok := strings.CutPrefix(raw, spaceURIPrefix)
	if !ok {
		return errors.New("space URI must start with at:space/")
	}
	var parts [6]string
	n := 0
	for part := range strings.SplitSeq(path, "/") {
		if n == len(parts) {
			return errors.New("space URI has too many path segments")
		}
		parts[n] = part
		n++
	}
	if n != 3 && !(allowRecord && n == 6) {
		return errors.New("space URI must address a space or, for at-uri, a complete record")
	}
	if _, err := syntax.ParseDID(parts[0]); err != nil {
		return fmt.Errorf("space URI authority: %w", err)
	}
	if _, err := syntax.ParseNSID(parts[1]); err != nil {
		return fmt.Errorf("space URI type: %w", err)
	}
	if _, err := syntax.ParseRecordKey(parts[2]); err != nil {
		return fmt.Errorf("space URI key: %w", err)
	}
	if n == 6 {
		if _, err := syntax.ParseDID(parts[3]); err != nil {
			return fmt.Errorf("space URI author: %w", err)
		}
		if _, err := syntax.ParseNSID(parts[4]); err != nil {
			return fmt.Errorf("space URI collection: %w", err)
		}
		if _, err := syntax.ParseRecordKey(parts[5]); err != nil {
			return fmt.Errorf("space URI record key: %w", err)
		}
	}
	return nil
}
