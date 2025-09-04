
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "dcloud ok")
    })
    log.Println("decentralized cloud service running :8080")
    http.ListenAndServe(":8080", nil)
}
