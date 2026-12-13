package handler

import (
	"encoding/json"
	"net/http"
)

// writeJSON sends a value as a JSON reponse with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeErr sends an error as {"error": "message"}, the format of the API contract.
func writeErr(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// maxBodyBytes is far above the largest request of the API.
const maxBodyBytes = 1 << 20

// readJSON decodes the request body into v. It rejects unknown fields and bodies over maxBodyBytes.
func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
