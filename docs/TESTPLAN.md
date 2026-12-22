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


## Dagelijkse Linux-launcher (#7)

- Automatisch: `bash test/linux-launcher.test.sh` gebruikt een tijdelijk HOME, echte Git-commits en Go-builds van een kleine fixture. Alleen GitHub-transport wordt vervangen door een lokale bare repo. Controleert migratie/back-ups, een vuile featurebranch, nieuwe commit, geen dubbele build, offline/fetchfout, mislukte MCP-build na geslaagde desktopbuild, oude release en tools behouden, juiste MCP-release, lock, onverwachte origin en eerste offline-installatie.
- Op Linux Mint: voer de eenmalige migratie uit, start dagelijks via de bestaande snelkoppeling en controleer de status/commit. Test ook `--update-only` en `--offline`. Controleer de ontwikkelrepo met `git status --short --branch` voor en na.
- Open een bestaand project inclusief bronkoppelingen, maak een PNG→GIF en een MP4, en verifieer dezelfde release via MCP. Probeer de launcher zonder netwerk en controleer dat de oude release start.
- Geen GitHub Actions of remote bouwservice nodig.

### Proef 22 december 2026 — DandyLaptop, Linux Mint 22.3

- Geslaagd: volledige launcher-integratietest met lokale Git-transportfixture, inclusief terugval bij een mislukte tweede build en een vuile ontwikkelcheckout.
- Geslaagd: echte productiebuild van main `1b86441fafa65d007c3c3358d3e676727f1cef9f`, met Go 1.27.1 en WebKitGTK 2.52.6 (API 4.1), in tijdelijke installatie onder een geïsoleerd HOME. De Git-bron was een lokale kopie van GitHub-main (de sandbox heeft geen GitHub-netwerktoegang).
- Geslaagd: beide releasebestanden, daadwerkelijk MCP-initialize-antwoord, tweede controle zonder rebuild, desktop-bestandsvalidatie en FFmpeg/FFprobe-controle; mislukte echte netwerkfetch behield dezelfde release. Ontwikkelrepo bleef ongewijzigd.
- Nog te doen na merge/migratie: daadwerkelijke online fetch, zichtbare desktopmeldingen, vensterstart via de echte snelkoppeling en volledige gebruikersacceptatie (bestaande JSON/bronnen, PNG→GIF en MP4-export).
