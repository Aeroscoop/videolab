# VideoLab op Linux Mint

## Dagelijkse launcher — eenmaal installeren/migreren

Vereisten: Git, Bash, Go 1.25 of hoger, GTK3 en WebKitGTK 4.1 (ontwikkelbibliotheken `libgtk-3-dev` en `libwebkit2gtk-4.1-dev`), standaard Linux-tools (`flock`, `timeout`, `tar`) en FFmpeg/FFprobe. FFmpeg moet de encoders `libx264` en `aac` hebben. Wails CLI, Chrome/Chromium en Node.js blijven nodig voor respectievelijk ontwikkelmodus, tabbladopname en JavaScript-tests; de productie-updater gebruikt rechtstreeks Go.

Voer **eenmalig** vanuit een checkout met de nieuwe scripts uit:

```bash
bash scripts/install-linux-launcher.sh
~/.local/bin/videolab
```

De installatiestap vervangt de bestaande dagstart- en MCP-scripts atomair, maakt of migreert het menu-item en past een bestaande `videolab.desktop` op het bureaublad aan. Het bestaande icoon blijft staan. Er worden back-ups gemaakt; de huidige productierelease, projecten en bronbestanden blijven onaangetast. Ook een verse installatie werkt. Als je ontwikkelrepo nog een oude branch heeft, gebruik dan na de merge een aparte tijdelijke clone van de bijgewerkte main om het installatiescript uit te voeren; wijzig die ontwikkelrepo niet:

```bash
install_src=$(mktemp -d)
git clone --branch main --single-branch https://github.com/Aeroscoop/videolab.git "$install_src" &&
  bash "$install_src/scripts/install-linux-launcher.sh"
```

Die tijdelijke clone is niet nodig voor dagelijkse updates.

### Oude launcher herkennen (DandyLaptop, 22 december 2026)

Een gemergede app-update vervangt een al geïnstalleerde launcher niet vanzelf. De oude launcher van november 2026 start rechtstreeks `~/.local/lib/videolab/current/videolab`, zonder GitHub-controle. Ook als de nieuwe code al op `main` staat, blijft die oude snelkoppeling dus dezelfde versie starten.

Controleer bij twijfel eerst:

```bash
head -n 12 ~/.local/bin/videolab
grep '^Exec=' ~/.local/share/applications/videolab.desktop
readlink -f ~/.local/lib/videolab/current
```

Als het oude startscript nog aanwezig is, voer bovenstaande migratie eenmalig uit vanuit een checkout met de nieuwe scripts. Doe dit als gewone gebruiker in een eigen terminal als de ontwikkelassistent geen schrijfrechten in `~/.local` heeft; er is geen sudo nodig. Start vervolgens via dezelfde snelkoppeling. De app-update wordt vanaf dat moment automatisch uitgevoerd.

**Gepland:** [#10 – Linux: vaste launcher automatisch vernieuwen en oude installatie herkennen](https://github.com/Aeroscoop/videolab/issues/10). Naar het voorbeeld van Orchestrator moet het vaste startpunt ook updaterwijzigingen uit de geverifieerde GitHub-main kunnen installeren, met back-up en veilige terugval. De bestaande #7-launcher kan zichzelf nog niet bijwerken; voor de oude statische launcher blijft eenmalige migratie onvermijdelijk. Dit is een vervolgopdracht en nog geen geïmplementeerde functie.


Daarna is alleen de vaste snelkoppeling of het commando `videolab` (mits `~/.local/bin` in PATH staat) nodig. De updater:

1. haalt uitsluitend GitHub `Aeroscoop/videolab` → `main` op (fetch maximaal circa 30 seconden, zonder interactieve credentialvraag);
2. controleert de remote-URL en het commit-ID; heeft een eigen bare Git-opslag en pakt exact dat commit uit in een tijdelijke build-checkout;
3. bouwt alleen bij een nieuw commit beide binaries, met `go build -mod=readonly` en voor de desktop de tags `production,webkit2_41`;
4. controleert de executables, Go-entrypoints, dynamische bibliotheken en FFmpeg/FFprobe; neemt eventuele meegeleverde tools mee;
5. activeert pas daarna een nieuwe release door de symlink `current` atomair te vervangen;
6. bij offline/fetch-/buildfout start de vorige werkende versie. Bij een eerste start zonder werkende versie krijg je een foutmelding en kun je opnieuw starten.

De updater gebruikt een lock: bij gelijktijdige starts volgt geen tweede build. Voortgang verschijnt in de terminal en (indien beschikbaar) via desktopmeldingen. Een update kan enkele minuten duren; de eerste build kan ook Go-modules moeten ophalen. Het launcher-script zelf staat vast lokaal: als de updatercode ooit wijzigt, voer het installatiescript opnieuw uit. De app-binaries worden wel automatisch bijgewerkt. Er is geen GitHub Actions-pipeline nodig.

## Waar staat alles?

| Pad | Doel |
| --- | --- |
| `~/.local/bin/videolab` | Vaste dagelijkse launcher |
| `~/.local/bin/videolab-mcp` | MCP-launcher, gebruikt dezelfde actieve release zonder update of extra stdout |
| `~/.local/lib/videolab/current` | Symlink naar actieve release |
| `~/.local/lib/videolab/releases/` | Alle succesvolle releases, inclusief vorige versie en eventuele `tools/` |
| `~/.local/lib/videolab/launcher-backup/` | Back-ups van oude launchers en snelkoppelingen |
| `${XDG_DATA_HOME:-~/.local/share}/videolab-updater/origin.git` | Eigen Git-opslag, los van ontwikkelrepo |
| `${XDG_STATE_HOME:-~/.local/state}/videolab-updater/update.log` | Laatste controle/build-log |

Er worden geen bestaande releases of gebruikersgegevens opgeschoond. Project-JSON, instellingen, bronkoppelingen en mediabestanden blijven op dezelfde locatie. De updater maakt alleen zijn eigen tijdelijke buildmappen schoon.

### Diagnose en terugval

```bash
~/.local/bin/videolab --update-only  # controleer/bouw zonder venster; exit 1 bij mislukte update
~/.local/bin/videolab --offline      # start actieve versie zonder netwerkcontrole
readlink -f ~/.local/lib/videolab/current
cat ~/.local/lib/videolab/current/commit  # oudere releases hebben nog geen commit-bestand
cat "${XDG_STATE_HOME:-$HOME/.local/state}/videolab-updater/update.log"
```

Als GitHub niet bereikbaar is of geen toestemming geeft, controleer je de verbinding en Git-credentials en start je opnieuw. Bij een buildfout: bekijk het log, controleer Go, de ontwikkelbibliotheken en FFmpeg. Een verkeerde origin wordt niet automatisch gecorrigeerd; hernoem dan uitsluitend de managed `origin.git` naar een back-up en start opnieuw (niet tijdens een update). Verander nooit je ontwikkelrepo om de dagelijkse launcher te repareren.

Wil je handmatig een andere bewaarde release gebruiken, sluit VideoLab en controleer dat er geen update loopt. Kies eerst een werkende directory uit `releases/` en vervang `current` via een tijdelijke symlink:

```bash
cd ~/.local/lib/videolab
ls releases
# Vervang <gekozen-release> door de echte directorynaam.
temp=$(mktemp -d .rollback.XXXXXXXX)
ln -s "releases/<gekozen-release>" "$temp/current" && mv -Tf "$temp/current" current
rmdir "$temp"
~/.local/bin/videolab --offline
```

Een gewone volgende start probeert opnieuw de nieuwste main-versie te installeren. MCP-processen die al draaien blijven hun oorspronkelijke release gebruiken; nieuwe MCP-processen gebruiken de actieve release.

## Ontwikkelen (ongewijzigd)

Gebruik `bash start.sh` of `wails dev -tags webkit2_41` in jouw ontwikkelrepo. Alleen bij een schone lokale `main` probeert `start.sh` een fast-forward. Bij een andere branch of lokale wijzigingen blijft die checkout behouden. De dagelijkse launcher is onafhankelijk hiervan.

```bash
git status --short --branch
npm test
go test -mod=readonly -tags production,webkit2_41 ./...
bash test/linux-launcher.test.sh
```

Voor een losse handmatige productiebuild vanuit de repo-root:

```bash
mkdir -p build/bin
go build -mod=readonly -tags production,webkit2_41 -o build/bin/videolab .
go build -mod=readonly -o build/bin/videolab-mcp ./cmd/videolab-mcp
./build/bin/videolab
```

Zie [testplan](TESTPLAN.md) en [overdracht](OVERDRACHT-2026-11-19.md).
