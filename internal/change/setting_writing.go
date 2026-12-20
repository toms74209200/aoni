package change

//sumtype:decl
type Setting interface {
	setting()
}

func (RecommendedPolicy) setting() {}
func (RuleFile) setting()          {}
func (CheckFile) setting()         {}
func (ViewsSettings) setting()     {}

//sumtype:decl
type SettingWriting interface {
	settingWriting()
}

type SettingWritten struct {
	Path string
}

type SettingKept struct {
	Path string
}

type SettingUnwritten struct {
	Path string
	Err  error
}

func (SettingWritten) settingWriting()   {}
func (SettingKept) settingWriting()      {}
func (SettingUnwritten) settingWriting() {}
