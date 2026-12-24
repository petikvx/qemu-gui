# QEMU Launcher

Application de bureau en **Go + Fyne** permettant de créer, configurer et lancer des machines virtuelles **QEMU/KVM** sous Linux sans passer par des scripts en ligne de commande.

---

## Fonctionnalités

- **Modèles préconfigurés** : `Windows XP`, `Windows 7`, `Windows 10`, `Windows 11`.
- **Sauvegarde de VMs** : enregistrement et rechargement complet de plusieurs machines virtuelles (`~/.config/qemu-gui/vms.json`).
- **Gestion des disques (`.qcow2`)** :
  - Création d'un nouveau disque virtuel (`qemu-img create`).
  - Consultation des informations (`qemu-img info`).
  - Agrandissement à la demande (`qemu-img resize +N Go`).
- **Configuration matérielle** :
  - Architecture (`x86_64` / `i386`).
  - Modèle de CPU (`host`, `pentium3`, `core2duo`, `qemu32`, `qemu64`, `Haswell`, `Skylake-Client`).
  - Nombre de cœurs (`1` à `runtime.NumCPU()`).
  - RAM (`512 Mo` à `8 Go`).
  - Résolution d'écran (`1024x768`, `1280x720`, `1280x1024`, `1600x900`, `1920x1080`) avec EDID activé.
- **Démarrage & médias** :
  - Attachement d'une image ISO et choix de l'ordre de démarrage (`Disque (c)` ou `CD-ROM (d)`).
- **Dossier partagé Samba** :
  - Partage d'un dossier hôte accessible depuis Windows via `\\10.0.2.4\qemu`.
  - **Patch SMB1 / NT1 automatique** pour Windows XP avec Samba 4.
- **Presse-papiers partagé SPICE** :
  - Option pour activer `-spice` (port `5930`) + canal `vdagent` (nécessite `spice-vdagent` / `spice-guest-tools` installé dans Windows).
- **Interface bilingue** : Français / English.
- **Journal en direct** : affichage des logs de lancement et de QEMU.

---

## Prérequis (Linux)

- **QEMU** : `qemu-system-x86_64`, `qemu-system-i386`, `qemu-img` (`/usr/bin/qemu-img`).
- **KVM** activé sur l'hôte.
- **Samba** (`smbd` dans `/usr/sbin/smbd`) si vous utilisez le dossier partagé :
  ```bash
  sudo apt install samba
  ```
- **Go** (pour compiler depuis les sources).

---

## Compilation et lancement

```bash
cd /home/petik/Downloads/WinXP/qemu-gui
go mod tidy
go build -o qemu-gui .
./qemu-gui
```

---

## Utilisation rapide

1. **Choisir un modèle** (`Windows XP`, `Windows 7`, `Windows 10` ou `Windows 11`) pour pré-remplir les paramètres.
2. **Créer ou sélectionner un disque** `.qcow2` via **Créer...** ou **Parcourir**.
3. *(Optionnel)* Attacher une **Image ISO** et choisir **CD-ROM (d)** pour installer Windows.
4. *(Optionnel)* Sélectionner un **Dossier partagé** (accessible ensuite dans l'Explorateur Windows à l'adresse `\\10.0.2.4\qemu`).
5. Cliquer sur **Sauvegarder** pour conserver cette VM dans la liste **VM enregistrée**.
6. Cliquer sur **Lancer la VM**.

---

© 2026 PetiK
