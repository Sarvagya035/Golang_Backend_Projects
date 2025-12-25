package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func checkerr(err error) {

	if err != nil {

		fmt.Println("Error happened", err)
		os.Exit(1)
	}

}

func main() {

	path := flag.String("path", ".", "This is the path of directory you are entering")
	flag.Parse()

	//check whether path is valid or not

	fileInfo, err := os.Stat(*path) //.stat checks a file or directory on disk and returns information about it.
	checkerr(err)

	//check whether given path is a directory or not

	if !fileInfo.IsDir() {
		fmt.Println("Given path is not a Directory")
		return
	}

	createDefaultFolders(*path)
}

func createDefaultFolders(targetfolder string) {

	defaultFolders := []string{"Music", "Videos", "Docs", "Images", "Others"}

	for _, folder := range defaultFolders {

		folderpath := filepath.Join(targetfolder, folder)

		_, err := os.Stat(folderpath)
		if os.IsNotExist(err) {
			er := os.Mkdir(folderpath, 0755)
			if er != nil {
				fmt.Println("Error creating folder", er)
			}
		}
	}
}
