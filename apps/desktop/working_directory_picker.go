package main

import "github.com/egoist/mygo"

type mygoWorkingDirectoryPicker struct {
	window *mygo.Window
}

func (p mygoWorkingDirectoryPicker) ChooseWorkingDirectory() (string, error) {
	selected, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            p.window,
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if len(selected) == 0 {
		return "", nil
	}
	return selected[0], nil
}
