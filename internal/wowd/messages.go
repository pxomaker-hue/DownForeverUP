package wowd

import "github.com/buildthehomelab/wow-everlake-launcher/internal/localize"

var (
	textBuildEdition     = localize.Text{"builds.json, entrée %d : version incompatible avec l’édition %q", "builds.json, entry %d: version does not match edition %q", "builds.json, entrada %d: la versión no corresponde a la edición %q", "builds.json, Eintrag %d: Version passt nicht zur Edition %q"}
	textInvalidEdition   = localize.Text{"Édition %q incompatible avec la version %s", "Edition %q does not match version %s", "La edición %q no corresponde a la versión %s", "Edition %q passt nicht zur Version %s"}
	textUnavailableBuild = localize.Text{"Build %s signalé indisponible sur le CDN Blizzard", "Build %s is marked unavailable on the Blizzard CDN", "La compilación %s figura como no disponible en la CDN de Blizzard", "Build %s ist als nicht verfügbar im Blizzard-CDN markiert"}
	textReadCatalog      = localize.Text{"lecture de builds.json à côté de l’exécutable (%s) : %w", "could not read builds.json next to the executable (%s): %w", "no se pudo leer builds.json junto al ejecutable (%s): %w", "builds.json neben der ausführbaren Datei (%s) konnte nicht gelesen werden: %w"}
	textCatalogArray     = localize.Text{"builds.json doit contenir un seul tableau JSON", "builds.json must contain a single JSON array", "builds.json debe contener un único array JSON", "builds.json muss genau ein JSON-Array enthalten"}
	textCatalogEmpty     = localize.Text{"builds.json doit contenir au moins un build", "builds.json must contain at least one build", "builds.json debe contener al menos una versión", "builds.json muss mindestens eine Spielversion enthalten"}
	textBuildVersion     = localize.Text{"builds.json, entrée %d : la version doit se terminer par le build_id", "builds.json, entry %d: the version must end with its build_id", "builds.json, entrada %d: la versión debe terminar con el build_id", "builds.json, Eintrag %d: Die Version muss mit der build_id enden"}
	textDuplicateBuild   = localize.Text{"builds.json : build_id %d présent plusieurs fois", "builds.json: duplicate build_id %d", "builds.json: build_id %d duplicado", "builds.json: doppelte build_id %d"}
	textIncompletePin    = localize.Text{
		"build %s incomplet : renseigne build_config et cdn_config dans builds.json",
		"build %s is incomplete: fill in build_config and cdn_config in builds.json",
		"la versión %s está incompleta: rellena build_config y cdn_config en builds.json",
		"Version %s ist unvollständig: Ergänze build_config und cdn_config in builds.json",
	}
	textInvalidPin    = localize.Text{"build %s invalide : %w", "invalid build %s: %w", "versión %s no válida: %w", "ungültige Version %s: %w"}
	textUnknownLocale = localize.Text{"langue du jeu inconnue : %q", "unknown game language: %q", "idioma del juego desconocido: %q", "unbekannte Spielsprache: %q"}
	textBuild         = localize.Text{"Build %s · %s", "Build %s · %s", "Versión %s · %s", "Version %s · %s"}
	textTarget        = localize.Text{"Destination : %s", "Destination: %s", "Destino: %s", "Ziel: %s"}
	textCDNMissing    = localize.Text{
		"build %s : objet introuvable sur les deux CDN Blizzard (HTTP 404). Le build peut ne plus être disponible : %w",
		"build %s: object not found on either Blizzard CDN (HTTP 404). The build may no longer be available: %w",
		"versión %s: objeto no encontrado en ninguno de los CDN de Blizzard (HTTP 404). Es posible que la versión ya no esté disponible: %w",
		"Version %s: Objekt auf beiden Blizzard-CDNs nicht gefunden (HTTP 404). Die Version ist möglicherweise nicht mehr verfügbar: %w",
	}
	textObjectMissing     = localize.Text{"Objet introuvable : %s", "Object not found: %s", "Objeto no encontrado: %s", "Objekt nicht gefunden: %s"}
	textInstallIncomplete = localize.Text{
		"build %s incomplet : %d objet(s) manquant(s), %d abîmé(s). Le build peut ne plus être disponible sur le CDN",
		"build %s is incomplete: %d missing and %d damaged objects. The build may no longer be available on the CDN",
		"versión %s incompleta: %d objetos ausentes y %d dañados. Es posible que la versión ya no esté disponible en el CDN",
		"Version %s ist unvollständig: %d fehlende und %d beschädigte Objekte. Die Version ist möglicherweise nicht mehr im CDN verfügbar",
	}
	textDestinationError    = localize.Text{"destination : %w", "destination: %w", "destino: %w", "Zielordner: %w"}
	textParentError         = localize.Text{"dossier parent de la destination : %w", "destination parent folder: %w", "carpeta superior del destino: %w", "übergeordneter Zielordner: %w"}
	textSourceError         = localize.Text{"source : %w", "source: %w", "origen: %w", "Quelle: %w"}
	textRootDestination     = localize.Text{"choisis un nouveau sous-dossier, pas la racine du disque", "choose a new subfolder instead of the drive root", "elige una subcarpeta nueva en lugar de la raíz de la unidad", "wähle einen neuen Unterordner statt des Laufwerkstamms"}
	textSeparateFolders     = localize.Text{"choisis deux dossiers séparés pour la source et la destination", "choose separate folders for the source and destination", "elige carpetas separadas para el origen y el destino", "wähle getrennte Ordner für Quelle und Ziel"}
	textNestedInstallation  = localize.Text{"la destination se trouve dans une autre installation : %s", "the destination is inside another installation: %s", "el destino está dentro de otra instalación: %s", "der Zielordner liegt in einer anderen Installation: %s"}
	textRefusedDestination  = localize.Text{"destination refusée : %s", "destination refused: %s", "destino rechazado: %s", "Zielordner abgelehnt: %s"}
	textExistingDestination = localize.Text{
		"%s existe déjà. Choisis un nouveau dossier ou reprends un dossier créé par WoWDLauncher",
		"%s already exists. Choose a new folder or resume in one created by WoWDLauncher",
		"%s ya existe. Elige una carpeta nueva o reanuda en una creada por WoWDLauncher",
		"%s ist bereits vorhanden. Wähle einen neuen Ordner oder setze in einem von WoWDLauncher erstellten Ordner fort",
	}
	textInvalidMarker  = localize.Text{"marqueur de destination illisible dans %s : %w", "unreadable installation marker in %s: %w", "marcador de instalación ilegible en %s: %w", "Installationsmarkierung in %s ist nicht lesbar: %w"}
	textReservedTarget = localize.Text{
		"%s est réservé au build %s (%s). Sélectionne ce build dans la même langue ou choisis un autre dossier",
		"%s is reserved for build %s (%s). Select that build and language or choose a different folder",
		"%s está reservado para la versión %s (%s). Selecciona esa versión e idioma o elige otra carpeta",
		"%s ist für Version %s (%s) reserviert. Wähle diese Version und Sprache oder einen anderen Ordner",
	}
	textLinkedFile    = localize.Text{"lien ou fichier spécial dans la destination : %s", "link or special file in the destination: %s", "enlace o archivo especial en el destino: %s", "Verknüpfung oder Spezialdatei im Zielordner: %s"}
	textNotFolder     = localize.Text{"%s n’est pas un dossier", "%s is not a folder", "%s no es una carpeta", "%s ist kein Ordner"}
	textLocalPath     = localize.Text{"saisis un chemin absolu sur un disque local : %s", "enter an absolute path on a local drive: %s", "introduce una ruta absoluta en una unidad local: %s", "gib einen absoluten Pfad auf einem lokalen Laufwerk ein: %s"}
	textAbsolutePath  = localize.Text{"saisis un chemin absolu : %s", "enter an absolute path: %s", "introduce una ruta absoluta: %s", "gib einen absoluten Pfad ein: %s"}
	textInvalidFolder = localize.Text{"nom de dossier Windows invalide : %q", "invalid Windows folder name: %q", "nombre de carpeta de Windows no válido: %q", "ungültiger Windows-Ordnername: %q"}
	textLocalDisk     = localize.Text{"choisis un disque local accessible : %s", "choose an accessible local drive: %s", "elige una unidad local accesible: %s", "wähle ein zugängliches lokales Laufwerk: %s"}
	textHardLink      = localize.Text{"fichier CASC partagé par lien physique : %s", "CASC file shared through a hard link: %s", "archivo CASC compartido mediante un enlace duro: %s", "CASC-Datei mit einer harten Verknüpfung: %s"}
)

// Engine logs arrive as format strings and arguments. Translate the format
// before substitution so paths, checksums and original diagnostic data are preserved.
var engineMessages = map[string]localize.Text{
	"Reusing verified content from %s (%d indexed objects); missing or damaged content will download": {
		"Réutilisation du contenu vérifié depuis %s (%d objets indexés). Les objets absents ou abîmés seront téléchargés.",
		"Reusing verified content from %s (%d indexed objects); missing or damaged content will download",
		"Reutilizando contenido verificado de %s (%d objetos indexados). Se descargará el contenido ausente o dañado.",
		"Geprüfte Inhalte aus %s werden wiederverwendet (%d indizierte Objekte). Fehlende oder beschädigte Inhalte werden heruntergeladen.",
	},
	"build %s (%s), CDN config %s":        {"Build %s (%s), configuration CDN %s", "Build %s (%s), CDN config %s", "Versión %s (%s), configuración CDN %s", "Version %s (%s), CDN-Konfiguration %s"},
	"encoding file: %d content keys":      {"Fichier d’encodage : %d clés de contenu", "Encoding file: %d content keys", "Archivo de codificación: %d claves de contenido", "Encoding-Datei: %d Inhaltsschlüssel"},
	"%d archive indexes, %d stored files": {"%d index d’archives, %d fichiers stockés", "%d archive indexes, %d stored files", "%d índices de archivo, %d archivos almacenados", "%d Archivindizes, %d gespeicherte Dateien"},
	"install manifest: %d of %d loose files match %s": {
		"Manifeste d’installation : %d fichiers sur %d correspondent à %s", "Install manifest: %d of %d loose files match %s",
		"Manifiesto de instalación: %d de %d archivos coinciden con %s", "Installationsmanifest: %d von %d Einzeldateien entsprechen %s",
	},
	"download manifest: %d of %d stored files match %s (plus the build's own files)": {
		"Manifeste de téléchargement : %d fichiers sur %d correspondent à %s, plus les fichiers propres au build",
		"Download manifest: %d of %d stored files match %s (plus the build's own files)",
		"Manifiesto de descarga: %d de %d archivos coinciden con %s, además de los archivos propios de la versión",
		"Downloadmanifest: %d von %d Dateien entsprechen %s, zusätzlich zu den Dateien der Version",
	},
	"data: %d to fetch in %d requests, %d already stored": {
		"Données : %d éléments à télécharger en %d requêtes, %d déjà stockés", "Data: %d to fetch in %d requests, %d already stored",
		"Datos: %d elementos por descargar en %d solicitudes, %d ya almacenados", "Daten: %d Objekte in %d Anfragen herunterzuladen, %d bereits gespeichert",
	},
	"... %d MB downloaded (%.1f MB/s), %d loose files, %d data files": {
		"… %d Mio téléchargés (%.1f Mio/s), %d fichiers du jeu, %d objets CASC", "… %d MiB downloaded (%.1f MiB/s), %d game files, %d CASC objects",
		"… %d MiB descargados (%.1f MiB/s), %d archivos del juego, %d objetos CASC", "… %d MiB heruntergeladen (%.1f MiB/s), %d Spieldateien, %d CASC-Objekte",
	},
	"Verified local files: %d reused without downloading": {
		"Fichiers locaux vérifiés : %d réutilisés sans téléchargement", "Verified local files: %d reused without downloading",
		"Archivos locales verificados: %d reutilizados sin descargar", "Geprüfte lokale Dateien: %d ohne Download wiederverwendet",
	},
	"archive header repaired: %s":           {"En-tête d’archive réparé : %s", "Archive header repaired: %s", "Cabecera del archivo reparada: %s", "Archivkopf repariert: %s"},
	"removed the game's repair marker (%s)": {"Marqueur de réparation retiré (%s)", "Removed the game's repair marker (%s)", "Marcador de reparación del juego eliminado (%s)", "Reparaturmarkierung des Spiels entfernt (%s)"},
}
