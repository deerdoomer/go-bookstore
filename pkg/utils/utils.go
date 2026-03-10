package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func ParseBody(r *http.Request, X interface{}) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("error: %v in ParseBody io.ReadAll\n", err)
		return
	}
	err = json.Unmarshal([]byte(body), X)
	if err != nil {
		fmt.Printf("error: %v in ParseBody json.Unmarshal\n", err)
		return
	}
}
