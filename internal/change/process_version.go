package change

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

type ProcessVersion struct {
	Seen    Instant
	Version Version
}

type Version struct {
	Aoni     string
	Settings SettingsDigest
	Rules    DirectoryDigests
	Checks   DirectoryDigests
	Policies DirectoryDigests
}

//sumtype:decl
type SettingsDigest interface {
	settingsDigest()
}

//sumtype:decl
type DirectoryDigests interface {
	directoryDigests()
}

//sumtype:decl
type FileDigest interface {
	fileDigest()
}

type Digest string

type Undigested struct{}

type NoSettings struct{}

type FileDigests map[string]FileDigest

type Unlistable struct{}

func (Digest) settingsDigest()     {}
func (Undigested) settingsDigest() {}
func (NoSettings) settingsDigest() {}

func (FileDigests) directoryDigests() {}
func (Unlistable) directoryDigests()  {}

func (Digest) fileDigest()     {}
func (Undigested) fileDigest() {}

func (Undigested) MarshalJSON() ([]byte, error) { return []byte("null"), nil }
func (Unlistable) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

func (p ProcessVersion) Happenings(Course) []Happening {
	return []Happening{p}
}

var digest = regexp.MustCompile(`^[0-9a-f]{16}$`)

func (d *Digest) UnmarshalText(text []byte) error {
	if !digest.Match(text) {
		return fmt.Errorf("a digest is 16 hexadecimal digits in lower case: %q", text)
	}
	*d = Digest(text)
	return nil
}

func ParseProcessVersion(aoni string, files ProcessFiles, seen Instant) (ProcessVersion, error) {
	version := Version{Aoni: aoni}
	switch s := files.Settings.(type) {
	case NoFile:
		version.Settings = NoSettings{}
	case FileUnread:
		version.Settings = Undigested{}
	case FileContent:
		version.Settings = s.Digest()
	}
	rules, rulesErr := ParseDirectoryDigests(files.Rules)
	checks, checksErr := ParseDirectoryDigests(files.Checks)
	policies, policiesErr := ParseDirectoryDigests(files.Policies)
	version.Rules, version.Checks, version.Policies = rules, checks, policies
	return ProcessVersion{Seen: seen, Version: version}, errors.Join(rulesErr, checksErr, policiesErr)
}

func ParseDirectoryDigests(directory DirectoryReading) (DirectoryDigests, error) {
	switch d := directory.(type) {
	case DirectoryUnlisted:
		return Unlistable{}, nil
	case DirectoryListed:
		digests := make(FileDigests, len(d))
		for _, file := range d {
			if !utf8.ValidString(file.Name) {
				return nil, fmt.Errorf("the name of the file %q.toml is not UTF-8", file.Name)
			}
			switch r := file.Reading.(type) {
			case FileUnread:
				digests[file.Name] = Undigested{}
			case FileContent:
				digests[file.Name] = r.Digest()
			}
		}
		return digests, nil
	}
	return nil, fmt.Errorf("the directory was not read: %v", directory)
}
