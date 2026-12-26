//go:build gio

package identity

import (
	_ "embed"
	"gioui.org/font"
	"gioui.org/font/opentype"
	materialicons "golang.org/x/exp/shiny/materialdesign/icons"
	"musica-nativa/internal/designfamily"
	icons "musica-nativa/internal/lucideicons"
	"sync"
)

// An identity belongs to a design, never to a palette. The widget tree and
// action semantics are shared; only faces and glyph assets vary.
type Identity struct {
	body, display                           font.Typeface
	bodyWeight, strongWeight, displayWeight font.Weight
	faces                                   func() []font.FontFace
	glyphs                                  map[*byte][]byte
}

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
	return append(faces, standardFaces()...)
})

var nativeStandardIdentity = Identity{faces: standardFaces}

var nativeBrutalistaIdentity = Identity{
	body: "Archivo, Go", display: "Anton, Archivo, Go", faces: nativeBrutalistaFaces,
	bodyWeight: font.SemiBold, strongWeight: font.ExtraBold, displayWeight: font.Normal,
	// Filled, hard-edged Material glyphs replace the Lucide outline set
	// by semantic role. The favorite outline/filled distinction is kept.
	glyphs: map[*byte][]byte{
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
	},
}

var nativeIdentities = map[string]*Identity{
	designfamily.Brutalista: &nativeBrutalistaIdentity,
	designfamily.Terminal:   &nativeTerminalIdentity,
	designfamily.Vaporwave:  &nativeVaporwaveIdentity,
	designfamily.Mixtape:    &nativeMixtapeIdentity,
}

func ForDesign(design string) *Identity {
	if t, ok := nativeIdentities[design]; ok {
		return t
	}
	return &nativeStandardIdentity
}

func Glyph(design string, data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	if glyph := ForDesign(design).glyphs[&data[0]]; len(glyph) != 0 {
		return glyph
	}
	return data
}

//go:embed fonts/LICENSE-Anton.txt
var nativeAntonLicense string

//go:embed fonts/LICENSE-Archivo.txt
var nativeArchivoLicense string

//go:embed fonts/LICENSE-Material-Icons.txt
var nativeMaterialIconLicense string

func Licenses() string {
	return nativeMaterialIconLicense + "\n\n" + nativeAntonLicense + "\n\n" + nativeArchivoLicense + "\n\n" + nativeTerminalFontLicense + "\n\n" + nativeBricolageLicense + "\n\n" + nativeReenieLicense + "\n\n" + nativeSpaceLicense + "\n\n" + nativeVHSLicense
}

// Typeface is the ordinary reading face, not a decorative indicator.
func (i *Identity) Typeface() font.Typeface { return i.body }

// Faces returns the shared immutable collection. It is loaded lazily once.
func (i *Identity) Faces() []font.FontFace { return i.faces() }

// Font selects the family and weight for the requested semantic role.
func (i *Identity) Font(f font.Font, bold, display bool) font.Font {
	if i == nil || i.display == "" {
		return f
	}
	if bold && display {
		f.Typeface = i.display
		f.Weight = i.displayWeight
	} else if bold {
		f.Weight = i.strongWeight
	} else {
		f.Weight = i.bodyWeight
	}
	return f
}

// Glyphs is a snapshot of the semantic mappings used by tests and tools.
func (i *Identity) Glyphs() map[*byte][]byte {
	out := make(map[*byte][]byte, len(i.glyphs))
	for k, v := range i.glyphs {
		out[k] = v
	}
	return out
}

func StandardFaces() []font.FontFace { return standardFaces() }
