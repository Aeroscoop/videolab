# Testplan — VideoLab

Gebruik een aparte checkout en een virtueel scherm wanneer de werkdesktop bezet is.

## Automated
- `npm test`
- `go test -tags webkit2_41 ./...`

## Handmatig op Linux Mint (dandylaptop)
1. Controleer Go/Wails/Node/WebKitGTK-versies en `git status`; checkout van de featurebranch zonder werk te overschrijven.
2. Start `wails dev -tags webkit2_41`. Bevestig dat het venster opent.
3. Importeer de Nestar-video van 18 november. Controleer decodering, geluid, duur en zichtbaarheid van boven- en onderkant.
4. Speel af/pauzeer, scrub naar midden en spring ±5 seconden.
5. Test 4:5, 9:16, 16:9, 1:1 op uitsnijden en overloop. Vergelijk met Instagram-/LinkedIn-screenshots.
6. Schaal, verplaats horizontaal/verticaal, verander achtergrond en richtzones.
7. Sla JSON op en laad het opnieuw. De video moet op hetzelfde apparaat automatisch worden gekoppeld.
8. Controleer dat `bash start.sh` de repo op featurebranch niet update en wél de app start.
9. Splits een bron in drie delen, verwijder het middelste deel en zet de snelheid op 2×. Bekijk de sprong in de preview, exporteer en controleer duur, kleuren en audio met FFmpeg. Maak de verwijdering ongedaan en controleer de tijdlijn.
10. Selecteer verschillende platformrichtzones. Controleer de overgang naar het juiste canvas en vergelijk mobiel, tablet en desktop. Exporteer terwijl de richtzone zichtbaar is.
11. Neem in een geïsoleerd Chrome-profiel een synthetisch tabblad op via de deelkeuze. Stop, download, importeer de WebM, scrub en exporteer.
12. Start `videolab-mcp -root <testmap>` via stdio. Test toolinventaris, projectvalidatie, videoprobe, export, een bestaand doelbestand en een pad buiten de testmap.

## Bekende grenzen

- De tijdlijn maakt meerdere clips uit één bronbestand.
- Het JSON-project bevat geen mediabestanden. Bij verplaatsen of delen moet je ontbrekende bronnen opnieuw koppelen.
- De browser en WebKitGTK bepalen welke codecs kunnen worden afgespeeld.
- Platformrichtzones zijn ontwerphulpen. Controleer de echte plaatsing op het doelapparaat.

## GIF-laag (#3, concept-PR #4)

- **Automatisch:** `npm test` voor project-JSON, tijd en interpolatie; Go-tests met FFmpeg controleren werkelijke MP4- en GIF-uitvoer, inclusief lusinstellingen. Backendtests verifiëren het opnieuw koppelen van lokale bronnen na een herstart.
- **Chromium:** GIF-tijdlijn, schalen, zoom, slepen, overgang, exportbediening, nieuw project, stabiele bediening en heropenen met beide bronnen zijn tijdens ontwikkeling gecontroleerd. De laatste sneltoetslogica is apart in JavaScript getest.
- **Native:** Melroy bevestigde MP4-export met alleen een GIF op Windows.


## PNG → GIF (#5)

- Automated: JavaScript tests cover reorder, exact hold/fade schedule and sizing; Go/FFmpeg tests decode the exported GIF to check frame delays, colours, both loop settings and rejection of a source as destination.
- Manual on Windows and Linux Mint: drag three PNGs from the file manager, reorder via the handles, set durations 0.5 / 0.5 / 1.5 s, and select one fade. Verify playback and scrubbing, once and looped. Export both settings and check the reported file size and actual GIF.
- Try mixed dimensions and transparent PNGs; verify that no source changes and the first image sets the canvas. Check 640 / 1080 / 1440 px. Cancel file dialogs and export; close/reopen the PNG editor and verify the video/GIF timeline is unaffected.
