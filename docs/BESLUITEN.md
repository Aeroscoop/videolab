# Besluiten

- 2026-11-18 — VideoLab is a standalone, reusable tool and Nestar is the first test project.
- 2026-11-18 — Phase 1 uses Go, Wails v2 and a minimal HTML/CSS/JS frontend, modeled on the Orchestrator Linux workflow.
- 2026-11-18 — Local Wails first; GitHub Pages and Go/WASM deferred.
- 2026-11-18 — One video, timeline scrubbing and layout presets first; editing/export/MCP follow after local testing.

## 13 december 2026 — één GIF-laag (#3)

- De GIF loopt door in een lus op **montagetijd**: verwijderde bronstukken tellen niet mee en sneller afspelen maakt de montage korter. Een keyframe blijft op zijn montagetijd staan als je achteraf trimt. Pauzeren of scrubben zet ook de GIF stil op die tijd.
- Schaal is een percentage van de GIF die precies in het canvas zou passen. Horizontaal en verticaal verschuiven vanaf het midden in procenten van het canvas. Keyframes sturen alle drie de waarden. Tussen keyframes verloopt de verandering lineair; ervoor en erna blijft de eerste of laatste waarde staan.
- Wails en FFmpeg blijven de basis: de desktop maakt transparante PNG-frames met dezelfde decoder als de export. Het bronbestand blijft intact. Het project bewaart de naam van de GIF, de schaal, positie en keyframes, maar niet het bestand. Oude projecten hebben geen GIF-laag. De gewone browserpreview kan lokaal GIF’s decoderen als de browser `ImageDecoder` ondersteunt.
