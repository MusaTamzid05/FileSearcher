package searcher

import (
    "os"
    "log"
    "path/filepath"
)

type FileSearcher struct {
    dirPath string
}

func NewFileSearcher(dirPath string) *FileSearcher {
    return &FileSearcher{dirPath: dirPath}
}

func (f *FileSearcher) Search(target string) error {
    dir, err := os.Open(f.dirPath)

    if err != nil {
        log.Println("Error openning dir ", err)
        return err
    }

    files, err := dir.ReadDir(-1)

    if err != nil {
        log.Println("Error reading dir ", err)
        return err
    }

    for _, file := range files {

        if file.IsDir() {
            childDirPath := filepath.Join(f.dirPath, file.Name())
            childFileSearcher := NewFileSearcher(childDirPath)
            err = childFileSearcher.Search(target)

            if err != nil {
                log.Println(err)
            }

            continue
        }
        if file.Name() == target {
            log.Println("Found ", target)
            path := filepath.Join(f.dirPath, target)
            log.Println(path)
        }
    }

    return nil

}
