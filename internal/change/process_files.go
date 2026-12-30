package change

import "fmt"

type ProcessFiles struct {
	Settings SettingsReading
	Rules    DirectoryReading
	Checks   DirectoryReading
	Policies DirectoryReading
}

//sumtype:decl
type SettingsReading interface {
	settingsReading()
}

//sumtype:decl
type DirectoryReading interface {
	directoryReading()
}

//sumtype:decl
type FileReading interface {
	fileReading()
}

type FileContent []byte

type FileUnread struct {
	Err error
}

type NoFile struct{}

type ProcessFile struct {
	Name    string
	Reading FileReading
}

type DirectoryListed []ProcessFile

type DirectoryUnlisted struct {
	Err error
}

func (FileContent) settingsReading() {}
func (FileUnread) settingsReading()  {}
func (NoFile) settingsReading()      {}

func (DirectoryListed) directoryReading()   {}
func (DirectoryUnlisted) directoryReading() {}

func (FileContent) fileReading() {}
func (FileUnread) fileReading()  {}

func ParseReadable[File ~struct {
	Name    string
	Content []byte
}](directory DirectoryReading) ([]File, error) {
	switch d := directory.(type) {
	case DirectoryUnlisted:
		return nil, d.Err
	case DirectoryListed:
		files := make([]File, 0, len(d))
		for _, file := range d {
			switch r := file.Reading.(type) {
			case FileUnread:
				return nil, r.Err
			case FileContent:
				files = append(files, File{Name: file.Name, Content: r})
			}
		}
		return files, nil
	}
	return nil, fmt.Errorf("the directory was not read: %v", directory)
}
