package main

type langMap map[string]string

var translations = map[string]langMap{
	"fr": {
		"lang_label":        "Langue",
		"saved_vm":          "VM enregistrée",
		"saved_placeholder": "Choisir une VM enregistrée...",
		"save":              "Sauvegarder",
		"delete":            "Supprimer",
		"preset":            "Modèle",
		"name":              "Nom",
		"arch":              "Architecture",
		"cpu":               "CPU",
		"smp":               "Cœurs (SMP)",
		"ram":               "RAM",
		"disk":              "Disque dur",
		"disk_ph":           "/chemin/vers/disque.qcow2",
		"browse":            "Parcourir",
		"create":            "Créer...",
		"info":              "Infos...",
		"resolution":        "Résolution",
		"iso":               "Image ISO",
		"iso_ph":            "(Optionnel) /chemin/vers/image.iso",
		"clear":             "Effacer",
		"boot":              "Démarrage",
		"boot_disk":         "Disque (c)",
		"boot_cd":           "CD-ROM (d)",
		"share":             "Dossier partagé",
		"share_ph":          "(Optionnel) /chemin/vers/dossier",
		"smb1":              "Patch SMB1 / NT1 (requis pour Windows XP)",
		"spice":             "Presse-papiers partagé SPICE (port 5930, nécessite spice-vdagent dans Windows)",
		"launch":            "Lancer la VM",
		"stop":              "Arrêter la VM",
		"log":               "Journal :",
	},
	"en": {
		"lang_label":        "Language",
		"saved_vm":          "Saved VM",
		"saved_placeholder": "Choose a saved VM...",
		"save":              "Save",
		"delete":            "Delete",
		"preset":            "Preset",
		"name":              "Name",
		"arch":              "Architecture",
		"cpu":               "CPU",
		"smp":               "Cores (SMP)",
		"ram":               "RAM",
		"disk":              "Hard Disk",
		"disk_ph":           "/path/to/disk.qcow2",
		"browse":            "Browse",
		"create":            "Create...",
		"info":              "Info...",
		"resolution":        "Resolution",
		"iso":               "ISO Image",
		"iso_ph":            "(Optional) /path/to/image.iso",
		"clear":             "Clear",
		"boot":              "Boot Order",
		"boot_disk":         "Disk (c)",
		"boot_cd":           "CD-ROM (d)",
		"share":             "Shared Folder",
		"share_ph":          "(Optional) /path/to/folder",
		"smb1":              "SMB1 / NT1 Patch (required for Windows XP)",
		"spice":             "SPICE Shared Clipboard (port 5930, requires spice-vdagent in Windows)",
		"launch":            "Launch VM",
		"stop":              "Stop VM",
		"log":               "Log:",
	},
}

func tr(lang, key string) string {
	if m, ok := translations[lang]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	return key
}
