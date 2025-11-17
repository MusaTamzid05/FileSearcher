package searcher

import (
    "os"
    "fmt"
    "log"
)

type RootSearcher struct {
    workerCount int
    path string

}

func NewRootSearcher(workerCount int, path string) *RootSearcher {
    return &RootSearcher{workerCount: workerCount, path: path}
}

func (r *RootSearcher) Search(target string) error  {
    entries, err := os.ReadDir(r.path)

    if err != nil {
        return fmt.Errorf("Error Getting files from root dir %s", err)
    }

    searcher := NewSearcher(r.path, entries)
    targetFound, err := searcher.Search(target)

    if targetFound {
        log.Println("target found")
    }

    return err

}
