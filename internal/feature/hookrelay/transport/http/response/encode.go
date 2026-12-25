package response

import (
	"encoding/json"
	"net/http"
)

func encode(w http.ResponseWriter, value any) error {
	return json.NewEncoder(w).Encode(value)
}
