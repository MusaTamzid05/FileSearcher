package searcher

import (
    "os"
    "log"
    "fmt"
)

func GetFileSize(path string) (float64, error){
    // return size in mb
    fileInfo, err := os.Stat(path)

    if err != nil {
        log.Println("Error getting stats for ", path)
        return 0, err
    }

    size := float64(fileInfo.Size())
    size = (size / 1024) / 1024
    return size, nil
}

type DirAnalyzer struct {

}

func (d *DirAnalyzer) GetSize(path string) (int64, error) {
    entries, err := os.ReadDir(path)

    if err != nil {
        return 0, fmt.Errorf("Error reading files for %s : %w", path, err)
    }
    var size int64

    for _, entry := range  entries {
        info, err := entry.Info()

        if err != nil {
            log.Println("Error in reading ", entry.Name(), " ", err)
        }

        size += info.Size()
    }

    size = size / 1024 / 1024

    return size, nil

}
