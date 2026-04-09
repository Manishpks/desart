package models

type Snapshot struct {
	Version   int                   `yaml:"version"`
	System    SystemInfo            `yaml:"system"`
	Languages map[string]Language   `yaml:"languages,omitempty"`
	Tools     []Tool                `yaml:"tools,omitempty"`
	Editor    EditorInfo            `yaml:"editor,omitempty"`
	Env       EnvInfo               `yaml:"env,omitempty"`
	Custom    map[string]interface{} `yaml:"custom,omitempty"`
}

type SystemInfo struct {
	OS   string `yaml:"os"`
	Arch string `yaml:"arch"`
	Shell string `yaml:"shell"`
}

type Language struct {
	Version        string   `yaml:"version,omitempty"`
	PackageManager string   `yaml:"package_manager,omitempty"`
	Packages       []string `yaml:"packages,omitempty"`
}

type Tool struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version,omitempty"`
}

type EditorInfo struct {
	VsCode *EditorConfig `yaml:"vscode,omitempty"`
}

type EditorConfig struct {
	Extensions []string `yaml:"extensions,omitempty"`
}

type EnvInfo struct {
	Files []string `yaml:"files,omitempty"`
}

func NewSnapshot() *Snapshot {
	return &Snapshot{
		Version:   1,
		Languages: make(map[string]Language),
		Tools:     make([]Tool, 0),
		Custom:    make(map[string]interface{}),
	}
}
