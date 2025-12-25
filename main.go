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
	organizefolder(*path)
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

func organizefolder(targetfolder string) {

	files, err := os.ReadDir(targetfolder)
	checkerr(err)

	noOfFiles := 0

	for _, filesandfolder := range files {

		if !filesandfolder.IsDir() {

			fileinfo, err := filesandfolder.Info()
			checkerr(err)

			//now we get the full file path

			oldpath := filepath.Join(targetfolder, fileinfo.Name())
			fileExt := filepath.Ext(oldpath)

			//case to move file based on extension

			switch fileExt {

			case ".png", ".jpg", ".jpeg":
				newpath := filepath.Join(targetfolder, "Images", fileinfo.Name())
				err := os.Rename(oldpath, newpath)
				checkerr(err)
				noOfFiles++
			case ".mp4", ".mov", ".avi", ".amv":
				newpath := filepath.Join(targetfolder, "Videos", fileinfo.Name())
				err := os.Rename(oldpath, newpath)
				checkerr(err)
				noOfFiles++
			case ".pdf", ".docx", ".csv", ".xlsx":
				newpath := filepath.Join(targetfolder, "Docs", fileinfo.Name())
				err := os.Rename(oldpath, newpath)
				checkerr(err)
				noOfFiles++
			case ".mp3", ".wav", ".aac":
				newpath := filepath.Join(targetfolder, "Music", fileinfo.Name())
				err := os.Rename(oldpath, newpath)
				checkerr(err)
				noOfFiles++
			default:
				newpath := filepath.Join(targetfolder, "Others", fileinfo.Name())
				err := os.Rename(oldpath, newpath)
				checkerr(err)
				noOfFiles++
			}
		}

	}

	if noOfFiles > 0 {
		fmt.Printf("%v no of files moved", noOfFiles)
	} else {
		fmt.Println("No files moved")
	}

}
