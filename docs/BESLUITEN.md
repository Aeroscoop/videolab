# Besluiten

- 2026-11-18 — VideoLab is a standalone, reusable tool and Nestar is the first test project.
- 2026-11-18 — Phase 1 uses Go, Wails v2 and a minimal HTML/CSS/JS frontend, modeled on the Orchestrator Linux workflow.
- 2026-11-18 — Local Wails first; GitHub Pages and Go/WASM deferred.
- 2026-11-18 — One video, timeline scrubbing and layout presets first; editing/export/MCP follow after local testing.

## 13 december 2026 — één GIF-laag (#3, concept-PR #4)

- **Tijd:** met video volgt de GIF de montagetijd. Verwijderde bronstukken tellen niet mee. Bij trimmen blijven GIF-keyframes op hun ingestelde montagetijd. Zonder video is de tijdlijn één GIF-lus; pauzeren en scrubben werken ook dan.
- **Keyframes:** schaal is 5–500% van de in het canvas passende GIF, positie is relatief aan het canvas. Een keyframe bepaalt de overgang naar het volgende punt: lineair, ease-in, ease-out of ease-in-out. Voor het eerste en na het laatste punt blijft de dichtstbijzijnde waarde staan. Slepen vervangt het tijdveld; kopiëren, plakken en verwijderen gebruiken sneltoetsen.
- **Preview en uitvoer:** previewzoom (50–200%) verandert alleen wat je op het scherm ziet. MP4 en GIF gebruiken de montage en keyframes, niet de previewzoom of richtzone. Een losse GIF levert één lus in MP4 op. GIF-export biedt eenmaal afspelen of eindeloos herhalen (standaard), op 15 fps en maximaal 640 px langs de lange kant, zonder geluid.
- **Opslag:** bronbestanden blijven op schijf. Project-JSON bewaart de bewerkingen en lokale bron-ID’s; de desktop bewaart de koppeling met de oorspronkelijk gekozen bestanden. Daardoor blijven links op hetzelfde apparaat werken zonder de paden in het project op te slaan. Ontbrekende bestanden vragen om handmatig koppelen en opnieuw opslaan. Oudere projecten zonder bron-ID blijven te openen.
- **Afgrenzing:** één bronvideo (eventueel opgeknipt) en één GIF-laag. Het direct opnemen van een sleepbeweging in de preview is niet onderdeel van deze PR.
