package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// VMConfig holds all settings needed to launch a QEMU virtual machine.
type VMConfig struct {
	Name        string
	Arch        string // "x86_64" or "i386"
	CPU         string // e.g. "host", "pentium3"
	SMP         int
	RAMMB       int
	DiskPath    string
	ISOPath     string
	BootOrder   string // "c" (disk) or "d" (CD-ROM)
	ShareDir    string
	AudioDevice string // "intel-hda" or "AC97"
	NetDevice   string // "e1000" or "ne2k_pci"
	PatchSMB1   bool
	Resolution  string // e.g. "1280x1024", "1920x1080"
	EnableSPICE bool
}

// PresetWin7 returns a default configuration matching win7.sh.
func PresetWin7() VMConfig {
	return VMConfig{
		Name:        "Windows 7",
		Arch:        "x86_64",
		CPU:         "host",
		SMP:         2,
		RAMMB:       2048,
		BootOrder:   "c",
		AudioDevice: "intel-hda",
		NetDevice:   "e1000",
		PatchSMB1:   false,
		Resolution:  "1280x1024",
	}
}

// PresetWinXP returns a default configuration matching winxp.sh.
func PresetWinXP() VMConfig {
	return VMConfig{
		Name:        "Windows XP",
		Arch:        "i386",
		CPU:         "pentium3",
		SMP:         1,
		RAMMB:       1024,
		BootOrder:   "c",
		AudioDevice: "AC97",
		NetDevice:   "ne2k_pci",
		PatchSMB1:   true,
		Resolution:  "1280x1024",
	}
}

// PresetWin10 returns a default configuration for Windows 10.
func PresetWin10() VMConfig {
	return VMConfig{
		Name:        "Windows 10",
		Arch:        "x86_64",
		CPU:         "host",
		SMP:         2,
		RAMMB:       4096,
		BootOrder:   "c",
		AudioDevice: "intel-hda",
		NetDevice:   "e1000",
		PatchSMB1:   false,
		Resolution:  "1920x1080",
	}
}

// PresetWin11 returns a default configuration for Windows 11.
func PresetWin11() VMConfig {
	return VMConfig{
		Name:        "Windows 11",
		Arch:        "x86_64",
		CPU:         "host",
		SMP:         4,
		RAMMB:       4096,
		BootOrder:   "c",
		AudioDevice: "intel-hda",
		NetDevice:   "e1000",
		PatchSMB1:   false,
		Resolution:  "1920x1080",
	}
}

func vmsFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "qemu-gui", "vms.json"), nil
}

// LoadVMs loads saved VM configurations from ~/.config/qemu-gui/vms.json.
func LoadVMs() ([]VMConfig, error) {
	p, err := vmsFilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var vms []VMConfig
	if err := json.Unmarshal(data, &vms); err != nil {
		return nil, err
	}
	return vms, nil
}

// SaveVMs persists VM configurations to ~/.config/qemu-gui/vms.json.
func SaveVMs(vms []VMConfig) error {
	p, err := vmsFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(vms, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func findQemuImg() string {
	if _, err := os.Stat("/usr/bin/qemu-img"); err == nil {
		return "/usr/bin/qemu-img"
	}
	if p, err := exec.LookPath("qemu-img"); err == nil {
		return p
	}
	return "qemu-img"
}

// CreateDisk creates a new qcow2 virtual disk of sizeGB gigabytes.
func CreateDisk(path string, sizeGB int) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("chemin du disque manquant")
	}
	if sizeGB <= 0 {
		return "", fmt.Errorf("la taille du disque doit être supérieure à 0 Go")
	}
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("le fichier existe déjà : %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("impossible de créer le dossier parent : %w", err)
	}

	cmd := exec.Command(findQemuImg(), "create", "-f", "qcow2", path, fmt.Sprintf("%dG", sizeGB))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("qemu-img create a échoué : %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// DiskInfo returns the output of qemu-img info for the given disk path.
func DiskInfo(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("aucun disque dur sélectionné")
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("disque introuvable : %s", path)
	}
	cmd := exec.Command(findQemuImg(), "info", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("qemu-img info a échoué : %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// ResizeDisk expands an existing virtual disk by addGB gigabytes.
func ResizeDisk(path string, addGB int) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("aucun disque dur sélectionné")
	}
	if addGB <= 0 {
		return "", fmt.Errorf("la taille à ajouter doit être supérieure à 0 Go")
	}
	cmd := exec.Command(findQemuImg(), "resize", path, fmt.Sprintf("+%dG", addGB))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("qemu-img resize a échoué : %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// LaunchVM validates the configuration, starts QEMU, and streams output to onLog.
func LaunchVM(ctx context.Context, cfg VMConfig, onLog func(string)) (*exec.Cmd, error) {
	if strings.TrimSpace(cfg.DiskPath) == "" {
		return nil, fmt.Errorf("aucun disque dur sélectionné")
	}
	if _, err := os.Stat(cfg.DiskPath); err != nil {
		return nil, fmt.Errorf("disque introuvable : %s", cfg.DiskPath)
	}
	if cfg.RAMMB < 128 {
		return nil, fmt.Errorf("RAM invalide (%d Mo), minimum 128 Mo", cfg.RAMMB)
	}
	if cfg.SMP < 1 {
		cfg.SMP = 1
	}
	if cfg.ISOPath != "" {
		if _, err := os.Stat(cfg.ISOPath); err != nil {
			return nil, fmt.Errorf("ISO introuvable : %s", cfg.ISOPath)
		}
	}

	netdev := "user,id=n0"
	if cfg.ShareDir != "" {
		if _, err := os.Stat("/usr/sbin/smbd"); err != nil {
			return nil, fmt.Errorf("Samba (/usr/sbin/smbd) est requis pour le dossier partagé")
		}
		absShare, err := filepath.Abs(cfg.ShareDir)
		if err != nil {
			return nil, fmt.Errorf("chemin du dossier partagé invalide : %w", err)
		}
		info, err := os.Stat(absShare)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("dossier partagé introuvable : %s", absShare)
		}
		if strings.Contains(absShare, ",") {
			return nil, fmt.Errorf("le chemin du dossier partagé ne peut pas contenir de virgule : %s", absShare)
		}
		netdev = "user,id=n0,smb=" + absShare
	}

	qemuBin := "qemu-system-x86_64"
	if cfg.Arch == "i386" {
		qemuBin = "qemu-system-i386"
	}

	xres, yres := "1280", "1024"
	if parts := strings.Split(cfg.Resolution, "x"); len(parts) == 2 {
		xres, yres = parts[0], parts[1]
	}

	args := []string{
		"-name", cfg.Name,
		"-machine", "pc",
		"-cpu", cfg.CPU,
		"-smp", strconv.Itoa(cfg.SMP),
		"-m", strconv.Itoa(cfg.RAMMB),
		"-accel", "kvm",
		"-drive", fmt.Sprintf("file=%s,format=qcow2,if=ide", cfg.DiskPath),
		"-vga", "none",
		"-device", fmt.Sprintf("VGA,vgamem_mb=64,edid=on,xres=%s,yres=%s", xres, yres),
		"-usb", "-device", "usb-tablet",
	}

	if cfg.EnableSPICE {
		args = append(args,
			"-spice", "port=5930,addr=127.0.0.1,disable-ticketing=on",
			"-device", "virtio-serial-pci",
			"-chardev", "spicevmc,id=vdagent,name=vdagent",
			"-device", "virtserialport,chardev=vdagent,name=com.redhat.spice.0",
		)
	}

	switch cfg.AudioDevice {
	case "AC97":
		args = append(args, "-device", "AC97")
	default:
		args = append(args, "-device", "intel-hda", "-device", "hda-duplex")
	}

	netDevModel := cfg.NetDevice
	if netDevModel == "" {
		netDevModel = "e1000"
	}
	args = append(args,
		"-netdev", netdev,
		"-device", netDevModel+",netdev=n0",
		"-rtc", "base=localtime",
	)

	if cfg.ISOPath != "" {
		args = append(args, "-cdrom", cfg.ISOPath)
	}
	bootOrder := cfg.BootOrder
	if bootOrder == "" {
		bootOrder = "c"
	}
	args = append(args, "-boot", "order="+bootOrder)

	if cfg.ShareDir != "" && cfg.PatchSMB1 {
		before := listSMBDirs()
		go patchXPSMB1(ctx, before, onLog)
	}

	cmd := exec.CommandContext(ctx, qemuBin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("impossible de lancer %s : %w", qemuBin, err)
	}

	onLog(fmt.Sprintf("VM démarrée (%s, PID %d)", qemuBin, cmd.Process.Pid))
	if cfg.ShareDir != "" {
		onLog("Dossier partagé actif : \\\\10.0.2.4\\qemu")
	}

	go streamPipe(stdout, onLog)
	go streamPipe(stderr, onLog)

	return cmd, nil
}

func streamPipe(r io.Reader, onLog func(string)) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		onLog(scanner.Text())
	}
}

func listSMBDirs() map[string]struct{} {
	dirs, _ := filepath.Glob("/tmp/qemu-smb.*")
	sort.Strings(dirs)
	res := make(map[string]struct{}, len(dirs))
	for _, d := range dirs {
		res[d] = struct{}{}
	}
	return res
}

// patchXPSMB1 injects "server min protocol = NT1" into QEMU's temporary smb.conf for Windows XP.
func patchXPSMB1(ctx context.Context, before map[string]struct{}, onLog func(string)) {
	for i := 0; i < 100; i++ {
		select {
		case <-ctx.Done():
			return
		default:
		}
		dirs, _ := filepath.Glob("/tmp/qemu-smb.*")
		for _, dir := range dirs {
			if _, existed := before[dir]; existed {
				continue
			}
			conf := filepath.Join(dir, "smb.conf")
			data, err := os.ReadFile(conf)
			if err != nil {
				continue
			}
			content := string(data)
			if !strings.Contains(content, "[qemu]") {
				continue
			}
			if !strings.Contains(content, "server min protocol") {
				patched := strings.Replace(content, "[global]\n", "[global]\nserver min protocol = NT1\n", 1)
				if err := os.WriteFile(conf, []byte(patched), 0o644); err == nil {
					onLog("Patch SMB1 (NT1) appliqué pour Windows XP")
				}
			}
			if out, err := exec.Command("pgrep", "-f", "smbd .* -s "+conf).Output(); err == nil {
				for _, pid := range strings.Fields(string(out)) {
					_ = exec.Command("kill", "-HUP", pid).Run()
				}
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
