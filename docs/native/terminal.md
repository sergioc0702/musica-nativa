# Terminal (Gio) — Ficha

## Design contract
- Terminal is a native design family independent of palettes: Fósforo, Ámbar, Azul clásico, Negro, Papel and Púrpura. The store remembers the last palette for each family; custom palettes remain editable. Standard and Brutalista keep their existing shells.
- Ficha is an editorial terminal: numbered horizontal navigation, thin rules, unboxed list/table layouts, a record sheet with pixel artwork and compact local queue/playlist columns. Scene presents a full track dossier, queue and bounded console. The bottom player remains the single transport for active playback, with a tick-mark timeline, shuffle, repeat, favorite, volume, lyrics, queue and equalizer. Optional contextual details remain accessible in the library.
- JetBrains Mono Regular/Bold, 48 original pixel-symbol vectors, six palettes, flat geometry. Theme and palette card previews match Ficha's horizontal navigation. No WebView, new dependency, blur or full-screen effect.
- All track, album, artist and playlist artwork uses the existing artwork loader's 64px thumbnail bucket and nearest-neighbour GPU sampling in Terminal, never modifying original images. At most 128 cached 64px images (2 MiB of RGBA pixels; not a process-RAM estimate), with the existing bounded worker and grouped decoding. Standard and Brutalista use their original resolutions.
- The Scene's 640ms print reveal is finite. It requests at most one invalidation every 80ms while incomplete and only while the window is active, playing, Scene visible, no floating panel and motion enabled. Once complete, no decorative ticker runs. Pause, minimize, or reduced-motion cancels the reveal. Playback's existing position updates remain unchanged.
- The console recognizes only help, play, pause, next, prev, home, scene, library, palettes, motion and clear. No OS command execution, scripting, new worker or timer. Input and five-message history are bounded; queue interactions use the existing validated snapshot API.
- Responsive layout and the existing shaped-text fitting component avoid half glyphs and overlaps. Rows and shelves remain virtualized. Font license is included in the native license output.
- The installed stable channel, playback engine, SQLite schema, original cover data, and Standard/Brutalista code paths are not replaced.

## Verification
- `go test -tags gio ./...`, `go vet -tags gio ./...`, `go test ./...`, `go vet ./...`.
- Set `MN_GIO_RENDER_DIR`, `MN_GIO_RENDER_TERMINAL=1` and `MN_GIO_RENDER_BRUTALISTA=1`; run `go test -tags gio ./internal/frontend/window -run TestNativeVisualFixture -count=1`. Render 1600×900 and 900×560. Includes long title regression, family and palette screenshots. Shared title fitting covers 100/125/150/200% scale; shell layout checks cover 640–1920 logical pixels.
- Runtime smoke uses a disposable APPDATA profile and 12 silent synthetic tracks (no real library writes), with sequential samples of previous Terminal and Ficha on the same hardware. See below for measured data; battery life is not inferred from short CPU samples.

### Comparative runtime sample (2026-12-25)
Two sequential six-second samples per view on the Ryzen 5 5500U, using copies of the same 12-track/12-song queue fixture, in Fósforo. The second round reversed execution order and included the updated palette preview. Final polish to the Home stats and console spacing was subsequently covered by the full tests and visual fixture.

| Scenario | Previous Terminal CPU (one logical core) | Ficha CPU (one logical core) | Previous frames/s | Ficha frames/s | Previous private MiB | Ficha private MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Home, playing | 3.33–3.58% | 3.58–5.91% | 4.10–4.25 | 4.26–4.28 | 117.68–125.04 | 126.77–127.89 |
| Scene, playing | 4.36–11.80% | 4.88–5.64% | 15.92–15.93 | 4.11–4.26 | 118.21–121.16 | 126.77–127.90 |
| Scene, paused | 0.26–1.29% | 0–0.26% | 0.16–1.48 | 0.16 | 118.26–121.18 | 126.82–127.94 |

The average Scene CPU across these two brief samples decreased from 8.08% to 5.26% (35%); CPU varies by sample, so this is not a universal speedup. After a brief reveal, periodic redraws drop about 74%; these are idle/playback redraws, not a cap on interactive frame rate. The new design uses a little more committed private memory (roughly 7–10 MiB in Scene); working-set totals also varied (85–91 MiB versus 139 MiB). The 64px artwork cache has a 2 MiB pixel ceiling; no claim of a measured overall RAM reduction or battery-life improvement. All six palettes, nine navigation destinations and per-design palette recall passed in the isolated native runtime, preserving the 12-track queue.
