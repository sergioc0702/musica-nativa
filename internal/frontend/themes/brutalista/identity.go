package brutalistagio

import (
	_ "embed"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
	materialicons "golang.org/x/exp/shiny/materialdesign/icons"

	icons "musica-nativa/internal/frontend/lucideicons"
	standardgio "musica-nativa/internal/frontend/themes/standard"
	"musica-nativa/internal/frontend/themes/visual"
)

//go:embed fonts/Anton-Regular.ttf
var antonTTF []byte

//go:embed fonts/Archivo-SemiBold.ttf
var archivoSemiBoldTTF []byte

//go:embed fonts/Archivo-ExtraBold.ttf
var archivoExtraBoldTTF []byte

// Parse only when this identity is selected. Go faces provide the existing
// fallback for characters that are outside the imported families.
var nativeBrutalistaFaces = sync.OnceValue(func() []font.FontFace {
	var faces []font.FontFace
	for _, data := range [][]byte{archivoSemiBoldTTF, archivoExtraBoldTTF, antonTTF} {
		parsed, err := opentype.ParseCollection(data)
		if err != nil {
			panic(err)
		}
		faces = append(faces, parsed...)
	}
	return append(faces, standardgio.Faces()...)
})

var Identity = visual.NewIdentity("Archivo, Go", "Anton, Archivo, Go", font.SemiBold, font.ExtraBold, font.Normal, nativeBrutalistaFaces, map[*byte][]byte{
	&icons.ArrowDown[0]:                   materialicons.NavigationArrowDownward,
	&icons.ArrowDownUp[0]:                 materialicons.ActionSwapVert,
	&icons.ArrowLeft[0]:                   materialicons.NavigationArrowBack,
	&icons.ArrowUp[0]:                     materialicons.NavigationArrowUpward,
	&icons.Captions[0]:                    materialicons.AVClosedCaption,
	&icons.ChartNoAxesColumnIncreasing[0]: materialicons.AVEqualizer,
	&icons.ChevronLeft[0]:                 materialicons.NavigationChevronLeft,
	&icons.ChevronRight[0]:                materialicons.NavigationChevronRight,
	&icons.Clock3[0]:                      materialicons.DeviceAccessTime,
	&icons.Disc3[0]:                       materialicons.AVAlbum,
	&icons.Download[0]:                    materialicons.FileFileDownload,
	&icons.ExternalLink[0]:                materialicons.ActionOpenInNew,
	&icons.FolderOpen[0]:                  materialicons.FileFolderOpen,
	&icons.Heart[0]:                       materialicons.ActionFavoriteBorder,
	&icons.HeartFilled[0]:                 materialicons.ActionFavorite,
	&icons.History[0]:                     materialicons.ActionHistory,
	&icons.Hourglass[0]:                   materialicons.ActionHourglassFull,
	&icons.House[0]:                       materialicons.ActionHome,
	&icons.Image[0]:                       materialicons.ImagePhoto,
	&icons.Keyboard[0]:                    materialicons.HardwareKeyboard,
	&icons.Languages[0]:                   materialicons.ActionTranslate,
	&icons.Library[0]:                     materialicons.AVLibraryBooks,
	&icons.ListMusic[0]:                   materialicons.AVQueueMusic,
	&icons.ListPlus[0]:                    materialicons.AVPlaylistAdd,
	&icons.ListStart[0]:                   materialicons.AVQueuePlayNext,
	&icons.Mic[0]:                         materialicons.AVMic,
	&icons.Minus[0]:                       materialicons.ContentRemove,
	&icons.Music2[0]:                      materialicons.ImageAudiotrack,
	&icons.Palette[0]:                     materialicons.ImagePalette,
	&icons.PauseFilled[0]:                 materialicons.AVPause,
	&icons.Pencil[0]:                      materialicons.ContentCreate,
	&icons.PlayFilled[0]:                  materialicons.AVPlayArrow,
	&icons.Plus[0]:                        materialicons.ContentAdd,
	&icons.RefreshCw[0]:                   materialicons.NavigationRefresh,
	&icons.Repeat[0]:                      materialicons.AVRepeat,
	&icons.Repeat1[0]:                     materialicons.AVRepeatOne,
	&icons.Save[0]:                        materialicons.ContentSave,
	&icons.Search[0]:                      materialicons.ActionSearch,
	&icons.Settings[0]:                    materialicons.ActionSettings,
	&icons.Shuffle[0]:                     materialicons.AVShuffle,
	&icons.SkipBack[0]:                    materialicons.AVSkipPrevious,
	&icons.SkipForward[0]:                 materialicons.AVSkipNext,
	&icons.SlidersHorizontal[0]:           materialicons.ImageTune,
	&icons.Speaker[0]:                     materialicons.HardwareSpeaker,
	&icons.TriangleAlert[0]:               materialicons.AlertWarning,
	&icons.Volume2[0]:                     materialicons.AVVolumeUp,
	&icons.VolumeX[0]:                     materialicons.AVVolumeOff,
	&icons.X[0]:                           materialicons.NavigationClose,
})

//go:embed fonts/LICENSE-Anton.txt
var nativeAntonLicense string

//go:embed fonts/LICENSE-Archivo.txt
var nativeArchivoLicense string

//go:embed fonts/LICENSE-Material-Icons.txt
var nativeMaterialIconLicense string

func Licenses() string {
	return nativeMaterialIconLicense + "\n\n" + nativeAntonLicense + "\n\n" + nativeArchivoLicense
}
