package main

import (
	"fmt"

	"github.com/egoist/mygo"
)

type mygoExportPicker struct {
	window *mygo.Window
}

func (p mygoExportPicker) ChooseFileDestination(suggestedFilename string) (string, error) {
	destination, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:            p.window,
		DefaultPath:       suggestedFilename,
		CreateDirectories: true,
	})
	if err != nil {
		return "", fmt.Errorf("open save dialog: %w", err)
	}
	return destination, nil
}
