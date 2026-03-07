package types

type Metadata struct {
	Name           string          `json:"name"`
	Slug           string          `json:"slug"`
	Type           string          `json:"type"`
	Description    string          `json:"description"`
	Updateable     bool            `json:"updateable"`
	Privileged     bool            `json:"privileged"`
	InterfacePort  int             `json:"interface_port"`
	Documentation  string          `json:"documentation"`
	Website        string          `json:"website"`
	Logo           string          `json:"logo"`
	ConfigPath     string          `json:"config_path"`
	InstallMethods []InstallMethod `json:"install_methods"`
	Notes          []Note          `json:"notes"`
}

type InstallMethod struct {
	Type      string    `json:"type"`
	Script    string    `json:"script"`
	Resources Resources `json:"resources"`
}

type Resources struct {
	CPU     int    `json:"cpu"`
	RAM     int    `json:"ram"`
	HDD     int    `json:"hdd"`
	OS      string `json:"os"`
	Version string `json:"version"`
}

type Note struct {
	Text string `json:"text"`
	Type string `json:"type"`
}
