package repository

// RefType identifies which of a Build's reference fields a ref-marker points
// at.
type RefType string

const (
	// RefTypeKeyboard marks a marker for a Build's Keyboard field.
	RefTypeKeyboard RefType = "keyboard"
	// RefTypeSwitch marks a marker for one of a Build's Switches[] entries.
	RefTypeSwitch RefType = "switch"
	// RefTypeECPart marks a marker for one of a Build's ECParts[] entries.
	RefTypeECPart RefType = "ec_part"
	// RefTypeKeycapKit marks a marker for one of a Build's KeycapKits[]
	// entries.
	RefTypeKeycapKit RefType = "keycap_kit"
	// RefTypeArtisan marks a marker for one of a Build's Artisans[] ids.
	RefTypeArtisan RefType = "artisan"
)
