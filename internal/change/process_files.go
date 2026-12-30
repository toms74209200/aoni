package change

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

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

func (c FileContent) Digest() Digest {
	sum := sha256.Sum256(bytes.ReplaceAll(c, []byte("\r\n"), []byte("\n")))
	return Digest(hex.EncodeToString(sum[:8]))
}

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

func (p ProcessFiles) Unread() error {
	unread := []error{}
	switch s := p.Settings.(type) {
	case FileUnread:
		unread = append(unread, s.Err)
	case FileContent, NoFile:
	}
	for _, directory := range []DirectoryReading{p.Rules, p.Checks, p.Policies} {
		switch d := directory.(type) {
		case DirectoryUnlisted:
			unread = append(unread, d.Err)
		case DirectoryListed:
			for _, file := range d {
				switch r := file.Reading.(type) {
				case FileUnread:
					unread = append(unread, r.Err)
				case FileContent:
				}
			}
		}
	}
	return errors.Join(unread...)
}
