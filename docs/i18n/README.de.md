# Misty Camp

**Ein BandCamp-Album oder einen Titel in ordentlich organisierte MP3-Dateien verwandeln.**

Misty Camp ist ein Local-first-BandCamp-Downloader. Fügen Sie die URL einer Album- oder Titelseite ein – Misty Camp liest die Titelliste ein, lädt die MP3s parallel herunter und schreibt Titel, Interpret, Album, Titelnummer und Cover als ID3-Tags. Die App basiert auf Wails v3 und Vue 3 und bietet helle / dunkle Designs sowie neun Oberflächensprachen.

[English](../../README.md) · [简体中文](README.zh-Hans.md) · [繁體中文](README.zh-Hant.md) · [日本語](README.ja.md) · [Français](README.fr.md) · **Deutsch** · [Español](README.es.md) · [Italiano](README.it.md) · [한국어](README.ko.md)

> **Hinweis für Nutzer im chinesischen Festland:** BandCamp ist im chinesischen Festland in der Regel nicht direkt erreichbar. Für das Herunterladen mit Misty Camp ist **ein Proxy erforderlich**: Öffnen Sie Einstellungen → Proxy, aktivieren Sie den Proxy, geben Sie eine funktionierende HTTP-/HTTPS-/SOCKS5-Adresse ein, speichern Sie die Einstellungen und starten Sie dann den Download.

![Misty Camp – Downloadseite](../screenshots/home.png)

![Misty Camp – Einstellungsseite](../screenshots/setting.png)

## Funktionen

- **Alben & Titel**: unterstützt Links zu BandCamp-Albumseiten und Titelseiten.
- **Automatisches Tagging**: schreibt ID3v2-Titel, Interpret, Album, Titelnummer und Cover.
- **Parallele Downloads**: lädt je nach Einstellung 1–10 Titel gleichzeitig herunter; das Cover wird innerhalb einer Aufgabe wiederverwendet.
- **Sicheres Schreiben**: Die Daten werden zuerst in eine temporäre `.part`-Datei geschrieben und nach dem Tagging atomar umbenannt. Eine Unterbrechung oder ein Fehler hinterlässt nie eine Datei, die nur scheinbar vollständig ist.
- **Automatische Wiederholungen**: einheitliche Zeitlimits für Seiten-, Cover- und Audioanfragen; Netzwerkfehler, 429 und 5xx werden automatisch wiederholt.
- **Keine doppelten Downloads**: Eine bereits vorhandene, nicht leere Datei mit demselben Namen wird übersprungen und im Download-Protokoll vermerkt.
- **Proxy-Unterstützung**: HTTP-/HTTPS-/SOCKS5-Proxy.
- **Verschiedene Darstellungen**: Hell / Dunkel / Systemeinstellung, und neun Oberflächensprachen: English, 简体中文, 繁體中文, 日本語, Français, Deutsch, Español, Italiano und 한국어.
- **Fensterposition merken**: stellt Fenstergröße, Position sowie maximierten / Vollbildzustand beim nächsten Start wieder her.
- **Automatische Updates**: prüft beim Start und in den Einstellungen GitHub Releases, verifiziert den Download mit SHA-256 und startet in die neue Version neu.

## Download & Installation

Gehen Sie zu [GitHub Releases](https://github.com/caiknife/misty-camp/releases) und laden Sie das Archiv für Ihre Plattform herunter:

| System | Archiv mit dieser Kennung wählen |
| --- | --- |
| macOS (Apple Silicon) | `mac_arm64` (`.tar.gz`) |
| macOS (Intel) | `mac_intel` (`.tar.gz`) |
| Windows (x64) | `windows_x64` (`.zip`) |
| Windows (ARM64) | `windows_arm64` (`.zip`) |
| Linux (x64) | `linux_x64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |
| Linux (ARM64) | `linux_arm64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |

- **macOS**: `.tar.gz` entpacken, `misty-camp.app` in den Programme-Ordner verschieben und öffnen. Falls macOS die App blockiert, im Finder mit Rechtsklick „Öffnen“ wählen oder die App unter „Systemeinstellungen → Datenschutz & Sicherheit“ zulassen.
- **Windows**: `.zip` entpacken und `misty-camp.exe` starten. Falls SmartScreen erscheint, prüfen, ob die Datei aus den Releases dieses Projekts stammt, dann „Weitere Informationen → Trotzdem ausführen“ wählen.
- **Linux**: Laden Sie die `.AppImage` herunter und machen Sie sie vor dem Start ausführbar, oder installieren Sie das `.deb`-, `.rpm`- bzw. `.pkg.tar.zst`-Paket für Ihre Distribution. Die `.deb`- / `.rpm`- / Arch-Pakete benötigen GTK4 und WebKitGTK 6.0 (zum Beispiel Ubuntu 24.04 oder neuer).
- **Andere Plattformen**: Sie können aus dem Quellcode bauen; siehe [Entwicklerdokumentation](../development.md) (derzeit auf Chinesisch).

> Offizielle Releases bieten derzeit Pakete für Linux, macOS und Windows. Die genauen Dateinamen können abweichen; siehe die Releases-Seite.

## Schnellstart

1. Öffnen Sie Misty Camp und wechseln Sie in der linken Seitenleiste zur Seite Herunterladen.
2. Kopieren Sie die URL einer BandCamp-**Album- oder Titelseite** und fügen Sie sie in das Feld BandCamp-Link ein.
3. Prüfen Sie den Speicherort in der Karte Aktueller Downloadordner. Mit Downloadordner öffnen sehen Sie den Ordner, mit Ordner ändern wählen Sie in den Einstellungen einen neuen Speicherort.
4. Klicken Sie auf Download starten. Im Download-Protokoll erscheinen Fortschritte wie Analyse, Download startet und Tags werden geschrieben.
5. Nach Abschluss erscheint unten die Meldung **Download abgeschlossen** mit einem **10-Sekunden-Countdown**. Klicken Sie in der Meldung auf Downloadordner öffnen, um die Dateien zu sehen; die Meldung schließt sich am Ende des Countdowns automatisch.

Während eines Downloads wird die Schaltfläche zu Wird heruntergeladen… und ist deaktiviert. Derzeit kann jeweils nur eine Downloadaufgabe laufen – warten Sie deren Abschluss ab, bevor Sie die nächste starten.

## Unterstützte Links

```text
https://<artist>.bandcamp.com/album/<album-slug>
https://<artist>.bandcamp.com/track/<track-slug>
```

- Der Link muss auf eine **Album- oder Titelseite** einer `https://*.bandcamp.com`-Domain zeigen. Er darf mit `/` enden und Query-Parameter enthalten.
- Unterstützt werden auch Artist-Subdomains und Slugs mit Bindestrichen.
- BandCamp-Startseiten, Such- und Playlist-Seiten, andere Websites sowie direkte Audio-URLs werden nicht unterstützt.
- Bei ungültigem Linkformat erscheint „Download-Link eingeben“ oder „Gültigen BandCamp-Link eingeben“.

## Heruntergeladene Dateien & Tags

Der Standard-Downloadordner ist `MistyDownload` in Ihrem Benutzerverzeichnis. Jedes Album erhält einen eigenen Ordner, jeder Titel eine MP3-Datei:

```text
<Downloadordner>/<Interpret>/<Album>/01 - <Interpret> - <Titel>.mp3
<Downloadordner>/<Interpret>/<Album>/02 - <Interpret> - <Titel>.mp3
```

Jede MP3-Datei wird mit folgenden Informationen versehen:

- Titel (Title)
- Interpret (Artist)
- Album (Album)
- Titelnummer (Track)
- Cover (Front Cover)

Die Audiodatei ist die von der BandCamp-Seite angebotene MP3-Version (128 kbps).

Einige Details:

- **Datei bereits vorhanden**: Eine nicht leere Datei mit demselben Namen am Zielort wird übersprungen; sie wird weder überschrieben noch neu getaggt. Löschen Sie die alte Datei, um sie erneut herunterzuladen.
- **Dateinamen bereinigen**: Unsichere Zeichen für Dateisysteme werden durch Kommas ersetzt, leere Felder erhalten Ersatznamen. Erzeugte Pfade bleiben stets innerhalb des Downloadordners.
- **Temporäre Dateien**: Während eines Downloads können `.misty-download-*.part`-Dateien erscheinen. Nach Erfolg werden sie in `.mp3` umbenannt, bei einem Fehler automatisch gelöscht.
- **Fehler & Wiederholungen**: Bei temporären Netzwerkfehlern sowie 429-/5xx-Antworten wird zweimal automatisch wiederholt. Ein fehlgeschlagener Titel stoppt die anderen nicht; am Ende wird die Fehleranzahl angezeigt, Details stehen im Download-Protokoll.
- **Download-Protokoll**: wird nur während des aktuellen Laufs im Speicher gehalten und beim Beenden der App geleert.

## Einstellungen

Öffnen Sie die Einstellungen in der linken Seitenleiste. Klicken Sie nach Änderungen auf Einstellungen speichern; die Seite bestätigt mit „Einstellungen gespeichert“.

### Downloadordner

- Klicken Sie auf Ordner wählen, um ein Verzeichnis auszuwählen, und dann auf Einstellungen speichern.
- Standard ist `MistyDownload` in Ihrem Benutzerverzeichnis. Falls der Ordner nicht existiert, wird er beim ersten Download oder beim Klick auf Downloadordner öffnen erstellt.
- Die Karte Aktueller Downloadordner auf der Downloadseite bietet Downloadordner öffnen für den System-Dateimanager sowie den Link Ordner ändern, der die Einstellungen öffnet.

### Gleichzeitige Downloads

- Bereich: 1–10; Standard: 10.
- Ein höherer Wert lädt mehr Titel gleichzeitig herunter und verbraucht mehr Bandbreite.

### Proxy

- Schalten Sie den Proxy ein und geben Sie eine Adresse wie `http://127.0.0.1:7890` oder `socks5://127.0.0.1:7897` ein.
- HTTP / HTTPS / SOCKS5 werden unterstützt; das Format ist `Protokoll://Host:Port`.
- Der Proxy wird für Seitenanalyse, Cover-Downloads und Audio-Downloads verwendet. Nach dem Speichern gilt er ab der nächsten Downloadaufgabe.
- Beim Ausschalten bleibt die eingegebene Adresse erhalten, sodass Sie den Proxy später leicht wieder einschalten können.

### Standard wiederherstellen

Standard wiederherstellen setzt sofort zurück und speichert: Der Downloadordner kehrt zum Standard zurück, gleichzeitige Downloads werden wieder 10, der Proxy wird ausgeschaltet und seine Adresse geleert.

### Software-Updates

Der Abschnitt Software-Updates in den Einstellungen zeigt die aktuelle Version und eine Schaltfläche Nach Updates suchen. Misty Camp sucht auch beim Start automatisch nach Updates. Wird eine neue Version gefunden, zeigt der Dialog die Versionshinweise. Wählen Sie Herunterladen und installieren und danach Neu starten und aktualisieren; das heruntergeladene Paket wird vor der Installation anhand seiner SHA-256-Prüfsumme verifiziert.

Unter Linux wird das In-App-Update nur für die AppImage-Version unterstützt. Wenn Sie das `.deb`-, `.rpm`- oder Arch-Paket installiert haben, aktualisieren Sie es bitte über die jeweilige Paketverwaltung.

## Darstellung & Sprache

- Die **Globus-Schaltfläche** in der Titelleiste wechselt die Oberflächensprache: Systemeinstellung, 简体中文, 繁體中文, English, 日本語, Français, Deutsch, Español, Italiano und 한국어. Ein Hinweis zeigt die neu gewählte Sprache.
- Die **Darstellungs-Schaltfläche** in der Titelleiste schaltet Systemeinstellung → Hell → Dunkel. Design- und Sprachwahl werden lokal gespeichert und beim nächsten Start wieder verwendet.
- Fenstergröße, Position und maximierter / Vollbildzustand werden automatisch gespeichert; bei geänderten Bildschirmen wird das Fenster wieder in den sichtbaren Bereich geholt.

## FAQ

**„Download-Link eingeben“ oder „Gültigen BandCamp-Link eingeben“**
Fügen Sie eine vollständige `https://`-URL einer Album- oder Titelseite ein. Der Link muss `bandcamp.com/album/...` oder `bandcamp.com/track/...` enthalten.

**„Die Seite konnte nicht geladen werden. Bitte erneut versuchen.“ oder „Die Seite konnte nicht verarbeitet werden. Bitte erneut versuchen.“**
Prüfen Sie Netzwerkverbindung und Proxy-Einstellungen, ob der Link im Browser öffnet, und versuchen Sie es erneut. Auch Änderungen der BandCamp-Seitenstruktur können die Analyse scheitern lassen.

**„Keine herunterladbaren Titel gefunden“**
Die Seite enthält kein herunterladbares Audio, oder es ist keine unterstützte Album- / Titelseite. Prüfen Sie, ob Sie eine vollständige BandCamp-Seiten-URL eingefügt haben.

**Im Protokoll steht „Datei existiert bereits“**
Im Zielordner existiert bereits eine nicht leere Datei mit demselben Namen; Misty Camp überspringt sie. Löschen Sie diese Datei, um sie erneut herunterzuladen.

**„Ein Download läuft bereits“**
Eine andere Downloadaufgabe ist noch nicht abgeschlossen. Warten Sie auf deren Ende, bevor Sie eine neue starten.

**Einige oder alle Dateien konnten nicht heruntergeladen werden**
Prüfen Sie die Gründe im Download-Protokoll, kontrollieren Sie Netzwerk, Proxy und Schreibrechte und versuchen Sie es erneut. Bereits erfolgreich geladene Dateien werden nicht erneut geladen; fehlgeschlagene Titel werden bei der nächsten Aufgabe wiederholt.

**Ich finde die heruntergeladenen Dateien nicht**
Klicken Sie in der Karte Aktueller Downloadordner auf Downloadordner öffnen, oder schauen Sie sich den in der App angezeigten Pfad an. Standard ist `MistyDownload` in Ihrem Benutzerverzeichnis.

**Werden meine Daten hochgeladen?**
Es ist kein Konto erforderlich und es gibt keine Telemetrie. Heruntergeladene Inhalte werden nur in den von Ihnen gewählten lokalen Ordner geschrieben, und die Einstellungen bleiben auf Ihrem Computer.

## Konfigurationsdateien

- **Einstellungen**: `~/.misty/pref.json` (Downloadordner, gleichzeitige Downloads, Proxy-Einstellungen).
- **Fensterzustand**: `misty-camp/window_state.json` im System-Konfigurationsverzeichnis. Unter macOS: `~/Library/Application Support/misty-camp/window_state.json`. Die Umgebungsvariable `MISTY_CONFIG_DIR` ändert den Speicherort vorübergehend.
- **Download-Protokoll**: wird nur während des aktuellen Laufs im Speicher gehalten und beim Beenden geleert.

## Weitere Dokumentation

- [Entwicklerdokumentation](../development.md) (derzeit auf Chinesisch): Technikstack, Architektur, Build und Tests.
- [Dokumentationsindex](../README.md).
- [Marke & Icons](../brand/README.md): Markenrichtlinien und Icon-Dateien von Misty Camp.
