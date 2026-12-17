# Misty Camp

**Transformez un album ou un morceau BandCamp en fichiers MP3 soigneusement organisés.**

Misty Camp est un téléchargeur BandCamp local-first. Collez l’URL d’une page d’album ou de morceau : il analyse la liste des morceaux, télécharge les MP3 en parallèle et écrit le titre, l’artiste, l’album, le numéro de piste et la pochette dans les balises ID3. L’application repose sur Wails v3 et Vue 3, avec des thèmes clair / sombre et neuf langues d’interface.

[English](../../README.md) · [简体中文](README.zh-Hans.md) · [繁體中文](README.zh-Hant.md) · [日本語](README.ja.md) · **Français** · [Deutsch](README.de.md) · [Español](README.es.md) · [Italiano](README.it.md) · [한국어](README.ko.md)

> **Avis aux utilisateurs de Chine continentale** : BandCamp n’est généralement pas accessible directement depuis la Chine continentale et **l’utilisation d’un proxy est obligatoire** pour télécharger avec Misty Camp. Ouvrez Paramètres → Proxy, activez le proxy, saisissez une adresse HTTP / HTTPS / SOCKS5 fonctionnelle, enregistrez les paramètres, puis lancez le téléchargement.

![Page de téléchargement de Misty Camp](../screenshots/home.png)

![Page des paramètres de Misty Camp](../screenshots/setting.png)

## Fonctionnalités

- **Albums et morceaux** : prend en charge les liens de pages d’album et de morceau BandCamp.
- **Balises automatiques** : écrit les champs ID3v2 titre, artiste, album, numéro de piste et pochette.
- **Téléchargements en parallèle** : télécharge 1 à 10 morceaux à la fois selon vos paramètres ; la pochette est réutilisée au sein d’une tâche.
- **Écriture sûre** : les données sont d’abord écrites dans un fichier temporaire `.part`, puis renommées atomiquement après l’ajout des balises ; une interruption ou un échec ne laisse jamais un fichier qui semble complet.
- **Nouvelles tentatives automatiques** : délais homogènes pour les pages, pochettes et fichiers audio ; les erreurs réseau, les réponses 429 et 5xx sont réessayées automatiquement.
- **Pas de doublons** : un fichier non vide du même nom déjà présent est ignoré et signalé dans le journal.
- **Prise en charge du proxy** : proxy HTTP / HTTPS / SOCKS5.
- **Apparences multiples** : clair / sombre / suivre le système, et neuf langues d’interface : English, 简体中文, 繁體中文, 日本語, Français, Deutsch, Español, Italiano, 한국어.
- **Mémorisation de la fenêtre** : restaure la taille, la position et l’état maximisé / plein écran au prochain lancement.
- **Mises à jour automatiques** : vérifie GitHub Releases au démarrage et depuis les Paramètres, vérifie le téléchargement par SHA-256 et redémarre dans la nouvelle version.

## Téléchargement et installation

Rendez-vous sur [GitHub Releases](https://github.com/caiknife/misty-camp/releases) et téléchargez l’archive correspondant à votre plateforme :

| Système | Choisissez l’archive portant ce repère |
| --- | --- |
| macOS (puce Apple) | `mac_arm64` (`.tar.gz`) |
| macOS (Intel) | `mac_intel` (`.tar.gz`) |
| Windows (x64) | `windows_x64` (`.zip`) |
| Windows (ARM64) | `windows_arm64` (`.zip`) |
| Linux (x64) | `linux_x64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |
| Linux (ARM64) | `linux_arm64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |

- **macOS** : décompressez le `.tar.gz`, déplacez `misty-camp.app` dans le dossier Applications, puis ouvrez-le. Si macOS bloque l’application, faites un clic droit dessus dans le Finder et choisissez « Ouvrir », ou autorisez-la dans « Réglages Système → Confidentialité et sécurité ».
- **Windows** : décompressez le `.zip` et lancez `misty-camp.exe`. Si SmartScreen s’affiche, vérifiez que le fichier provient bien des Releases de ce projet, puis choisissez « Informations complémentaires → Exécuter quand même ».
- **Linux** : téléchargez le fichier `.AppImage` puis rendez-le exécutable avant de le lancer, ou installez le paquet `.deb`, `.rpm` ou `.pkg.tar.zst` correspondant à votre distribution. Les paquets `.deb` / `.rpm` / Arch nécessitent GTK4 et WebKitGTK 6.0 (par exemple Ubuntu 24.04 ou plus récent).
- **Autres plateformes** : vous pouvez compiler depuis les sources ; consultez le [guide du développeur](../development.md).

> Les Releases officielles proposent actuellement des paquets pour Linux, macOS et Windows. Le nom exact des fichiers peut varier ; consultez la page Releases.

## Démarrage rapide

1. Ouvrez Misty Camp et accédez à la page Télécharger dans la barre latérale gauche.
2. Copiez l’URL d’une page **album ou morceau** BandCamp et collez-la dans le champ Lien BandCamp.
3. Vérifiez l’emplacement indiqué dans la carte Dossier de téléchargement actuel. Cliquez sur Ouvrir le dossier de téléchargement pour voir le dossier, ou sur Changer de dossier pour choisir un nouvel emplacement dans les Paramètres.
4. Cliquez sur Lancer le téléchargement. Le journal affiche la progression : Analyse, Début du téléchargement, Écriture des tags, etc.
5. Une fois terminé, le message **Téléchargement terminé** apparaît en bas avec un **compte à rebours de 10 secondes**. Cliquez sur Ouvrir le dossier de téléchargement dans le message pour voir les fichiers ; le message se ferme automatiquement à la fin du compte à rebours.

Pendant un téléchargement, le bouton devient Téléchargement… et est désactivé. Une seule tâche de téléchargement peut s’exécuter à la fois : attendez qu’elle se termine avant d’en lancer une autre.

## Liens pris en charge

```text
https://<artist>.bandcamp.com/album/<album-slug>
https://<artist>.bandcamp.com/track/<track-slug>
```

- Le lien doit pointer vers une **page d’album ou de morceau** d’un domaine `https://*.bandcamp.com`. Il peut se terminer par `/` et contenir des paramètres de requête.
- Les sous-domaines d’artistes et les slugs contenant des tirets sont pris en charge.
- Les pages d’accueil, de recherche et de playlist BandCamp, les autres sites et les URL directes vers un fichier audio ne sont pas pris en charge.
- Si le format du lien est incorrect, vous verrez « Saisissez un lien de téléchargement » ou « Saisissez un lien BandCamp valide ».

## Fichiers téléchargés et balises

Le dossier de téléchargement par défaut est `MistyDownload` dans votre dossier personnel. Chaque album a son propre dossier et chaque morceau devient un fichier MP3 :

```text
<dossier de téléchargement>/<artiste>/<album>/01 - <artiste> - <titre>.mp3
<dossier de téléchargement>/<artiste>/<album>/02 - <artiste> - <titre>.mp3
```

Chaque MP3 reçoit les informations suivantes :

- Titre (Title)
- Artiste (Artist)
- Album (Album)
- Numéro de piste (Track)
- Pochette (Front Cover)

L’audio est la version MP3 fournie par la page BandCamp (128 kbps).

Quelques détails :

- **Fichier déjà présent** : un fichier non vide du même nom à l’emplacement cible est ignoré ; il n’est ni écrasé ni réétiqueté. Supprimez l’ancien fichier pour le télécharger de nouveau.
- **Nettoyage des noms** : les caractères dangereux pour le système de fichiers sont remplacés par des virgules et les champs vides reçoivent un nom générique. Les chemins générés restent toujours dans le dossier de téléchargement.
- **Fichiers temporaires** : pendant un téléchargement, vous pouvez voir des fichiers `.misty-download-*.part`. Après succès, ils sont renommés en `.mp3` ; en cas d’échec, ils sont supprimés automatiquement.
- **Échecs et nouvelles tentatives** : les erreurs réseau temporaires et les réponses 429 / 5xx sont réessayées deux fois. Un morceau en échec n’empêche pas les autres de continuer ; à la fin, le nombre d’échecs s’affiche et vous pouvez consulter les détails dans le Journal des téléchargements.
- **Journal des téléchargements** : conservé uniquement pendant la session en cours et effacé à la fermeture de l’application.

## Paramètres

Ouvrez les Paramètres depuis la barre latérale gauche. Après modification, cliquez sur Enregistrer les paramètres ; la page confirme par « Paramètres enregistrés ».

### Dossier de téléchargement

- Cliquez sur Choisir un dossier pour sélectionner un dossier, puis cliquez sur Enregistrer les paramètres.
- Par défaut, il s’agit de `MistyDownload` dans votre dossier personnel. S’il n’existe pas, il est créé lors du premier téléchargement ou lorsque vous cliquez sur Ouvrir le dossier de téléchargement.
- La carte Dossier de téléchargement actuel de la page Télécharger propose Ouvrir le dossier de téléchargement (dans le gestionnaire de fichiers du système) et le lien Changer de dossier, qui ouvre les Paramètres.

### Téléchargements simultanés

- Plage : 1–10 ; valeur par défaut : 10.
- Une valeur plus élevée télécharge plus de morceaux en même temps et consomme plus de bande passante.

### Proxy

- Activez l’interrupteur du proxy et saisissez une adresse telle que `http://127.0.0.1:7890` ou `socks5://127.0.0.1:7897`.
- HTTP / HTTPS / SOCKS5 sont pris en charge ; le format est `protocole://hôte:port`.
- Le proxy est utilisé pour l’analyse des pages, le téléchargement des pochettes et celui de l’audio. Enregistrez les paramètres pour l’appliquer à la prochaine tâche.
- Désactiver le proxy ne vide pas l’adresse saisie, ce qui permet de le réactiver plus tard.

### Rétablir les valeurs par défaut

Rétablir les valeurs par défaut réinitialise et enregistre immédiatement : le dossier de téléchargement revient à sa valeur par défaut, les téléchargements simultanés reviennent à 10, le proxy est désactivé et son adresse est effacée.

### Mises à jour du logiciel

La section Mises à jour du logiciel des Paramètres affiche la version actuelle et un bouton Rechercher des mises à jour. Misty Camp vérifie aussi automatiquement au démarrage. Lorsqu’une nouvelle version est trouvée, la fenêtre affiche ses notes de version. Choisissez Télécharger et installer, puis Redémarrer pour mettre à jour ; le fichier téléchargé est vérifié avec sa somme SHA-256 avant l’installation.

Sous Linux, la mise à jour intégrée est prise en charge uniquement pour la version AppImage. Si vous avez installé le paquet `.deb`, `.rpm`, ou Arch, mettez-le à jour via votre gestionnaire de paquets.

## Apparence et langue

- Le **bouton globe** de la barre de titre change la langue de l’interface : suivre le système, 简体中文, 繁體中文, English, 日本語, Français, Deutsch, Español, Italiano et 한국어. Un message affiche la langue nouvellement sélectionnée.
- Le **bouton d’apparence** de la barre de titre alterne suivre le système → clair → sombre. Les choix de thème et de langue sont enregistrés localement et restaurés au prochain lancement.
- La taille, la position et l’état maximisé / plein écran de la fenêtre sont mémorisés automatiquement ; si les écrans changent, la fenêtre est ramenée dans une zone visible.

## FAQ

**« Saisissez un lien de téléchargement » ou « Saisissez un lien BandCamp valide »**
Collez une URL complète `https://` de page d’album ou de morceau ; elle doit contenir `bandcamp.com/album/...` ou `bandcamp.com/track/...`.

**« Impossible de récupérer la page. Veuillez réessayer. » ou « Impossible d’analyser la page. Veuillez réessayer. »**
Vérifiez la connexion réseau et les paramètres du proxy, assurez-vous que le lien s’ouvre dans un navigateur, puis réessayez. Une modification de la structure des pages BandCamp peut aussi faire échouer l’analyse.

**« Aucune piste téléchargeable trouvée »**
La page ne contient aucun audio téléchargeable ou ce n’est pas une page d’album / de morceau prise en charge. Vérifiez que vous avez collé une URL complète de page BandCamp.

**Le journal indique « Le fichier existe déjà »**
Un fichier non vide du même nom existe déjà dans le dossier cible ; Misty Camp l’ignore. Supprimez ce fichier si vous souhaitez le télécharger de nouveau.

**« Un téléchargement est déjà en cours »**
Une autre tâche de téléchargement n’est pas encore terminée. Attendez sa fin avant d’en démarrer une nouvelle.

**Certains ou tous les fichiers n’ont pas pu être téléchargés**
Consultez les raisons dans le Journal des téléchargements, vérifiez le réseau, le proxy et les droits du disque, puis réessayez. Les fichiers déjà téléchargés ne sont pas téléchargés de nouveau ; les morceaux en échec sont retentés lors de la prochaine tâche.

**Je ne trouve pas les fichiers téléchargés**
Cliquez sur Ouvrir le dossier de téléchargement dans la carte Dossier de téléchargement actuel, ou cherchez le chemin affiché dans l’application. Par défaut, il s’agit de `MistyDownload` dans votre dossier personnel.

**Misty Camp envoie-t-il mes données ?**
Aucun compte n’est requis et il n’y a pas de télémétrie. Les téléchargements sont uniquement écrits dans le dossier local que vous choisissez et les paramètres restent sur votre ordinateur.

## Fichiers de configuration

- **Préférences** : `~/.misty/pref.json` (dossier de téléchargement, téléchargements simultanés, paramètres du proxy).
- **État de la fenêtre** : `misty-camp/window_state.json` dans le dossier de configuration système. Sur macOS : `~/Library/Application Support/misty-camp/window_state.json`. La variable d’environnement `MISTY_CONFIG_DIR` permet de modifier temporairement son emplacement.
- **Journal des téléchargements** : conservé uniquement en mémoire pendant la session en cours et effacé à la fermeture.

## Documentation complémentaire

- [Guide du développeur](../development.md) (actuellement en chinois) : technologies, architecture, compilation et tests.
- [Index de la documentation](../README.md).
- [Marque et icônes](../brand/README.md) : charte visuelle et ressources d’icônes de Misty Camp.
