package searcher

import (
    "os"
    "log"
    "fmt"
    "path/filepath"
    "io/fs"
)

type DirSearcher struct {
    dirPath string
}

func NewDirSearcher(dirPath string) *DirSearcher{
    return &DirSearcher{dirPath: dirPath}
}

func (d *DirSearcher) Search(target string) (bool, error){
    dir, err := os.Open(d.dirPath)
    targetFound := false

    if err != nil {
        return false, fmt.Errorf("Error opening dir %s", err)
    }

    files, err := dir.ReadDir(-1)

    if err != nil {
        return false, fmt.Errorf("Error reading dir ", err)
    }


    for _, file := range files {
        currentFilePath := filepath.Join(d.dirPath, file.Name())

        if file.IsDir() {
            childFileSearcher := NewDirSearcher(currentFilePath)
            targetFound, err = childFileSearcher.Search(target)

            if err != nil {
                log.Println(err)
            }

            continue
        }

        if file.Name() == target {
            path := filepath.Join(d.dirPath, file.Name())
            log.Println("Found ", target, " path ", path)
            targetFound = true
            break
        }
    }

    return targetFound, nil

}

type Searcher struct {
    dirEntries []fs.DirEntry
    path string

}

func NewSearcher(path string, dirEntries []fs.DirEntry) *Searcher {
    return &Searcher{path: path, dirEntries: dirEntries}
}


func (s *Searcher) Search(target string) (bool, error){
    targetFound := false
    var err error


    for _, dirEntry := range s.dirEntries {
        currentFilePath := filepath.Join(s.path, dirEntry.Name())

        if dirEntry.IsDir() {
            childSearcher := NewDirSearcher(currentFilePath)
            targetFound, err = childSearcher.Search(target)

            if err != nil {
                log.Println(err)
            }

            continue
        }
        if dirEntry.Name() == target {
            path := filepath.Join(s.path, dirEntry.Name())
            log.Println("Found ", target, " path ", path)
            targetFound = true
            break
        }
    }

    return targetFound, nil

}












