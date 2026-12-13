# Testplan — Linux Mint

Gebruik een aparte checkout en een virtueel scherm wanneer de werkdesktop bezet is.

## Automated
- `npm test`
- `go test -tags webkit2_41 ./...`

## Manual op dandylaptop
1. Controleer Go/Wails/Node/WebKitGTK-versies en `git status`; checkout van de featurebranch zonder werk te overschrijven.
2. Start `wails dev -tags webkit2_41`. Bevestig dat het venster opent.
3. Importeer de Nestar-video van 18 november. Controleer decodering, geluid, duur en zichtbaarheid van boven- en onderkant.
4. Speel af/pauzeer, scrub naar midden en spring ±5 seconden.
5. Test 4:5, 9:16, 16:9, 1:1 op uitsnijden en overloop. Vergelijk met Instagram-/LinkedIn-screenshots.
6. Schaal, verplaats horizontaal/verticaal, verander achtergrond en richtzones.
7. Sla JSON op, laad het opnieuw en importeer de oorspronkelijke video opnieuw.
8. Controleer dat `bash start.sh` de repo op featurebranch niet update en wél de app start.
9. Splits een bron in drie delen, verwijder het middelste deel en zet de snelheid op 2×. Bekijk de sprong in de preview, exporteer en controleer duur, kleuren en audio met FFmpeg. Maak de verwijdering ongedaan en controleer de tijdlijn.
10. Selecteer verschillende platformrichtzones. Controleer de overgang naar het juiste canvas en vergelijk mobiel, tablet en desktop. Exporteer terwijl de richtzone zichtbaar is.
11. Neem in een geïsoleerd Chrome-profiel een synthetisch tabblad op via de deelkeuze. Stop, download, importeer de WebM, scrub en exporteer.
12. Start `videolab-mcp -root <testmap>` via stdio. Test toolinventaris, projectvalidatie, videoprobe, export, een bestaand doelbestand en een pad buiten de testmap.

## Bekende grenzen

- De tijdlijn maakt meerdere clips uit één bronbestand.
- Het JSON-project bewaart het montageplan. Herimport van de video is nodig.
- De browser en WebKitGTK bepalen welke codecs kunnen worden afgespeeld.
- Platformrichtzones zijn ontwerphulpen. Controleer de echte plaatsing op het doelapparaat.

## GIF-laag (#3)

1. Start VideoLab op Linux Mint. Importeer een korte video met geluid en een GIF met transparante hoeken en minstens twee verschillende frames.
2. Kies **+ GIF importeren**. Controleer de transparantie en zet met **Keyframe op afspeelkop** twee punten. Verander schaal en positie op het tweede punt. Klik op een markering om daarnaartoe te springen, wijzig zo nodig de tijd in seconden, en test verwijderen/ongedaan maken.
3. Scrub tussen de punten en pauzeer: de GIF moet bij dezelfde montagetijd hetzelfde frame en dezelfde positie tonen, zonder zelf door te lopen. Knip een stuk uit het midden en zet de snelheid op 2×: de GIF blijft vanaf montagetijd nul lopen en slaat geen deel van zijn eigen lus over bij de knip.
4. Exporteer MP4. Vergelijk zichtbare GIF-frame, schaal en positie bij het begin, tussen twee keyframes en na één lus. Controleer dat het geluid er nog is. Exporteer daarna zonder GIF, en probeer annuleren in beide bestandsdialogen.
5. Bewaar het project en open het opnieuw. Koppel beide bronbestanden; de GIF mag tot aan het opnieuw koppelen niet stilzwijgend uit de export verdwijnen. Controleer behoud van keyframes, het ongewijzigde GIF-bestand en het openen van een project van vóór deze wijziging.

Automatisch: `npm test` test tijdconversie en interpolatie. `go test -tags webkit2_41 ./...` test project-JSON, de Wails-previewserver en echte FFmpeg-preview/MP4 met transparantie, audio, knippen en 2× snelheid als FFmpeg is geïnstalleerd.
