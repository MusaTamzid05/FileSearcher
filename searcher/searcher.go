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

func (f *FileSearcher) Search(target string) error {
    dir, err := os.Open(f.dirPath)

    if err != nil {
        return fmt.Errorf("Error opening dir %s", err)
    }

    files, err := dir.ReadDir(-1)

    if err != nil {
        return fmt.Errorf("Error reading dir ", err)
    }

    dirAnalyzer := DirAnalyzer{}

    for _, file := range files {
        currentFilePath := filepath.Join(f.dirPath, file.Name())

        if file.IsDir() {
            size, err := dirAnalyzer.GetSize(currentFilePath)

            if size >= 1024 {
                log.Println(currentFilePath, "size ", size, " is greater than 1GB")

            }


            childFileSearcher := NewFileSearcher(currentFilePath)
            err = childFileSearcher.Search(target)

            if err != nil {
                log.Println(err)
            }

            continue
        }
        if file.Name() == target {
            log.Println("Found ", target)
            size, _:= GetFileSize(currentFilePath)
            log.Println(currentFilePath, " = ", size)
        }
    }

    return nil

}
