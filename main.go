package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"
)

type Simple struct {
    Name        string
    Description string
    Url         string
}

func SimpleFactory(host string) Simple {
    return Simple{"Hello", "World", host}
}

func handler(w http.ResponseWriter, r *http.Request) {
    simple := SimpleFactory(r.Host) // refactored code
    
    //Simple{"Hello", "Teacher", r.Host}

    jsonOutput, _ := json.Marshal(simple)

    w.Header().Set("Content-Type", "application/json")

    fmt.Fprintln(w, string(jsonOutput))
}

func checkHealth() error {
    client := http.Client{
        Timeout: 1500 * time.Millisecond,
    }

    response, err := client.Get("http://127.0.0.1:4444/")
    if err != nil {
        return err
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        return fmt.Errorf("unexpected HTTP status: %s", response.Status)
    }

    return nil
}

func main() {
    if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
        if err := checkHealth(); err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
        }
        os.Exit(0)
    }

    fmt.Println("Server started on port 4444")
    http.HandleFunc("/", handler)
    log.Fatal(http.ListenAndServe(":4444", nil))
}