package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("com.petik.qemu-gui")
	w := a.NewWindow("QEMU Launcher")
	w.Resize(fyne.NewSize(760, 620))

	cfg := PresetWin7()
	currentLang := "fr"

	nameEntry := widget.NewEntry()
	nameEntry.SetText(cfg.Name)

	archSelect := widget.NewSelect([]string{"x86_64", "i386"}, nil)
	archSelect.SetSelected(cfg.Arch)

	cpuSelect := widget.NewSelect([]string{"host", "pentium3", "core2duo", "qemu32", "qemu64", "Haswell", "Skylake-Client"}, nil)
	cpuSelect.SetSelected(cfg.CPU)

	maxCores := runtime.NumCPU()
	if maxCores < 1 {
		maxCores = 1
	}
	smpOptions := make([]string, 0, maxCores)
	for i := 1; i <= maxCores; i++ {
		smpOptions = append(smpOptions, strconv.Itoa(i))
	}
	smpSelect := widget.NewSelect(smpOptions, nil)
	if cfg.SMP > maxCores {
		smpSelect.SetSelected(strconv.Itoa(maxCores))
	} else {
		smpSelect.SetSelected(strconv.Itoa(cfg.SMP))
	}

	ramOptions := []string{
		"512 Mo",
		"1 Go (1024 Mo)",
		"2 Go (2048 Mo)",
		"4 Go (4096 Mo)",
		"6 Go (6144 Mo)",
		"8 Go (8192 Mo)",
	}
	ramValues := map[string]int{
		"512 Mo":         512,
		"1 Go (1024 Mo)": 1024,
		"2 Go (2048 Mo)": 2048,
		"4 Go (4096 Mo)": 4096,
		"6 Go (6144 Mo)": 6144,
		"8 Go (8192 Mo)": 8192,
	}
	ramLabelFor := func(mb int) string {
		for label, v := range ramValues {
			if v == mb {
				return label
			}
		}
		return "2 Go (2048 Mo)"
	}

	ramSelect := widget.NewSelect(ramOptions, nil)
	ramSelect.SetSelected(ramLabelFor(cfg.RAMMB))

	diskEntry := widget.NewEntry()
	diskEntry.SetPlaceHolder("/chemin/vers/disque.qcow2")

	isoEntry := widget.NewEntry()
	isoEntry.SetPlaceHolder("(Optionnel) /chemin/vers/image.iso")

	shareEntry := widget.NewEntry()
	shareEntry.SetPlaceHolder("(Optionnel) /chemin/vers/dossier")

	bootSelect := widget.NewSelect([]string{"Disque (c)", "CD-ROM (d)"}, nil)
	bootSelect.SetSelected("Disque (c)")

	smb1Check := widget.NewCheck("Patch SMB1 / NT1 (requis pour Windows XP)", nil)
	smb1Check.SetChecked(cfg.PatchSMB1)

	resSelect := widget.NewSelect([]string{"1024x768", "1280x720", "1280x1024", "1600x900", "1920x1080"}, nil)
	if cfg.Resolution != "" {
		resSelect.SetSelected(cfg.Resolution)
	} else {
		resSelect.SetSelected("1280x1024")
	}

	spiceCheck := widget.NewCheck("Presse-papiers partagé SPICE (port 5930, nécessite spice-vdagent dans Windows)", nil)
	spiceCheck.SetChecked(cfg.EnableSPICE)

	logEntry := widget.NewMultiLineEntry()
	logEntry.Wrapping = fyne.TextWrapWord
	logEntry.SetMinRowsVisible(6)

	var logMu sync.Mutex
	appendLog := func(msg string) {
		fyne.Do(func() {
			logMu.Lock()
			defer logMu.Unlock()
			if logEntry.Text == "" {
				logEntry.SetText(msg)
			} else {
				logEntry.SetText(logEntry.Text + "\n" + msg)
			}
			logEntry.CursorRow = len(logEntry.Text)
		})
	}

	applyPreset := func(p VMConfig) {
		cfg = p
		nameEntry.SetText(p.Name)
		archSelect.SetSelected(p.Arch)
		cpuSelect.SetSelected(p.CPU)
		smpSelect.SetSelected(strconv.Itoa(p.SMP))
		ramSelect.SetSelected(ramLabelFor(p.RAMMB))
		smb1Check.SetChecked(p.PatchSMB1)
		if p.Resolution != "" {
			resSelect.SetSelected(p.Resolution)
		} else {
			resSelect.SetSelected("1280x1024")
		}
		spiceCheck.SetChecked(p.EnableSPICE)
	}

	applyFullConfig := func(p VMConfig) {
		applyPreset(p)
		diskEntry.SetText(p.DiskPath)
		isoEntry.SetText(p.ISOPath)
		shareEntry.SetText(p.ShareDir)
		if p.BootOrder == "d" {
			bootSelect.SetSelected("CD-ROM (d)")
		} else {
			bootSelect.SetSelected("Disque (c)")
		}
	}

	savedVMs, err := LoadVMs()
	if err != nil {
		appendLog("Erreur chargement VMs : " + err.Error())
	}

	var savedSelect *widget.Select
	refreshSavedSelect := func(selectedName string) {
		names := make([]string, 0, len(savedVMs))
		for _, v := range savedVMs {
			names = append(names, v.Name)
		}
		savedSelect.Options = names
		if selectedName != "" {
			savedSelect.SetSelected(selectedName)
		} else {
			savedSelect.ClearSelected()
		}
		savedSelect.Refresh()
	}

	savedSelect = widget.NewSelect(nil, func(name string) {
		for _, v := range savedVMs {
			if v.Name == name {
				applyFullConfig(v)
				return
			}
		}
	})
	savedSelect.PlaceHolder = "Choisir une VM enregistrée..."
	refreshSavedSelect("")

	currentConfigFromForm := func() (VMConfig, error) {
		smp, err := strconv.Atoi(smpSelect.Selected)
		if err != nil {
			return VMConfig{}, fmt.Errorf("SMP invalide : %s", smpSelect.Selected)
		}
		boot := "c"
		if bootSelect.Selected == "CD-ROM (d)" {
			boot = "d"
		}
		res := cfg
		res.Name = strings.TrimSpace(nameEntry.Text)
		res.Arch = archSelect.Selected
		res.CPU = cpuSelect.Selected
		res.SMP = smp
		res.RAMMB = ramValues[ramSelect.Selected]
		res.DiskPath = diskEntry.Text
		res.ISOPath = isoEntry.Text
		res.BootOrder = boot
		res.ShareDir = shareEntry.Text
		res.PatchSMB1 = smb1Check.Checked
		res.Resolution = resSelect.Selected
		res.EnableSPICE = spiceCheck.Checked
		return res, nil
	}

	saveVMBtn := widget.NewButton("Sauvegarder", func() {
		v, err := currentConfigFromForm()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if v.Name == "" {
			dialog.ShowError(fmt.Errorf("le nom de la VM ne peut pas être vide"), w)
			return
		}
		updated := false
		for i := range savedVMs {
			if savedVMs[i].Name == v.Name {
				savedVMs[i] = v
				updated = true
				break
			}
		}
		if !updated {
			savedVMs = append(savedVMs, v)
		}
		if err := SaveVMs(savedVMs); err != nil {
			dialog.ShowError(err, w)
			return
		}
		refreshSavedSelect(v.Name)
		appendLog("VM sauvegardée : " + v.Name)
	})

	deleteVMBtn := widget.NewButton("Supprimer", func() {
		sel := savedSelect.Selected
		if sel == "" {
			return
		}
		next := make([]VMConfig, 0, len(savedVMs))
		for _, v := range savedVMs {
			if v.Name != sel {
				next = append(next, v)
			}
		}
		savedVMs = next
		if err := SaveVMs(savedVMs); err != nil {
			dialog.ShowError(err, w)
			return
		}
		refreshSavedSelect("")
		appendLog("VM supprimée : " + sel)
	})

	presetSelect := widget.NewSelect([]string{"Windows XP", "Windows 7", "Windows 10", "Windows 11"}, func(s string) {
		switch s {
		case "Windows XP":
			applyPreset(PresetWinXP())
		case "Windows 10":
			applyPreset(PresetWin10())
		case "Windows 11":
			applyPreset(PresetWin11())
		default:
			applyPreset(PresetWin7())
		}
	})
	presetSelect.SetSelected("Windows 7")

	browseDiskBtn := widget.NewButton("Parcourir", func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil || r == nil {
				return
			}
			defer r.Close()
			diskEntry.SetText(r.URI().Path())
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".qcow2", ".img", ".raw"}))
		d.Show()
	})

	createDiskBtn := widget.NewButton("Créer...", func() {
		newPathEntry := widget.NewEntry()
		if diskEntry.Text != "" {
			newPathEntry.SetText(diskEntry.Text)
		} else {
			newPathEntry.SetText(filepath.Join(".", "vm.qcow2"))
		}
		sizeEntry := widget.NewEntry()
		sizeEntry.SetText("40")

		form := container.NewVBox(
			widget.NewLabel("Chemin du nouveau disque (.qcow2) :"),
			newPathEntry,
			widget.NewLabel("Taille (Go) :"),
			sizeEntry,
		)
		dialog.ShowCustomConfirm("Créer un disque virtuel", "Créer", "Annuler", form, func(ok bool) {
			if !ok {
				return
			}
			sizeGB, err := strconv.Atoi(sizeEntry.Text)
			if err != nil {
				dialog.ShowError(fmt.Errorf("taille invalide : %s", sizeEntry.Text), w)
				return
			}
			out, err := CreateDisk(newPathEntry.Text, sizeGB)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			diskEntry.SetText(newPathEntry.Text)
			appendLog("Disque créé : " + newPathEntry.Text + " (" + out + ")")
		}, w)
	})

	infoDiskBtn := widget.NewButton("Infos...", func() {
		info, err := DiskInfo(diskEntry.Text)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		addEntry := widget.NewEntry()
		addEntry.SetText("10")
		content := container.NewVBox(
			widget.NewLabel(info),
			widget.NewSeparator(),
			widget.NewLabel("Agrandir le disque de (+ Go) :"),
			addEntry,
		)
		dialog.ShowCustomConfirm("Informations du disque", "Agrandir", "Fermer", content, func(ok bool) {
			if !ok {
				return
			}
			addGB, err := strconv.Atoi(addEntry.Text)
			if err != nil {
				dialog.ShowError(fmt.Errorf("taille invalide : %s", addEntry.Text), w)
				return
			}
			out, err := ResizeDisk(diskEntry.Text, addGB)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			appendLog(fmt.Sprintf("Disque agrandi (+%d Go) : %s", addGB, out))
		}, w)
	})

	browseISOBtn := widget.NewButton("Parcourir", func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil || r == nil {
				return
			}
			defer r.Close()
			isoEntry.SetText(r.URI().Path())
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".iso"}))
		d.Show()
	})
	clearISOBtn := widget.NewButton("Effacer", func() {
		isoEntry.SetText("")
	})

	browseShareBtn := widget.NewButton("Parcourir", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			shareEntry.SetText(uri.Path())
		}, w)
	})
	clearShareBtn := widget.NewButton("Effacer", func() {
		shareEntry.SetText("")
	})

	var (
		runningMu  sync.Mutex
		runningCmd *exec.Cmd
		cancelVM   context.CancelFunc
	)

	var launchBtn *widget.Button
	var stopBtn *widget.Button

	setRunningState := func(running bool) {
		fyne.Do(func() {
			if running {
				launchBtn.Disable()
				stopBtn.Enable()
			} else {
				launchBtn.Enable()
				stopBtn.Disable()
			}
		})
	}

	launchBtn = widget.NewButton("Lancer la VM", func() {
		runCfg, err := currentConfigFromForm()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		ctx, cancel := context.WithCancel(context.Background())
		cmd, err := LaunchVM(ctx, runCfg, appendLog)
		if err != nil {
			cancel()
			dialog.ShowError(err, w)
			return
		}

		runningMu.Lock()
		runningCmd = cmd
		cancelVM = cancel
		runningMu.Unlock()
		setRunningState(true)

		go func() {
			err := cmd.Wait()
			cancel()
			runningMu.Lock()
			runningCmd = nil
			cancelVM = nil
			runningMu.Unlock()
			setRunningState(false)
			if err != nil {
				appendLog(fmt.Sprintf("VM arrêtée (%v)", err))
			} else {
				appendLog("VM arrêtée.")
			}
		}()
	})
	launchBtn.Importance = widget.HighImportance

	stopBtn = widget.NewButton("Arrêter la VM", func() {
		runningMu.Lock()
		cancel := cancelVM
		cmd := runningCmd
		runningMu.Unlock()
		if cancel != nil {
			cancel()
		}
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})
	stopBtn.Disable()

	logLabel := widget.NewLabel(tr(currentLang, "log"))

	var (
		form         *widget.Form
		langItem     *widget.FormItem
		savedItem    *widget.FormItem
		presetItem   *widget.FormItem
		nameItem     *widget.FormItem
		archItem     *widget.FormItem
		cpuItem      *widget.FormItem
		smpItem      *widget.FormItem
		ramItem      *widget.FormItem
		diskItem     *widget.FormItem
		resItem      *widget.FormItem
		isoItem      *widget.FormItem
		bootItem     *widget.FormItem
		shareItem    *widget.FormItem
	)

	applyLang := func(lang string) {
		currentLang = lang
		savedSelect.PlaceHolder = tr(lang, "saved_placeholder")
		savedSelect.Refresh()
		saveVMBtn.SetText(tr(lang, "save"))
		deleteVMBtn.SetText(tr(lang, "delete"))
		diskEntry.SetPlaceHolder(tr(lang, "disk_ph"))
		browseDiskBtn.SetText(tr(lang, "browse"))
		createDiskBtn.SetText(tr(lang, "create"))
		infoDiskBtn.SetText(tr(lang, "info"))
		isoEntry.SetPlaceHolder(tr(lang, "iso_ph"))
		browseISOBtn.SetText(tr(lang, "browse"))
		clearISOBtn.SetText(tr(lang, "clear"))
		shareEntry.SetPlaceHolder(tr(lang, "share_ph"))
		browseShareBtn.SetText(tr(lang, "browse"))
		clearShareBtn.SetText(tr(lang, "clear"))
		smb1Check.SetText(tr(lang, "smb1"))
		spiceCheck.SetText(tr(lang, "spice"))
		launchBtn.SetText(tr(lang, "launch"))
		stopBtn.SetText(tr(lang, "stop"))
		logLabel.SetText(tr(lang, "log"))

		if form != nil {
			langItem.Text = tr(lang, "lang_label")
			savedItem.Text = tr(lang, "saved_vm")
			presetItem.Text = tr(lang, "preset")
			nameItem.Text = tr(lang, "name")
			archItem.Text = tr(lang, "arch")
			cpuItem.Text = tr(lang, "cpu")
			smpItem.Text = tr(lang, "smp")
			ramItem.Text = tr(lang, "ram")
			diskItem.Text = tr(lang, "disk")
			resItem.Text = tr(lang, "resolution")
			isoItem.Text = tr(lang, "iso")
			bootItem.Text = tr(lang, "boot")
			shareItem.Text = tr(lang, "share")
			form.Refresh()
		}
	}

	langSelect := widget.NewSelect([]string{"Français", "English"}, func(s string) {
		if s == "English" {
			applyLang("en")
		} else {
			applyLang("fr")
		}
	})
	langSelect.SetSelected("Français")

	langItem = widget.NewFormItem(tr(currentLang, "lang_label"), langSelect)
	savedItem = widget.NewFormItem(tr(currentLang, "saved_vm"), container.NewBorder(nil, nil, nil, container.NewHBox(saveVMBtn, deleteVMBtn), savedSelect))
	presetItem = widget.NewFormItem(tr(currentLang, "preset"), presetSelect)
	nameItem = widget.NewFormItem(tr(currentLang, "name"), nameEntry)
	archItem = widget.NewFormItem(tr(currentLang, "arch"), archSelect)
	cpuItem = widget.NewFormItem(tr(currentLang, "cpu"), cpuSelect)
	smpItem = widget.NewFormItem(tr(currentLang, "smp"), smpSelect)
	ramItem = widget.NewFormItem(tr(currentLang, "ram"), ramSelect)
	diskItem = widget.NewFormItem(tr(currentLang, "disk"), container.NewBorder(nil, nil, nil, container.NewHBox(browseDiskBtn, createDiskBtn, infoDiskBtn), diskEntry))
	resItem = widget.NewFormItem(tr(currentLang, "resolution"), resSelect)
	isoItem = widget.NewFormItem(tr(currentLang, "iso"), container.NewBorder(nil, nil, nil, container.NewHBox(browseISOBtn, clearISOBtn), isoEntry))
	bootItem = widget.NewFormItem(tr(currentLang, "boot"), bootSelect)
	shareItem = widget.NewFormItem(tr(currentLang, "share"), container.NewBorder(nil, nil, nil, container.NewHBox(browseShareBtn, clearShareBtn), shareEntry))

	form = widget.NewForm(
		langItem,
		savedItem,
		presetItem,
		nameItem,
		archItem,
		cpuItem,
		smpItem,
		ramItem,
		diskItem,
		resItem,
		isoItem,
		bootItem,
		shareItem,
		widget.NewFormItem("", smb1Check),
		widget.NewFormItem("", spiceCheck),
	)

	footer := widget.NewLabel("© 2026 PetiK")
	footer.Alignment = fyne.TextAlignCenter

	actions := container.NewHBox(launchBtn, stopBtn)
	content := container.NewBorder(
		container.NewVBox(form, actions),
		footer, nil, nil,
		container.NewBorder(logLabel, nil, nil, nil, logEntry),
	)

	w.SetContent(container.NewPadded(content))
	w.ShowAndRun()
}
