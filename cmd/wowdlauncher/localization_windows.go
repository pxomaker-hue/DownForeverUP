package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/casc"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

var (
	textSubtitle       = localize.Text{"Installez la version dont vous avez besoin", "Install the version you need", "Instala la versión que necesitas", "Installiere die Version, die du brauchst"}
	textHelpButton     = localize.Text{"?  &Aide", "?  &Help", "?  A&yuda", "?  &Hilfe"}
	textHelpTitle      = localize.Text{"Guide d’installation", "Installation guide", "Guía de instalación", "Installationshilfe"}
	textHelpClose      = localize.Text{"Fermer", "Close", "Cerrar", "Schließen"}
	textLicensesButton = localize.Text{"&Licences", "&Licenses", "&Licencias", "&Lizenzen"}
	textLicensesTitle  = localize.Text{"Licences", "Licenses", "Licencias", "Lizenzen"}
	textLicensesExport = localize.Text{"&Exporter en texte…", "&Export as text…", "&Exportar texto…", "Als Text &speichern…"}
	textLicensesSave   = localize.Text{"Enregistrer les licences", "Save licenses", "Guardar las licencias", "Lizenzen speichern"}
	textLicensesError  = localize.Text{"Impossible d’enregistrer les licences : %v", "Could not save the licenses: %v", "No se pudieron guardar las licencias: %v", "Die Lizenzen konnten nicht gespeichert werden: %v"}
	textHelpGuide      = localize.Text{
		`1. Préparez Battle.net. Désactivez les mises à jour automatiques de WoW, ou fermez Battle.net avant de commencer.

2. Choisissez l’onglet de l’édition du jeu, puis le build demandé.

3. Choisissez un nouveau dossier de destination. Prévoyez environ la taille du jeu en espace libre, soit environ le double de l’espace occupé au total si vous gardez les deux installations.

4. Pour gagner du temps, cochez « Réutiliser une installation existante » et sélectionnez son dossier. Les fichiers réutilisables seront copiés depuis cette installation, évitant de les télécharger à nouveau.

5. Cliquez sur « Installer », puis sur « Afficher le journal » pour suivre l’installation et vérifier que tout se passe bien.`,
		`1. Prepare Battle.net. Turn off automatic WoW updates, or close Battle.net before you start.

2. Choose the game edition tab, then the build you need.

3. Pick a new destination folder. Allow roughly the size of the game in free space, or about twice that size in total if you keep both installations.

4. To save time, tick “Reuse an existing installation” and select its folder. Reusable files will be copied from that installation, saving you from downloading them again.

5. Click “Install”, then “Show log” to follow the installation and check that everything is going smoothly.`,
		`1. Prepara Battle.net. Desactiva las actualizaciones automáticas de WoW o cierra Battle.net antes de empezar.

2. Elige la pestaña de la edición y luego la compilación que necesitas.

3. Elige una carpeta de destino nueva. Reserva un espacio libre similar al tamaño del juego. Si conservas ambas instalaciones, ocuparán aproximadamente el doble en total.

4. Para ahorrar tiempo, marca «Reutilizar una instalación existente» y selecciona su carpeta. Los archivos reutilizables se copiarán desde esa instalación y así evitarás descargarlos de nuevo.

5. Haz clic en «Instalar» y luego en «Mostrar el registro» para seguir la instalación y comprobar que todo marcha bien.`,
		`1. Bereite Battle.net vor. Deaktiviere automatische WoW-Updates oder schließe Battle.net, bevor du beginnst.

2. Wähle den Reiter der Edition und dann den benötigten Build.

3. Wähle einen neuen Zielordner. Halte ungefähr die Größe des Spiels als freien Speicherplatz bereit. Beide Installationen belegen zusammen etwa doppelt so viel Speicherplatz.

4. Um Zeit zu sparen, aktiviere „Vorhandene Installation wiederverwenden“ und wähle ihren Ordner aus. Wiederverwendbare Dateien werden daraus kopiert und müssen nicht erneut heruntergeladen werden.

5. Klicke auf „Installieren“ und dann auf „Protokoll anzeigen“, um die Installation zu verfolgen und zu prüfen, ob alles wie erwartet läuft.`,
	}
	textBuildLabel              = localize.Text{"&Build du jeu", "Game &build", "&Compilación del juego", "Spiel&build"}
	textNoInstallableBuild      = localize.Text{"Aucun build installable. Vérifiez le catalogue builds.json.", "No installable builds. Check the builds.json catalogue.", "No hay compilaciones instalables. Revisa el catálogo builds.json.", "Keine installierbaren Builds. Prüfe den Katalog builds.json."}
	textEditionBuildUnavailable = localize.Text{"Ce build est indisponible sur le CDN Blizzard.", "This build is unavailable on Blizzard’s CDN.", "Esta compilación no está disponible en la CDN de Blizzard.", "Dieser Build ist im Blizzard-CDN nicht verfügbar."}
	textAutomaticGameLanguage   = localize.Text{"Auto (%s)", "Auto (%s)", "Auto (%s)", "Autom. (%s)"}
	textGameLanguage            = localize.Text{"Langue du &jeu", "&Game language", "&Idioma del juego", "Spiel&sprache"}
	textInterfaceLanguage       = localize.Text{"Interface", "Interface", "Interfaz", "Oberfläche"}
	textDestination             = localize.Text{"&Dossier de destination", "&Destination folder", "Carpeta de &destino", "&Zielordner"}
	textDiskEstimate            = localize.Text{"≈ %d Go sur disque", "≈ %d GB on disk", "≈ %d GB en disco", "≈ %d GB auf Datenträger"}
	textDiskReference           = localize.Text{"≈ %d Go · autre build", "≈ %d GB · other build", "≈ %d GB · otra versión", "≈ %d GB · anderer Build"}
	textDiskUnknown             = localize.Text{"Taille inconnue", "Size unknown", "Tamaño desconocido", "Größe unbekannt"}
	textBrowse                  = localize.Text{"Parcourir…", "Browse…", "Examinar…", "Auswählen…"}
	textReuse                   = localize.Text{"&Réutiliser une installation existante", "&Reuse an existing installation", "&Reutilizar una instalación existente", "Vorhandene Installation &wiederverwenden"}
	textSource                  = localize.Text{"Dossier &source · lecture seule", "&Source folder · read-only", "Carpeta de &origen · solo lectura", "&Quellordner · schreibgeschützt"}
	textInstall                 = localize.Text{"&Installer", "&Install", "I&nstalar", "&Installieren"}
	textCancel                  = localize.Text{"&Annuler", "&Cancel", "&Cancelar", "&Abbrechen"}
	textResult                  = localize.Text{"Dossier à sélectionner", "Folder to select", "Carpeta que debes elegir", "Ordner zur Auswahl"}
	textSelectFolder            = localize.Text{"Dossier à sélectionner : %s", "Folder to select: %s", "Carpeta que debes elegir: %s", "Ordner zur Auswahl: %s"}
	textShowJournal             = localize.Text{"Afficher le &journal", "Show &log", "Mostrar el re&gistro", "&Protokoll anzeigen"}
	textHideJournal             = localize.Text{"Masquer le &journal", "Hide &log", "Ocultar el re&gistro", "&Protokoll ausblenden"}
	textCopy                    = localize.Text{"&Copier le journal", "Cop&y log", "Cop&iar el registro", "Protokoll &kopieren"}
	textPrompt                  = localize.Text{"Choisis le dossier où installer cette version.", "Choose a folder for this build.", "Elige dónde instalar esta versión.", "Wähle einen Ordner für diese Version."}
	textAnd                     = localize.Text{"et", "and", "y", "und"}
	textMissingKeys             = localize.Text{
		"Dans builds.json, renseigne %s, puis relance le lanceur.",
		"Fill in %s in builds.json, then restart the launcher.",
		"Completa %s en builds.json y reinicia el lanzador.",
		"Trage %s in builds.json ein und starte den Launcher neu.",
	}
	textChooseSource      = localize.Text{"Sélectionner le dossier source qui contient .build.info et Data", "Select the source folder containing .build.info and Data", "Selecciona la carpeta de origen que contiene .build.info y Data", "Quellordner mit .build.info und Data auswählen"}
	textChooseDestination = localize.Text{"Sélectionner le dossier parent de la destination", "Select the parent of the destination folder", "Selecciona la carpeta que contendrá el destino", "Übergeordneten Ordner des Zielordners auswählen"}
	textErrorStatus       = localize.Text{"Installation impossible. Consulte le journal.", "Installation failed. Check the log.", "No se pudo instalar. Consulta el registro.", "Installation fehlgeschlagen. Sieh ins Protokoll."}
	textError             = localize.Text{"Erreur : %v", "Error: %v", "Error: %v", "Fehler: %v"}
	textSourceMissing     = localize.Text{"Renseigne le dossier source ou décoche la réutilisation", "Select a source folder or turn off reuse", "Elige una carpeta de origen o desactiva la reutilización", "Wähle einen Quellordner oder deaktiviere die Wiederverwendung"}
	textPreparing         = localize.Text{"Préparation et lecture des métadonnées…", "Preparing and reading metadata…", "Preparando y leyendo los metadatos…", "Vorbereitung und Lesen der Metadaten…"}
	textCancelling        = localize.Text{"Annulation en cours…", "Cancelling…", "Cancelando…", "Abbruch läuft…"}
	textLooseProgress     = localize.Text{"Fichiers du jeu · %d / %d vérifiés ou téléchargés", "Game files · %d / %d verified or downloaded", "Archivos del juego · %d / %d verificados o descargados", "Spieldateien · %d / %d geprüft oder heruntergeladen"}
	textDataProgress      = localize.Text{"Données CASC · %d / %d vérifiées ou téléchargées", "CASC data · %d / %d verified or downloaded", "Datos CASC · %d / %d verificados o descargados", "CASC-Daten · %d / %d geprüft oder heruntergeladen"}
	textCancelled         = localize.Text{"Installation annulée. Relance avec les mêmes dossiers.", "Installation cancelled. Restart with the same folders.", "Instalación cancelada. Reintenta con las mismas carpetas.", "Installation abgebrochen. Starte erneut mit denselben Ordnern."}
	textCancelledLog      = localize.Text{"Installation annulée. Les fichiers vérifiés restent disponibles pour la reprise.", "Installation cancelled. Verified files are available when you resume.", "Instalación cancelada. Puedes reutilizar los archivos verificados al reanudar.", "Installation abgebrochen. Geprüfte Dateien stehen beim Fortsetzen bereit."}
	textFinished          = localize.Text{"Installation terminée.", "Installation complete.", "Instalación completada.", "Installation abgeschlossen."}
	textWorkingBadge      = localize.Text{"VROUM !", "VROOM!", "¡BRUM!", "BRUMM!"}
	textSuccessBadge      = localize.Text{"TADAM !", "TA-DA!", "¡TACHÁN!", "TADAA!"}
	textErrorBadge        = localize.Text{"OUPS !", "OOPS!", "¡UPS!", "HOPPLA!"}
	textStoppedBadge      = localize.Text{"STOP !", "STOP!", "¡ALTO!", "STOPP!"}
	textSaveLanguage      = localize.Text{"Impossible de mémoriser les langues : %v", "Could not save the language settings: %v", "No se pudo guardar la configuración de idiomas: %v", "Die Spracheinstellungen konnten nicht gespeichert werden: %v"}
	textRegisterClass     = localize.Text{"Création de la classe Win32 : %w", "Could not register the Win32 window class: %w", "No se pudo registrar la clase de ventana Win32: %w", "Win32-Fensterklasse konnte nicht registriert werden: %w"}
	textCreateWindow      = localize.Text{"Création de la fenêtre : %w", "Could not create the window: %w", "No se pudo crear la ventana: %w", "Fenster konnte nicht erstellt werden: %w"}
	textRefreshWindow     = localize.Text{"Actualisation de la fenêtre : %w", "Could not start the window refresh timer: %w", "No se pudo iniciar la actualización de la ventana: %w", "Timer zur Fensteraktualisierung konnte nicht gestartet werden: %w"}
	textCreateControl     = localize.Text{"Impossible de créer un contrôle de la fenêtre", "Could not create a window control", "No se pudo crear un control de la ventana", "Ein Fenstersteuerelement konnte nicht erstellt werden"}
	textInitLists         = localize.Text{"Impossible de remplir les listes", "Could not populate the lists", "No se pudieron rellenar las listas", "Listen konnten nicht ausgefüllt werden"}
	textReadWindow        = localize.Text{"Lecture des messages de la fenêtre : %w", "Could not read window messages: %w", "No se pudieron leer los mensajes de la ventana: %w", "Fenstermeldungen konnten nicht gelesen werden: %w"}
)

type preferences struct {
	Language   string `json:"interface_language"`
	GameLocale string `json:"game_locale,omitempty"`
}

func loadPreferences() (string, localize.Language, string) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", localize.French, ""
	}
	path := filepath.Join(config, "WoWDLauncher", "settings.json")
	var settings preferences
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	return path, localize.Parse(settings.Language), settings.GameLocale
}

func gameLanguageIndex(locale string) int {
	for i, language := range gameLanguages {
		if locale == language.locale {
			return i + 1
		}
	}
	return 0
}

func gameLocaleForIndex(index int) string {
	if index > 0 && index <= len(gameLanguages) {
		return gameLanguages[index-1].locale
	}
	return ""
}

func (ui *window) gameLocale() string {
	if locale := gameLocaleForIndex(send(ui.language, cbGetCurSel, 0, 0)); locale != "" {
		return locale
	}
	return gameLanguages[ui.lang].locale
}

func (ui *window) fillGameLanguages(selection int) bool {
	send(ui.language, cbResetContent, 0, 0)
	for index := 0; index <= len(gameLanguages); index++ {
		text := ui.comboCaption(idLanguage, index)
		if item, _, _ := sendMessage.Call(ui.language, cbAddString, 0, uintptr(unsafe.Pointer(utf16(text)))); int(item) < 0 {
			return false
		}
	}
	return send(ui.language, cbSetCurSel, uintptr(max(0, selection)), 0) >= 0
}

func (ui *window) applyLanguage(language localize.Language) {
	if ui.lang != language {
		previousLocale := ui.gameLocale()
		selection := send(ui.language, cbGetCurSel, 0, 0)
		ui.lang = language
		if !ui.fillGameLanguages(selection) {
			ui.showError(ui.lang.Error(textInitLists))
		}
		if ui.gameLocale() != previousLocale {
			ui.resetResult()
		}
	}
	ui.localizeEditions()
	for _, entry := range []struct {
		control uintptr
		text    localize.Text
	}{
		{ui.subtitle, textSubtitle}, {ui.help, textHelpButton}, {ui.buildLabel, textBuildLabel}, {ui.languageLabel, textGameLanguage},
		{ui.interfaceLabel, textInterfaceLanguage}, {ui.destinationLabel, textDestination},
		{ui.browseDest, textBrowse}, {ui.reuse, textReuse}, {ui.sourceLabel, textSource}, {ui.browseSource, textBrowse},
		{ui.installButton, textInstall}, {ui.cancelButton, textCancel}, {ui.resultLabel, textResult}, {ui.copy, textCopy},
	} {
		setText(entry.control, ui.lang.String(entry.text))
	}
	ui.updateJournalCaption()
	ui.refreshStatus()
	ui.updateNote()
}

func (ui *window) saveLanguages() {
	if ui.settingsPath == "" {
		return
	}
	data, err := json.Marshal(preferences{
		Language:   ui.lang.Code(),
		GameLocale: gameLocaleForIndex(send(ui.language, cbGetCurSel, 0, 0)),
	})
	if err == nil {
		err = casc.WriteFile(ui.settingsPath, append(data, '\n'), 0600)
	}
	if err != nil {
		ui.appendLog(ui.lang.Format(textSaveLanguage, err))
	}
}
