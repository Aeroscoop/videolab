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

Op Windows: draai `.\test-pr videolab 4` in `workspace-repo`; dit haalt alleen op. Start in de testcheckout met `wails dev`. Op Linux Mint: gebruik `wails dev -tags webkit2_41`.

1. **Losse GIF.** Start een nieuw project en importeer alleen een transparante GIF. Speel af, pauzeer en scrub. Zet twee keyframes; wijzig schaal boven 200% en wissel de previewzoom zonder de GIF-schaal te wijzigen.
2. **Keyframebediening.** Sleep een diamant, spring met de pijltjes, kies een uitgaande overgang op het eerste keyframe. Test Ctrl+C, Ctrl+V op een vrije én bezette plek, Delete en Ctrl+Z (Cmd voor kopiëren/plakken en undo op macOS). De balk blijft op dezelfde hoogte met en zonder geselecteerd keyframe. Sneltoetsen mogen tekstvelden en keuzelijsten niet overnemen.
3. **GIF met video.** Voeg een video met geluid toe. Knip een middendeel weg en speel op 2× af. Vergelijk preview, keyframes en MP4, inclusief bewaard geluid. Exporteer ook een MP4 met alleen een GIF: één cyclus, zonder geluid.
4. **GIF-export.** Exporteer de montage als GIF met **Eindeloos herhalen** aan en uit. Controleer het lusgedrag, de achtergrond, de afgesneden clips en de keyframes. Probeer ook annuleren in het opslagvenster.
5. **Projecten.** Sla op, sluit VideoLab en heropen. Op hetzelfde apparaat moeten video en GIF terugkomen met dezelfde trim en keyframes. Verplaats één bron: alleen die moet opnieuw gekoppeld worden. Open ook een ouder project zonder bron-ID en sla het na koppelen opnieuw op. Kies **Nieuw project** met onopgeslagen wijzigingen; test annuleren en bevestigen. De bronbestanden blijven intact.

### Stand van verificatie

- **Automatisch:** `npm test` voor project-JSON, tijd en interpolatie; Go-tests met FFmpeg controleren werkelijke MP4- en GIF-uitvoer, inclusief lusinstellingen. Backendtests verifiëren het opnieuw koppelen van lokale bronnen na een herstart.
- **Chromium:** GIF-tijdlijn, schalen, zoom, slepen, overgang, exportbediening, nieuw project, stabiele bediening en heropenen met beide bronnen zijn tijdens ontwikkeling gecontroleerd. De laatste sneltoetslogica is apart in JavaScript getest.
- **Native:** Melroy bevestigde MP4-export met alleen een GIF op Windows. De complete controle van de laatste PR-versie via de native Windows- en Mint-app is nog niet afgerond.
