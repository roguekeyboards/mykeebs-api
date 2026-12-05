package lookup

// Category identifies a lookup category by name.
type Category string

// Category names, matching internal/lookup/data/.
const (
	// CategoryVisibility is listed like any other category but never
	// validated against: [github.com/roguekeyboards/mykeebs-api/internal/repository.Visibility]
	// is a closed enum.
	CategoryVisibility                  Category = "visibility"
	CategoryKeyboardPCBAssemblyType     Category = "keyboard_pcb_assembly_type"
	CategoryKeyboardPCBConnectivityType Category = "keyboard_pcb_connectivity_type"
	CategoryKeyboardSize                Category = "keyboard_size"
	CategoryKeyboardLayout              Category = "keyboard_layout"
	CategoryKeyboardCaseMaterial        Category = "keyboard_case_material"
	CategoryKeyboardPlateMaterial       Category = "keyboard_plate_material"
	CategoryKeyboardWeightMaterial      Category = "keyboard_weight_material"
	CategoryKeyboardPCBFirmware         Category = "keyboard_pcb_firmware"
	CategorySwitchType                  Category = "switch_type"
	CategorySwitchMaterial              Category = "switch_material"
	CategorySwitchSpringMaterial        Category = "switch_spring_material"
	CategorySwitchLube                  Category = "switch_lube"
	CategorySwitchFilmBrand             Category = "switch_film_brand"
	CategorySwitchFilmMaterial          Category = "switch_film_material"
	CategoryKeycapProfile               Category = "keycap_profile"
	CategoryKeycapMaterial              Category = "keycap_material"
	CategoryKeycapLegendMethod          Category = "keycap_legend_method"
	CategoryKeycapSize                  Category = "keycap_size"
	CategoryKeycapRow                   Category = "keycap_row"
	CategoryArtisanMaterial             Category = "artisan_material"
	CategoryDeskmatMaterial             Category = "deskmat_material"
	CategoryVendor                      Category = "vendor"
	CategoryOrderStatus                 Category = "order_status"
	CategoryBuildStabilizer             Category = "build_stabilizer"
	CategoryBuildStabilizerMountType    Category = "build_stabilizer_mount_type"
	CategoryBuildCaseMountType          Category = "build_case_mount_type"
	CategoryBuildDurometer              Category = "build_durometer"
	CategoryBuildType                   Category = "build_type"
	CategoryECDomeMaterial              Category = "ec_dome_material"
	CategoryECRingMaterial              Category = "ec_ring_material"
	CategoryImageContentType            Category = "image_content_type"
)
