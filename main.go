package main

import (
    "file_searcher.com/searcher"
)


func main() {
    path := "/home/musa/go_workspace/src/google_file_system"
    searcher := searcher.NewFileSearcher(path)
    searcher.Search("master_server.go")
}
