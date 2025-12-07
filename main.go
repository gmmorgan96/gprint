package main

import (
	"fmt"
	"io/ioutil"
	"os/exec"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("GPrint Foler Printer")

	w.Resize(fyne.NewSize(800, 600))

	selectedFolderLabel := widget.NewLabel("No folder selected")
	fileListLabel := widget.NewLabel("Files will appear here...")

	var path string

	openFolderButton := widget.NewButton("Open Folder", func() {
		dialog.ShowFolderOpen(func(listableURI fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if listableURI == nil {
				// User cancelled the dialog
				return
			}

			selectedFolderLabel.SetText("Selected Folder: " + listableURI.Path())

			// Now, list the files in the selected folder
			path = listableURI.Path()
			listFilesInFolder(listableURI.Path(), fileListLabel)

		}, w)
	})

	printButton := widget.NewButton("Print Files", func() {
		fmt.Println("Clicked...")
		//print all files
		files, err := ioutil.ReadDir(path)
		if err != nil {
			// outputLabel.SetText(fmt.Sprintf("Error listing files: %v", err))
			return
		}

		// var fileNames string
		for _, file := range files {
			fl := path + "/" + file.Name()
			cmd := fmt.Sprintf("lpr %s", fl)
			output, err := exec.Command("/bin/sh", "-c", cmd).CombinedOutput()
			if err != nil {
				fmt.Println(err.Error())
			}
			fmt.Println(string(output))
			fmt.Println("Printing ", fl)
		}
	})

	content := container.NewVBox(
		selectedFolderLabel,
		openFolderButton,
		printButton,
		fileListLabel,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

// 2. Listing Files using Go's os/ioutil package:

func listFilesInFolder(folderPath string, outputLabel *widget.Label) {
	files, err := ioutil.ReadDir(folderPath)
	if err != nil {
		outputLabel.SetText(fmt.Sprintf("Error listing files: %v", err))
		return
	}

	var fileNames string
	for _, file := range files {
		fileNames += file.Name() + "\n"
	}
	outputLabel.SetText(fileNames)
}
