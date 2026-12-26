//go:build gio

package gioapp

import (
	_ "embed"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"
	materialicons "golang.org/x/exp/shiny/materialdesign/icons"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
	"sync"
)

// An identity belongs to a design, never to a palette. The widget tree and
// action semantics are shared; only faces and glyph assets vary.
type nativeIdentity struct {
	body, display                           font.Typeface
	bodyWeight, strongWeight, displayWeight font.Weight
	faces                                   func() []font.FontFace
	glyphs                                  map[*byte][]byte
}

//go:embed identityfonts/Anton-Regular.ttf
var antonTTF []byte

//go:embed identityfonts/Archivo-SemiBold.ttf
var archivoSemiBoldTTF []byte

//go:embed identityfonts/Archivo-ExtraBold.ttf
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
	return append(faces, nativeFontFaces()...)
})

var nativeStandardIdentity = nativeIdentity{faces: nativeFontFaces}

var nativeBrutalistaIdentity = nativeIdentity{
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

var nativeIdentities = map[string]*nativeIdentity{
	core.NativeBrutalistaDesign: &nativeBrutalistaIdentity,
	core.NativeTerminalDesign:   &nativeTerminalIdentity,
	core.NativeVaporwaveDesign:  &nativeVaporwaveIdentity,
	core.NativeMixtapeDesign:    &nativeMixtapeIdentity,
}

func nativeIdentityForDesign(design string) *nativeIdentity {
	if t, ok := nativeIdentities[design]; ok {
		return t
	}
	return &nativeStandardIdentity
}

func (u *ui) applyNativeIdentity(design string) {
	identity := nativeIdentityForDesign(design)
	if u.th == nil || u.identity == identity {
		return
	}
	u.identity = identity
	u.th.Face = identity.body
	u.th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(identity.faces()))
}

// Large bold headings receive the display face. Menus, tables, editable
// fields and lyrics remain readable in the body family.
func (u *ui) nativeIdentityFont(f font.Font, size int, bold bool) font.Font {
	if u.identity == nil || u.identity.display == "" {
		return f
	}
	if bold && size >= typeSection {
		f.Typeface = u.identity.display
		f.Weight = u.identity.displayWeight
	} else if bold {
		f.Weight = u.identity.strongWeight
	} else {
		f.Weight = u.identity.bodyWeight
	}
	return f
}

func nativeIdentityGlyph(design string, data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	if glyph := nativeIdentityForDesign(design).glyphs[&data[0]]; len(glyph) != 0 {
		return glyph
	}
	return data
}

//go:embed identityfonts/LICENSE-Anton.txt
var nativeAntonLicense string

//go:embed identityfonts/LICENSE-Archivo.txt
var nativeArchivoLicense string

//go:embed identityfonts/LICENSE-Material-Icons.txt
var nativeMaterialIconLicense string

func nativeIdentityLicenses() string {
	return nativeMaterialIconLicense + "\n\n" + nativeAntonLicense + "\n\n" + nativeArchivoLicense + "\n\n" + nativeTerminalFontLicense + "\n\n" + nativeBricolageLicense + "\n\n" + nativeReenieLicense + "\n\n" + nativeSpaceLicense + "\n\n" + nativeVHSLicense
}
