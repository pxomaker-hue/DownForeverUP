# DownForeverUP!

DownForeverUP! est un installateur portable et indépendant pour Windows x64. Il permet de télécharger un build précis de World of Warcraft® depuis les CDN publics de Blizzard et de l’installer dans son propre dossier. L’exécutable contient l’utilitaire et ses licences. Les fichiers du jeu sont téléchargés au moment de l’installation.

**[Télécharger DownForeverUP! pour Windows x64](https://github.com/pxomaker-hue/DownForeverUP/releases/latest)**

1. Télécharge et lance `DownForeverUP-windows-x64.exe`.
2. Choisis l’édition, le build, la langue du jeu et un dossier de destination.
3. Clique sur **Installer**. À la fin, le journal indique le sous-dossier du client installé.

Pour consulter ou exporter les textes de licence, ouvre **Aide → Licences**.

- Catalogue intégré par édition, avec prise en charge d’un catalogue personnalisé.
- Réutilisation facultative des fichiers d’une installation existante, lue en lecture seule.
- Vérification des fichiers, reprise après annulation et réparation des données abîmées.
- Estimation de l’espace disque, journal copiable et interface en français, anglais, espagnol et allemand.

![Aperçu de DownForeverUP! sous Windows](docs/images/wowdlauncher-window.png)

## Installer un build

Le menu **Interface**, en bas à droite, propose le français, l’anglais, l’espagnol et l’allemand. Le choix
et le réglage de la langue du jeu sont mémorisés dans `%APPDATA%\WoWDLauncher\settings.json`.
Par défaut, **Auto** suit la langue de l’interface et affiche le code utilisé pour le jeu.
Tu peux choisir une autre langue et revenir à **Auto** à tout moment.

Les onglets en haut filtrent le [catalogue intégré](internal/wowd/builds.json) par édition.
Chaque onglet reprend la couleur de son édition. L’onglet actif se raccorde au bord du panneau.
Une transition oblique reprend la couleur de l’édition et suit le réglage d’animation Windows.
Un soulignement indique le focus au clavier.
Une édition apparaît si elle contient au moins un build installable. Les touches
fléchées changent d’onglet quand la barre a le focus. **Début** et **Fin** sélectionnent le premier et
le dernier onglet. Chaque édition mémorise le build choisi et les dossiers saisis pendant la session.
Dans une édition visible, un build signalé indisponible reste consultable avec le bouton **Installer** désactivé.

Pour utiliser ton propre catalogue, place un `builds.json` à côté de `DownForeverUP!.exe` et relance le programme.
Chaque entrée contient `version`, `build_id`, `build_config`, `cdn_config` et éventuellement `note`. Les deux clés sont
des hashs hexadécimaux de 32 caractères. Le champ `edition` accepte `forever`, `classic-era`, `tbc`, `wrath`,
`cataclysm`, `pandaria`, `draenor`, `legion`, `bfa`, `shadowlands`, `dragonflight`, `the-war-within` et `midnight`.
Les entrées sans `edition` restent dans Forever. Le champ optionnel `unavailable: true` désactive l’installation du build.
Le champ optionnel `disk_bytes` indique la taille estimée en octets pour chaque langue du jeu
(`frFR`, `enUS`, `esES`, `deDE`). Les valeurs intégrées proviennent des manifestes Blizzard pour Windows x64.
L’encart à côté du dossier de destination indique la taille de la copie finale, arrondie au Go supérieur.
Lorsque les données manquent pour le build choisi, l’indication « autre build » donne un ordre de grandeur
basé sur la plus grande taille connue pour cette langue dans la même édition.
Les clients d’origine au format MPQ restent hors du périmètre du moteur CASC.

1. Sélectionne l’édition et le build. Vérifie la langue du jeu (français, anglais américain, espagnol d’Espagne ou allemand).
   **Parcourir…** choisit
   un dossier parent et propose un nouveau sous-dossier nommé d’après le build et la langue. Tu peux modifier ce
   chemin. Pour réutiliser des données, indique la racine de l’ancien client, contenant `.build.info` et `Data`.
   Ferme le jeu et Battle.net avant de réutiliser leurs fichiers. Prévois l’espace d’une installation indépendante.
2. Clique sur **Installer**. La progression compte les fichiers vérifiés ou téléchargés, puis les objets CASC.
   Le chemin du sous-dossier du jeu (par exemple `_forever_` ou `_retail_`) s’affiche à la fin. **Afficher le journal** ouvre le volet qui contient
   **Copier le journal**. Le volet s’ouvre automatiquement si une erreur survient.

Au premier lancement d’un build, le dernier dossier du chemin doit être neuf. Le lanceur le crée et le réserve
au même build, avec les mêmes hashs et la même langue. Clique de nouveau sur **Installer** avec ce dossier pour
reprendre ou réparer. Le moteur vérifie les fichiers existants et récupère les objets manquants ou abîmés. La
source optionnelle est ouverte en lecture seule et sert uniquement aux contenus dont la clé correspond au build.

La fenêtre est native. Les téléchargements de l’outil utilisent `level3.blizzard.com` et `us.cdn.blizzard.com`,
sous `tpr/wow`, en connexion directe. Les redirections sont refusées. La présence d’un ancien build sur les CDN
dépend des objets que Blizzard conserve encore. En cas de fichier introuvable, le journal indique son identifiant.

## Compiler et tester

```powershell
.\scripts\build-wowd.ps1
go test ./...
```

Le script produit `dist/downforeverup-windows-x64/DownForeverUP!.exe`. Pour compiler sans PowerShell,
génère d’abord les ressources avec le Go de ta machine, puis cible Windows x64.

```sh
go run ./scripts/winres -name 'DownForeverUP!.exe' -product 'DownForeverUP!' -internal-name downforeverup -system-dpi \
  -icon cmd/wowdlauncher/assets/foreverup-icon.png -out cmd/wowdlauncher/rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags=-H=windowsgui \
  -o 'DownForeverUP!.exe' ./cmd/wowdlauncher
```

Les tests d’installation utilisent un faux CDN local. Sur le PC cible, vérifie qu’un build dont tu possèdes les
deux hashs est disponible sur le CDN et que le client complet obtenu démarre avec ton environnement de test.

## Préparer une distribution Windows

```powershell
.\scripts\package-wowd.ps1
```

Le script compile l’application et prépare `dist/DownForeverUP-windows-x64.exe` et `dist/SHA256SUMS.txt`.
Pour utiliser l’exécutable déjà compilé, ajoute `-UseExistingBuild`.

La release GitHub fournit l’EXE et `SHA256SUMS.txt`. Le code source correspondant est disponible dans l’archive
**Source code** du même tag.

## Licence et attribution

DownForeverUP! est distribué sous [GPL-2.0](LICENSE). Le moteur TACT/CASC et le sélecteur de dossiers proviennent
de [Project Everlake](https://github.com/buildthehomelab/wow-everlake-launcher), commit `0d39931`. La police
[Roboto](https://github.com/googlefonts/roboto-3-classic) est utilisée sous
[licence SIL Open Font License 1.1](cmd/wowdlauncher/assets/fonts/OFL.txt).

World of Warcraft® est une marque de Blizzard Entertainment. DownForeverUP! est un projet indépendant de Blizzard.

## Code hérité

Le moteur et le lanceur Everlake d’origine sont conservés dans le dépôt. Sa [documentation](docs/everlake/README.md)
et ses anciens workflows de publication sont archivés. Le workflow actif teste et prépare le paquet DownForeverUP!
sous Windows.
