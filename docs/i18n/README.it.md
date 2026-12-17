# Misty Camp

**Trasforma un album o un brano BandCamp in file MP3 ben organizzati.**

Misty Camp è un downloader BandCamp local-first. Incolla l’URL di una pagina album o brano: l’app analizza la scaletta, scarica gli MP3 in parallelo e scrive titolo, artista, album, numero di traccia e copertina nei tag ID3. L’app è realizzata con Wails v3 e Vue 3 e offre temi chiaro / scuro e nove lingue dell’interfaccia.

[English](../../README.md) · [简体中文](README.zh-Hans.md) · [繁體中文](README.zh-Hant.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · **Italiano** · [한국어](README.ko.md)

> **Avviso per gli utenti della Cina continentale:** BandCamp di norma non è direttamente accessibile dalla Cina continentale e **per scaricare con Misty Camp è obbligatorio usare un proxy**. Apri Impostazioni → Proxy, attiva il proxy, inserisci un indirizzo HTTP / HTTPS / SOCKS5 funzionante, salva le impostazioni e avvia il download.

![Pagina di download di Misty Camp](../screenshots/home.png)

![Pagina delle impostazioni di Misty Camp](../screenshots/setting.png)

## Funzionalità

- **Album e brani**: supporta i link alle pagine album e brano di BandCamp.
- **Tag automatici**: scrive titolo, artista, album, numero di traccia e copertina in ID3v2.
- **Download in parallelo**: scarica 1–10 brani alla volta in base alle impostazioni; la copertina viene riutilizzata all’interno di un’attività.
- **Scrittura sicura**: i dati vengono scritti prima in un file temporaneo `.part` e rinominati in modo atomico dopo il tag; un’interruzione o un errore non lascia mai un file che sembra completo.
- **Nuovi tentativi automatici**: timeout uniformi per pagine, copertine e audio; errori di rete, 429 e 5xx vengono ritentati automaticamente.
- **Niente download duplicati**: un file non vuoto con lo stesso nome già presente viene saltato e segnalato nel log dei download.
- **Supporto proxy**: proxy HTTP / HTTPS / SOCKS5.
- **Aspetto configurabile**: chiaro / scuro / segue il sistema; nove lingue: English, 简体中文, 繁體中文, 日本語, Français, Deutsch, Español, Italiano, 한국어.
- **Memoria della finestra**: al lancio successivo ripristina dimensioni, posizione e stato massimizzato / schermo intero.
- **Aggiornamenti automatici**: controlla GitHub Releases all’avvio e dalle Impostazioni, verifica il download con SHA-256 e si riavvia nella nuova versione.

## Download e installazione

Vai su [GitHub Releases](https://github.com/caiknife/misty-camp/releases) e scarica l’archivio per la tua piattaforma:

| Sistema | Scegli l’archivio con questa sigla |
| --- | --- |
| macOS (Apple silicon) | `mac_arm64` (`.tar.gz`) |
| macOS (Intel) | `mac_intel` (`.tar.gz`) |
| Windows (x64) | `windows_x64` (`.zip`) |
| Windows (ARM64) | `windows_arm64` (`.zip`) |
| Linux (x64) | `linux_x64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |
| Linux (ARM64) | `linux_arm64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |

- **macOS**: estrai il `.tar.gz`, sposta `misty-camp.app` nella cartella Applicazioni e aprilo. Se macOS blocca l’app, fai clic destro nel Finder e scegli «Apri», oppure consentila in «Impostazioni di Sistema → Privacy e sicurezza».
- **Windows**: estrai il `.zip` e avvia `misty-camp.exe`. Se compare SmartScreen, verifica che il file provenga dalle Release di questo progetto, poi scegli «Ulteriori informazioni → Esegui comunque».
- **Linux**: scarica il file `.AppImage` e rendilo eseguibile prima di avviarlo, oppure installa il pacchetto `.deb`, `.rpm` o `.pkg.tar.zst` adatto alla tua distribuzione. I pacchetti `.deb` / `.rpm` / Arch richiedono GTK4 e WebKitGTK 6.0 (ad esempio Ubuntu 24.04 o successivo).
- **Altre piattaforme**: puoi compilare dai sorgenti; consulta la [guida per sviluppatori](../development.md) (attualmente in cinese).

> Le Release ufficiali offrono attualmente pacchetti per Linux, macOS e Windows. Il nome esatto dei file può variare; fai riferimento alla pagina Releases.

## Avvio rapido

1. Apri Misty Camp e vai alla pagina Download nella barra laterale a sinistra.
2. Copia l’URL della pagina di un **album o brano** BandCamp e incollalo nel campo Link BandCamp.
3. Controlla la posizione nella scheda Cartella di download attuale. Fai clic su Apri cartella download per vedere la cartella, oppure su Cambia cartella per scegliere un’altra posizione nelle Impostazioni.
4. Fai clic su Avvia download. Nel Log dei download compare l’avanzamento: Analisi, Avvio del download, Scrittura dei tag e così via.
5. A download terminato, in basso compare il messaggio **Download completato** con un **conto alla rovescia di 10 secondi**. Fai clic su Apri cartella download nel messaggio per vedere i file; il messaggio si chiude da solo allo scadere del conto alla rovescia.

Durante il download, il pulsante diventa Download in corso… e viene disattivato. È possibile eseguire un solo download alla volta: attendi che termini prima di iniziarne un altro.

## Link supportati

```text
https://<artist>.bandcamp.com/album/<album-slug>
https://<artist>.bandcamp.com/track/<track-slug>
```

- Il link deve essere una **pagina di album o brano** su un dominio `https://*.bandcamp.com`. Può terminare con `/` e contenere parametri di query.
- Sono supportati sottodomini di artisti e slug con trattini.
- Non sono supportate home page, pagine di ricerca o playlist di BandCamp, altri siti né URL diretti a file audio.
- Se il formato del link non è valido, vedrai «Inserisci un link di download» o «Inserisci un link BandCamp valido».

## File e tag scaricati

La cartella di download predefinita è `MistyDownload` nella cartella personale. Ogni album ha la sua cartella e ogni brano diventa un file MP3:

```text
<cartella di download>/<artista>/<album>/01 - <artista> - <titolo>.mp3
<cartella di download>/<artista>/<album>/02 - <artista> - <titolo>.mp3
```

Ogni MP3 viene taggato con:

- Titolo (Title)
- Artista (Artist)
- Album (Album)
- Numero di traccia (Track)
- Copertina (Front Cover)

L’audio è la versione MP3 offerta dalla pagina BandCamp (128 kbps).

Alcuni dettagli:

- **File già presente**: un file non vuoto con lo stesso nome nella destinazione viene saltato; non viene sovrascritto né rietichettato. Per scaricarlo di nuovo, elimina prima il vecchio file.
- **Pulizia dei nomi file**: i caratteri non sicuri per il filesystem vengono sostituiti con virgole e i campi vuoti ricevono nomi segnaposto. I percorsi generati restano sempre all’interno della cartella di download.
- **File temporanei**: durante il download possono comparire file `.misty-download-*.part`. Dopo il successo vengono rinominati in `.mp3`; in caso di errore vengono eliminati automaticamente.
- **Errori e nuovi tentativi**: errori di rete temporanei e risposte 429 / 5xx vengono ritentati due volte. Il fallimento di un brano non ferma gli altri; al termine compare il numero di errori e puoi consultare i dettagli nel Log dei download.
- **Log dei download**: viene conservato solo in memoria durante la sessione corrente e cancellato all’uscita dall’app.

## Impostazioni

Apri le Impostazioni dalla barra laterale sinistra. Dopo le modifiche fai clic su Salva impostazioni; la pagina confermerà «Impostazioni salvate».

### Cartella di download

- Fai clic su Scegli cartella per selezionare una cartella, poi su Salva impostazioni.
- La cartella predefinita è `MistyDownload` nella cartella personale. Se non esiste, viene creata al primo download o quando fai clic su Apri cartella download.
- La scheda Cartella di download attuale nella pagina Download offre Apri cartella download per aprire il file manager di sistema e il link Cambia cartella, che porta alle Impostazioni.

### Download simultanei

- Intervallo: 1–10; valore predefinito: 10.
- Un valore più alto scarica più brani insieme e usa più larghezza di banda.

### Proxy

- Attiva l’interruttore del proxy e inserisci un indirizzo come `http://127.0.0.1:7890` o `socks5://127.0.0.1:7897`.
- Sono supportati HTTP / HTTPS / SOCKS5; il formato è `protocollo://host:porta`.
- Il proxy viene usato per l’analisi delle pagine, il download delle copertine e dell’audio. Salva le impostazioni per applicarlo dalla prossima attività.
- Disattivare il proxy non cancella l’indirizzo inserito, così potrai riattivarlo più tardi.

### Ripristina predefiniti

Ripristina predefiniti ripristina e salva subito: la cartella di download torna a quella predefinita, i download simultanei tornano a 10, il proxy si disattiva e il suo indirizzo viene cancellato.

### Aggiornamenti software

La sezione Aggiornamenti software delle Impostazioni mostra la versione attuale e il pulsante Cerca aggiornamenti. Misty Camp controlla automaticamente anche all’avvio. Quando trova una nuova versione, la finestra mostra le note di rilascio. Scegli Scarica e installa, poi Riavvia e aggiorna; il pacchetto scaricato viene verificato con il checksum SHA-256 prima dell’installazione.

Su Linux l’aggiornamento integrato è supportato solo per la versione AppImage. Se hai installato il pacchetto `.deb`, `.rpm` o Arch, aggiornalo tramite il gestore di pacchetti.

## Aspetto e lingua

- Il **pulsante del globo** nella barra del titolo cambia la lingua dell’interfaccia: segui il sistema, 简体中文, 繁體中文, English, 日本語, Français, Deutsch, Español, Italiano e 한국어. Un avviso mostra la lingua appena selezionata.
- Il **pulsante dell’aspetto** nella barra del titolo alterna segui il sistema → chiaro → scuro. Le scelte di tema e lingua vengono salvate localmente e ripristinate al lancio successivo.
- Dimensioni, posizione e stato massimizzato / schermo intero della finestra vengono memorizzati automaticamente; se gli schermi cambiano, la finestra torna in un’area visibile.

## Domande frequenti

**«Inserisci un link di download» o «Inserisci un link BandCamp valido»**
Incolla un URL completo `https://` di una pagina album o brano; deve contenere `bandcamp.com/album/...` o `bandcamp.com/track/...`.

**«Impossibile recuperare la pagina. Riprova.» o «Impossibile analizzare la pagina. Riprova.»**
Controlla connessione di rete e impostazioni proxy, verifica che il link si apra nel browser e riprova. Anche cambiamenti alla struttura delle pagine BandCamp possono causare errori di analisi.

**«Nessun brano scaricabile trovato»**
La pagina non ha audio scaricabile oppure non è una pagina album / brano supportata. Verifica di aver incollato l’URL completo di una pagina BandCamp.

**Nel log compare «Il file esiste già»**
Nella cartella di destinazione esiste già un file non vuoto con lo stesso nome, quindi Misty Camp lo salta. Elimina quel file per scaricarlo di nuovo.

**«Un download è già in corso»**
Un’altra attività di download non è ancora terminata. Attendi la fine prima di iniziarne una nuova.

**Alcuni o tutti i file non sono stati scaricati**
Controlla i motivi nel Log dei download, verifica rete, proxy e permessi del disco, poi riprova. I file già scaricati non vengono riscaricati; i brani falliti vengono ritentati nella prossima attività.

**Non trovo i file scaricati**
Fai clic su Apri cartella download nella scheda Cartella di download attuale oppure cerca il percorso mostrato dall’app. La posizione predefinita è `MistyDownload` nella cartella personale.

**Misty Camp carica i miei dati?**
Non serve un account e non c’è telemetria. I contenuti scaricati vengono scritti solo nella cartella locale che scegli e le impostazioni restano sul tuo computer.

## File di configurazione

- **Preferenze**: `~/.misty/pref.json` (cartella di download, download simultanei, impostazioni proxy).
- **Stato della finestra**: `misty-camp/window_state.json` nella cartella di configurazione di sistema. Su macOS: `~/Library/Application Support/misty-camp/window_state.json`. La variabile d’ambiente `MISTY_CONFIG_DIR` modifica temporaneamente la posizione.
- **Log dei download**: conservato solo in memoria durante la sessione corrente e cancellato all’uscita.

## Altri documenti

- [Guida per sviluppatori](../development.md) (attualmente in cinese): stack, architettura, build e test.
- [Indice della documentazione](../README.md).
- [Marchio e icone](../brand/README.md): linee guida del marchio e risorse icona di Misty Camp.
