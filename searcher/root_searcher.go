package searcher

import (
    "os"
    "fmt"
    "log"
    "io/fs"
    "sync"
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


    batches := r.PrepareGoRoutineBatches(entries)
    var wg sync.WaitGroup

    for _, batch := range batches {
        wg.Add(1)
        go r.search(batch, target, &wg)
    }

    wg.Wait()
    log.Println("all worker have finished")

    return nil



}


func (r *RootSearcher) PrepareGoRoutineBatches(entries []fs.DirEntry) [][]fs.DirEntry {
    batches :=[][]fs.DirEntry{}
    totalDataPerGoRoutine := len(entries) / r.workerCount
    currentBatch := []fs.DirEntry{}

    for _, entry := range entries {
        currentBatch = append(currentBatch, entry)

        if len(currentBatch) == totalDataPerGoRoutine {
            batches = append(batches, currentBatch)
            currentBatch = []fs.DirEntry{}
        }
    }

    if len(currentBatch) != 0 {
        batches = append(batches, currentBatch)
    }
    return batches

}

func (r *RootSearcher) search(entries []fs.DirEntry, target string, wg *sync.WaitGroup) error {
    defer wg.Done()
    searcher := NewSearcher(r.path, entries)
    targetFound, err := searcher.Search(target)

    if targetFound {
        log.Println("target found")
    }

    return err

}
