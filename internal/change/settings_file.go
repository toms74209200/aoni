package change

import "github.com/BurntSushi/toml"

type SettingsFile interface {
	decode(key settingsKey, into any) error
}

type settingsKey string

type settingsTables struct {
	meta toml.MetaData
	keys map[settingsKey]toml.Primitive
}

type settingsNotTOML struct {
	err error
}

func ParseSettingsFile(content []byte) SettingsFile {
	keys := map[settingsKey]toml.Primitive{}
	meta, err := toml.Decode(string(content), &keys)
	if err != nil {
		return settingsNotTOML{err: err}
	}
	return settingsTables{meta: meta, keys: keys}
}

func (t settingsTables) decode(key settingsKey, into any) error {
	primitive, given := t.keys[key]
	if !given {
		return nil
	}
	return t.meta.PrimitiveDecode(primitive, into)
}

func (n settingsNotTOML) decode(settingsKey, any) error {
	return n.err
}
