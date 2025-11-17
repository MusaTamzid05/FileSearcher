package main

import (
    "file_searcher.com/searcher"
)


func main() {
    path := "/home/musa/python_pro/trainer_package"
    rootSearcher := searcher.NewRootSearcher(1 ,path)
    rootSearcher.Search("pipeline.py")
}
