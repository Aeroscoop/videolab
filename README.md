# VideoLab

VideoLab is a desktop editor for turning one video and/or one GIF layer into a social-format MP4 or animated GIF. It also creates animated GIFs from complete PNG images. It runs locally with Go, Wails and FFmpeg.

## Linux Mint — daily launcher

- Go compatible with Wails v2, Wails CLI v2
- `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`
- `ffmpeg` and `ffprobe` on the app’s PATH for export and preparing browser recordings
- Chrome or Chromium for tab recording
- Node.js for tests

Install the daily production launcher once from a checkout containing this version:

```sh
bash scripts/install-linux-launcher.sh
~/.local/bin/videolab
```

It checks GitHub `main` on each launch, builds both desktop and MCP locally only when needed, and launches the last working release when an update fails. No GitHub Actions or release download. Your development checkout is never touched. Existing menu/desktop shortcuts using `~/.local/bin/videolab` continue to work.

See [Linux installation, migration and troubleshooting](docs/STARTEN-LINUX.md).

### Development mode

After cloning and installing Wails, start in development mode:

```sh
wails dev -tags webkit2_41
```

Or run `bash start.sh`. The separate development entrypoint follows Orchestrator's workflow: on a clean `main` it fetches fast-forward updates before starting Wails development mode. On other branches or with uncommitted work it leaves your checkout unchanged.

Tests:

```sh
npm test
go test -tags webkit2_41 ./...
bash test/linux-launcher.test.sh
```

## Windows: testing a PR

Run this from `workspace-repo`. The current VideoLab PR setup fetches the PR into its test checkout without running tests or launching the app.

```powershell
.\test-pr videolab 4
wails dev
```

Run `wails dev` from the fetched VideoLab checkout. FFmpeg and FFprobe must be available to VideoLab.

## Editing the timeline

- Import a video, a GIF, or both. Use the canvas preset, background, scale and position to frame the composition. For video, set the trim range with **Begin hier** / **Einde hier**, or use **Splits hier** to divide and remove clips. Playback speed applies to the video edit.
- **+ GIF importeren** adds one looping layer with transparency. Without a video, the GIF has its own timeline for one loop. With a video, it follows the edited timeline across cuts and speed changes. Desktop GIF import requires FFmpeg/FFprobe. The limits are 20 MB, 600 frames, 2048 pixels per side and 80 million pixels across all frames.

### GIF keyframes

1. Move the playhead and choose **Keyframe op afspeelkop**. Set scale (5–500%) and horizontal/vertical position in the GIF inspector.
2. Drag a diamond to change its time. Click a diamond or use the previous/next buttons to jump between keyframes.
3. On the starting keyframe, **Naar volgend keyframe** selects the outgoing curve: linear, ease-in, ease-out or ease-in-out.

| Shortcut | Action |
| --- | --- |
| Ctrl/Cmd+C | Copy the active keyframe’s scale, position and transition. |
| Ctrl/Cmd+V | Paste at the playhead. Replaces a keyframe already there. |
| Delete | Remove the active keyframe. |
| Ctrl/Cmd+Z | Undo the last edit. |

## Export

- **MP4**: H.264 video with AAC when the source has audio. With only a GIF, MP4 contains one silent cycle, not an instruction to repeat it.
- **GIF**: the same edited canvas at 15 fps, up to 640 pixels on the longest side, without audio. **Eindeloos herhalen** is on by default; turn it off to play once. Works with a video, a GIF layer, or both.

### PNG → GIF (#5)

1. Select **PNG → GIF**, or drop multiple PNG files from your file manager onto VideoLab. **+ PNG’s toevoegen** also opens a multi-file picker.
2. Drag the handle on each thumbnail to reorder, or use the arrow buttons. Set each image’s duration (0.1–30 s). Choose **Geen** or **Vervagen** for the transition to the following image; a fade adds 0.3 s between the full holds.
3. Preview, scrub, choose whether to loop, and export. The file size is shown after export.
4. Choose 640, 1080 (default), or 1440 px for the longest side. The first image determines the aspect ratio, with no upscaling beyond its original size. Other images fit without cropping, on white; transparent areas are white. Pixel-art scaling uses nearest neighbor.

The PNG editor is separate from the video/GIF timeline; closing it keeps the draft for the current app session, not in the project JSON. Source PNGs remain unchanged. Up to 32 sources, each at most 20 MiB and 4096 px per side; large combinations of resolution and fades may require reducing the export size. Existing timeline GIF export stays at 640 px / 15 fps.

## Projects and source files

**Nieuw project** clears the current timeline and media without changing source files. It asks for confirmation if there are unsaved changes.

Saved projects are JSON. On the same computer, the desktop app automatically reconnects the original video and GIF if they still match at the saved locations. The project keeps local reference IDs, not file paths or copies. When moving the project to another computer, moving a source file, or opening an older project without saved references, relink the missing files and save again.

## Platform previews

**Previewzoom** changes only how large the canvas is displayed (50–200%). At higher zoom levels you can scroll the preview. It does not change the composition or either export format.

Choose **Platformrichtzone** to set the associated canvas and see the guide. The YouTube Ads profiles use Google's mobile, tablet and desktop illustrations. The TikTok Ads profile uses a conservative rectangle inside the standard LTR In-Feed template. The LinkedIn feed guide uses editorial margins based on the platform's edge guidance. Guides only affect the preview. Check the target placement on the actual device before publishing.

Platform references are available from [Google Ads safe zones](https://support.google.com/google-ads/answer/13547298), [TikTok In-Feed ad templates](https://ads.tiktok.com/resources/help/article/tiktok-auction-in-feed-ads), [LinkedIn video guidance](https://www.linkedin.com/help/linkedin/answer/a7494039).

## Record a browser tab

Choose **Tabblad opnemen** in VideoLab. In Chrome or Chromium, select **Kies tabblad** and approve the specific tab in the browser dialog. Enable tab audio in that dialog when needed. Stop the recording, save the WebM and import it into VideoLab. On Linux, VideoLab prepares a temporary H.264/AAC copy for preview and editing. The recorder page runs on localhost and keeps the recording in the browser until downloaded.

## MCP

Build the local stdio server with Go.

```sh
go build -o /absolute/path/videolab-mcp ./cmd/videolab-mcp
```

Set the client's command to that executable and its arguments to `["-root", "/absolute/path/to/video-projects"]`. The server provides `validate_project`, `probe_video` and `export_mp4`. Tool paths are relative to the configured root. Export takes a saved project, a source and a new `.mp4` destination. If the saved project has a GIF layer, pass the GIF as the additional relative `gif` path. It preserves existing files at the destination.

Repo: https://github.com/Aeroscoop/videolab

## Next desktop session / local installation

The [original Cowork handoff](docs/OVERDRACHT-COWORK-2026-11-18.md) records the phase 1 setup.

- [Linux production build, startup and updates](docs/STARTEN-LINUX.md)
- [Phase 5 handoff and verification](docs/OVERDRACHT-2026-11-19.md)
- [Desktop launcher template](scripts/videolab.desktop.example)
- [Manual testing checklist](docs/TESTPLAN.md)
- [Technical decisions](docs/BESLUITEN.md)
