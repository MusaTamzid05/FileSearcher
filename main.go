package main

import (
    "file_searcher.com/searcher"
)


func main() {
    path := "/home/musa/python_pro"
    searcher := searcher.NewFileSearcher(path)
    searcher.Search("world.go")
}
