#!/usr/bin/env bash
set -euo pipefail

PORT="${1:-9090}"

echo "starting flaky upstream on :$PORT"
cat <<EOF > /tmp/flaky_upstream.go
package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if rand.Intn(100) < 35 {
			http.Error(w, "flaky upstream failure", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	_ = http.ListenAndServe(fmt.Sprintf(":%s", "${PORT}"), nil)
}
EOF
go run /tmp/flaky_upstream.go
