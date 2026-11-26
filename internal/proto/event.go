package proto

// Event is protocol v1. The worker accepts this shape and ignores unknown fields.
type Event struct {
	V         int        `json:"v"`
	Kind      string     `json:"kind"`
	ID        string     `json:"id,omitempty"`
	InstallID string     `json:"install_id"`
	Char      string     `json:"char,omitempty"`
	Class     string     `json:"class,omitempty"`
	Level     int        `json:"level,omitempty"`
	Zone      string     `json:"zone,omitempty"`
	TS        int64      `json:"ts"`
	Test      bool       `json:"test,omitempty"`
	Launcher  string     `json:"launcher,omitempty"`
	Host      string     `json:"host,omitempty"`
	Gear      []GearSlot `json:"gear,omitempty"`
}

type GearSlot struct {
	Slot    int    `json:"slot"`
	Item    int    `json:"item"`
	Name    string `json:"name"`
	Quality int    `json:"quality"`
	Ilvl    int    `json:"ilvl"`
	Enchant int    `json:"enchant"`
}
