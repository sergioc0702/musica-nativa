# Terminal (Gio)

## Design contract
- Terminal is a native design family independent of palettes: Fósforo, Ámbar, Azul clásico, Negro, Papel and Púrpura. The store remembers the last palette for each family.
- JetBrains Mono Regular/Bold, original 7×7 pixel-symbol vector icons (48 roles), rectangular components, command-style headings, and the shared media controls. No WebView, browser, or new dependency.
- Home and the library keep the regular cover thumbnails. Scene requests the existing artwork loader's 64px bucket and uses nearest-neighbour GPU sampling. Original files are never changed. The bucket retains at most four covers; the loader shares decoded originals within a bounded batch.
- The reveal is a 640ms overlay; the decorative bars are **not an analyzer of the audio signal**. Scene schedules at most one extra invalidation every 80ms (12.5 frames/sec). No extra timer, worker or continuous cover conversion. The animation gate requires an active window, playing track, visible scene, no overlay, and motion enabled. Pause/minimize/reduced-motion disables extra frames.
- The console recognizes only help, play, pause, next, prev, home, scene, library, palettes, motion and clear. It dispatches existing application actions; no OS commands or scripting. Input and the five-message log are bounded. Main console exposes latest feedback at compact sizes.
- Scene shares the bottom player's transport and shows only metadata, cover, timeline text, decorative visual and a compact queue. The shared fitted-title helper measures shaped text and substitutes ellipsis rather than clipping.
- Font license is included in the native icon/license output. Existing Standard and Brutalista identities remain unchanged; the installed stable channel is not overwritten.

## Verification
Run:
- `go test -tags gio ./...` and `go vet -tags gio ./...`
- `go test ./...` and `go vet ./...`
- Set `MN_GIO_RENDER_DIR` and `MN_GIO_RENDER_TERMINAL=1`; run `go test -tags gio ./internal/gioapp -run TestNativeVisualFixture -count=1`.
- Isolate the runtime smoke test using a disposable APPDATA profile with synthetic audio. Review both 1600×900 and 900×560. The shared title test covers 100/125/150/200% scale.

### Local smoke (2026-12-25)
12 synthetic tracks; 5.07-5.09 second samples, CPU normalized to one logical core. The initial test fixture was already Brutalista Hielo, so it is not an Aurora baseline.
| Terminal scenario | CPU one core | Frames/s (total) | Private MiB |
| --- | ---: | ---: | ---: |
| Home, playing | 3.38% | 4.13 | 143.01 |
| Scene, playing | 9.86% | 15.97 | 134.21 |
| Scene, motion disabled | 4.00% | 4.53 | 134.09 |
| Scene, paused | 0.31% | 0.20 | 134.13 |

The measured total frame rate includes playback progress frames in addition to the decoration's capped scheduling. Samples come from the preview build before the final button-label fit adjustment; they are not a battery-life measurement. All six palettes applied on a live Gio fixture and independent selection persisted across design switches. Final build, all Go tests/vet (Gio and legacy), visual fixtures, and 177-track real-profile startup verified. Real-profile snapshot: 162.1 MiB private at startup, paused Scene; not a stabilized comparative benchmark.
