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
    totalEntries := len(entries)
    log.Println("Total Entries ", totalEntries)

    for index, entry := range entries {
        log.Println(index, " = ", entry)
    }
    totalDataPerGoRoutine := totalEntries / r.workerCount

    batches :=[][]fs.DirEntry{}

    for index := 0; index <= totalEntries; index += totalDataPerGoRoutine {
        start := index
        end := index + totalDataPerGoRoutine
        if end > totalEntries {
            end = totalEntries 

        }

        log.Println(start, end)
        currentBatch := entries[start: end]
        log.Println(currentBatch)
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
