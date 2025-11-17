package main

import (
    "file_searcher.com/searcher"
)


func main() {
    path := "/home/musa/python_pro/trainer_package"
    searcher := searcher.NewFileSearcher(path)
    searcher.Search("pipeline.py")
}
