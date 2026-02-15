package app

import (
	"encoding/json"
	"os"

	"github.com/JosiahRoss/aardwolf-go-client/internal/store"
)

type Export struct {
	StateScopes map[string]map[string]string `json:"state_scopes"`
}

func ExportStateJSON(path string, st *store.Store) error {
	// Gather a few known scopes plus whatever is present.
	scopes := []string{"char", "quest", "group", "gmcp", "tag", "tagblock", "tag.stats"}
	out := Export{StateScopes: map[string]map[string]string{}}
	for _, sc := range scopes {
		kv, err := st.GetStateScope(sc)
		if err != nil {
			return err
		}
		if len(kv) > 0 {
			out.StateScopes[sc] = kv
		}
	}

	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

