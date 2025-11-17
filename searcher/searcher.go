package searcher

import (
    "os"
    "log"
    "fmt"
    "path/filepath"
)

type FileSearcher struct {
    dirPath string
}

func NewFileSearcher(dirPath string) *FileSearcher {
    return &FileSearcher{dirPath: dirPath}
}

func (f *FileSearcher) Search(target string) (bool, error){
    dir, err := os.Open(f.dirPath)
    targetFound := false

    if err != nil {
        return false, fmt.Errorf("Error opening dir %s", err)
    }

    files, err := dir.ReadDir(-1)

    if err != nil {
        return false, fmt.Errorf("Error reading dir ", err)
    }


    for _, file := range files {
        currentFilePath := filepath.Join(f.dirPath, file.Name())

        if file.IsDir() {
            childFileSearcher := NewFileSearcher(currentFilePath)
            targetFound, err = childFileSearcher.Search(target)

            if err != nil {
                log.Println(err)
            }

            continue
        }
        if file.Name() == target {
            path := filepath.Join(f.dirPath, file.Name())
            log.Println("Found ", target, " path ", path)
            targetFound = true
            break
        }
    }

    return targetFound, nil

}
