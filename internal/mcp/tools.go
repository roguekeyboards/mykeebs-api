package mcp

import (
	"context"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/roguekeyboards/mykeebs-api/internal/accountdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

func registerTools(
	s *sdkmcp.Server,
	switchRepo repository.SwitchRepository,
	switchImageStore repository.SwitchImageStore,
	ecPartRepo repository.ECPartRepository,
	ecPartImageStore repository.ECPartImageStore,
	deskmatRepo repository.DeskmatRepository,
	deskmatImageStore repository.DeskmatImageStore,
	artisanRepo repository.ArtisanRepository,
	artisanImageStore repository.ArtisanImageStore,
	keyboardRepo repository.KeyboardRepository,
	keyboardImageStore repository.KeyboardImageStore,
	keycapSetRepo repository.KeycapSetRepository,
	imageStore repository.KeycapKitImageStore,
	buildRepo repository.BuildRepository,
	buildImageStore repository.BuildImageStore,
	profileRepo repository.ProfileRepository,
	profileImageStore repository.ProfileImageStore,
	account accountdelete.Account,
	uploads *uploadlimit.Limiter,
	publisher imagepublish.Syncer,
) {
	addTool(s, listLookupsTool, handleListLookups())
	addTool(s, getLookupTool, handleGetLookup())
	addTool(s, getProfileTool, handleGetProfile(profileRepo, profileImageStore))
	addTool(s, createProfileTool, handleCreateProfile(profileRepo, profileImageStore))
	addTool(s, updateProfileTool, handleUpdateProfile(profileRepo, profileImageStore, publisher))
	addTool(s, deleteProfileTool, handleDeleteProfile(account))
	addTool(s, listProfilesTool, handleListProfiles(profileRepo))
	addTool(s, setProfileImageTool, handleSetProfileImage(profileRepo, profileImageStore, uploads))
	addTool(s, deleteProfileImageTool, handleDeleteProfileImage(profileRepo, profileImageStore))
	addTool(s, listSwitchesTool, handleListSwitches(switchRepo, buildRepo, profileRepo))
	addTool(s, getSwitchTool, handleGetSwitch(switchRepo, switchImageStore, buildRepo, profileRepo))
	addTool(s, createSwitchTool, handleCreateSwitch(switchRepo, switchImageStore, profileRepo))
	addTool(s, updateSwitchTool, handleUpdateSwitch(switchRepo, switchImageStore, buildRepo, publisher, profileRepo))
	addTool(s, splitSwitchTool, handleSplitSwitch(switchRepo, switchImageStore, publisher, profileRepo))
	addTool(s, deleteSwitchTool, handleDeleteSwitch(switchRepo, buildRepo, buildImageStore, switchImageStore))
	addTool(s, setSwitchImageTool, handleSetSwitchImage(switchRepo, switchImageStore, uploads))
	addTool(s, deleteSwitchImageTool, handleDeleteSwitchImage(switchRepo, switchImageStore))
	addTool(s, listECPartsTool, handleListECParts(ecPartRepo, profileRepo))
	addTool(s, getECPartTool, handleGetECPart(ecPartRepo, ecPartImageStore, profileRepo))
	addTool(s, createECPartTool, handleCreateECPart(ecPartRepo, ecPartImageStore, profileRepo))
	addTool(s, updateECPartTool, handleUpdateECPart(ecPartRepo, ecPartImageStore, publisher, profileRepo))
	addTool(s, deleteECPartTool, handleDeleteECPart(ecPartRepo, buildRepo, buildImageStore, ecPartImageStore))
	addTool(s, setECPartImageTool, handleSetECPartImage(ecPartRepo, ecPartImageStore, uploads))
	addTool(s, deleteECPartImageTool, handleDeleteECPartImage(ecPartRepo, ecPartImageStore))
	addTool(s, listDeskmatsTool, handleListDeskmats(deskmatRepo, profileRepo))
	addTool(s, getDeskmatTool, handleGetDeskmat(deskmatRepo, keycapSetRepo, profileRepo))
	addTool(s, createDeskmatTool, handleCreateDeskmat(deskmatRepo, keycapSetRepo, profileRepo))
	addTool(s, updateDeskmatTool, handleUpdateDeskmat(deskmatRepo, keycapSetRepo, publisher, profileRepo))
	addTool(s, deleteDeskmatTool, handleDeleteDeskmat(deskmatRepo, deskmatImageStore))
	addTool(s, listDeskmatImagesTool, handleListDeskmatImages(deskmatRepo, deskmatImageStore))
	addTool(s, addDeskmatImageTool, handleAddDeskmatImage(deskmatRepo, deskmatImageStore, uploads))
	addTool(s, reorderDeskmatImagesTool, handleReorderDeskmatImages(deskmatRepo))
	addTool(s, deleteDeskmatImageTool, handleDeleteDeskmatImage(deskmatRepo, deskmatImageStore))
	addTool(s, listArtisansTool, handleListArtisans(artisanRepo, buildRepo, profileRepo))
	addTool(s, getArtisanTool, handleGetArtisan(artisanRepo, artisanImageStore, keycapSetRepo, buildRepo, profileRepo))
	addTool(s, createArtisanTool, handleCreateArtisan(artisanRepo, artisanImageStore, keycapSetRepo, profileRepo))
	addTool(s, updateArtisanTool, handleUpdateArtisan(artisanRepo, artisanImageStore, keycapSetRepo, buildRepo, publisher, profileRepo))
	addTool(s, deleteArtisanTool, handleDeleteArtisan(artisanRepo, buildRepo, buildImageStore, artisanImageStore))
	addTool(s, setArtisanImageTool, handleSetArtisanImage(artisanRepo, artisanImageStore, uploads))
	addTool(s, deleteArtisanImageTool, handleDeleteArtisanImage(artisanRepo, artisanImageStore))
	addTool(s, listKeyboardsTool, handleListKeyboards(keyboardRepo, profileRepo))
	addTool(s, getKeyboardTool, handleGetKeyboard(keyboardRepo, profileRepo))
	addTool(s, listKeyboardImagesTool, handleListKeyboardImages(keyboardRepo, keyboardImageStore))
	addTool(s, createKeyboardTool, handleCreateKeyboard(keyboardRepo, profileRepo))
	addTool(s, updateKeyboardTool, handleUpdateKeyboard(keyboardRepo, publisher, profileRepo))
	addTool(s, deleteKeyboardTool, handleDeleteKeyboard(keyboardRepo, buildRepo, buildImageStore, keyboardImageStore))
	addTool(s, createKeyboardPlateTool, handleCreateKeyboardPlate(keyboardRepo, profileRepo))
	addTool(s, updateKeyboardPlateTool, handleUpdateKeyboardPlate(keyboardRepo, profileRepo))
	addTool(s, deleteKeyboardPlateTool, handleDeleteKeyboardPlate(keyboardRepo, buildRepo, buildImageStore))
	addTool(s, createKeyboardPCBTool, handleCreateKeyboardPCB(keyboardRepo, profileRepo))
	addTool(s, updateKeyboardPCBTool, handleUpdateKeyboardPCB(keyboardRepo, profileRepo))
	addTool(s, deleteKeyboardPCBTool, handleDeleteKeyboardPCB(keyboardRepo, buildRepo, buildImageStore))
	addTool(s, addKeyboardImageTool, handleAddKeyboardImage(keyboardRepo, keyboardImageStore, uploads))
	addTool(s, reorderKeyboardImagesTool, handleReorderKeyboardImages(keyboardRepo))
	addTool(s, deleteKeyboardImageTool, handleDeleteKeyboardImage(keyboardRepo, keyboardImageStore))
	addTool(s, listKeycapSetsTool, handleListKeycapSets(keycapSetRepo, buildRepo, profileRepo))
	addTool(s, getKeycapSetTool, handleGetKeycapSet(keycapSetRepo, imageStore, buildRepo, profileRepo))
	addTool(s, createKeycapSetTool, handleCreateKeycapSet(keycapSetRepo, imageStore, profileRepo))
	addTool(s, updateKeycapSetTool, handleUpdateKeycapSet(keycapSetRepo, imageStore, buildRepo, publisher, profileRepo))
	addTool(s, deleteKeycapSetTool, handleDeleteKeycapSet(keycapSetRepo, buildRepo, buildImageStore, imageStore))
	addTool(s, createKeycapKitTool, handleCreateKeycapKit(keycapSetRepo, imageStore, profileRepo))
	addTool(s, updateKeycapKitTool, handleUpdateKeycapKit(keycapSetRepo, imageStore, profileRepo))
	addTool(s, deleteKeycapKitTool, handleDeleteKeycapKit(keycapSetRepo, buildRepo, buildImageStore, imageStore))
	addTool(s, setKeycapKitImageTool, handleSetKeycapKitImage(keycapSetRepo, imageStore, uploads))
	addTool(s, deleteKeycapKitImageTool, handleDeleteKeycapKitImage(keycapSetRepo, imageStore))
	addTool(s, createBuildTool, handleCreateBuild(buildRepo, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo, profileRepo))
	addTool(s, getBuildTool, handleGetBuild(buildRepo, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo, profileRepo))
	addTool(s, listBuildsTool, handleListBuilds(buildRepo, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo, profileRepo))
	addTool(s, updateBuildTool, handleUpdateBuild(buildRepo, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo, publisher, profileRepo))
	addTool(s, deleteBuildTool, handleDeleteBuild(buildRepo, buildImageStore))
	addTool(s, addBuildImageTool, handleAddBuildImage(buildRepo, buildImageStore, uploads))
	addTool(s, reorderBuildImagesTool, handleReorderBuildImages(buildRepo))
	addTool(s, deleteBuildImageTool, handleDeleteBuildImage(buildRepo, buildImageStore))
	addTool(s, listBuildImagesTool, handleListBuildImages(buildRepo, buildImageStore))
}

func addTool[In, Out any](s *sdkmcp.Server, t *sdkmcp.Tool, h sdkmcp.ToolHandlerFor[In, Out]) {
	sdkmcp.AddTool(s, t, func(ctx context.Context, req *sdkmcp.CallToolRequest, in In) (*sdkmcp.CallToolResult, Out, error) {
		if x, ok := any(in).(validate.Validatable); ok {
			if err := validateErrors(validate.Check(x)); err != nil {
				var zero Out
				return nil, zero, err
			}
		}
		return h(ctx, req, in)
	})
}
