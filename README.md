# Workmate Checkup Agent

Ein umfassender System-Inventar- und Support-Agent für **WorkmateOS**, der Hardware-Informationen sammelt, System-Diagnostik durchführt und detaillierte Support-Reports generiert.

## 📋 Übersicht

Der Workmate Checkup Agent ist ein Linux-basiertes Tool zur automatisierten Erfassung von System- und Diagnoseinformationen. Er wurde entwickelt, um Support-Teams bei der schnellen Problemanalyse zu unterstützen und alle relevanten Systeminformationen in einem lesbaren Report zu bündeln.

## ✨ Features

### Basis-Funktionen
- **System-Identifikation**: Hostname, Serial Number, Machine-ID
- **Hardware-Info**: CPU-Kerne, RAM-Auslastung, Disk-Informationen
- **Status-Monitoring**: Farbcodierte Badges für RAM und Disk (💚 OK, 💛 WARN, ❤️ CRIT)

### Report-Funktionen
- **Netzwerk-Diagnostik**: IP-Adressen (IPv4/IPv6), DNS-Server, Gateway, Ping-Tests
- **Service-Übersicht**: Alle systemd Services mit Status (active/inactive/failed/enabled)
- **Package-Management**: Installierte Pakete (unterstützt: pacman, apt, dnf, zypper)
- **Cronjob-Auflistung**: User- und System-Cron-Jobs
- **System-Logs**: Systemd Journal Logs der letzten 30 Minuten

### Ausgabeformate
- **Console-Display**: Schnelle Übersicht der wichtigsten Systemdaten
- **Report-File**: Detaillierter, lesbarer Text-Report für Support-Tickets

### .kit-Export (K.I.T.-Container)

```bash
./checkup.agent -report -kit -anlass vorher      # Text-Report + workmate-checkup_<zeit>.kit
kitfile verify ~/workmate-checkups/*.kit         # Prüfsummen + Schema checkup.v1
```

Die `.kit`-Datei enthält `manifest.json` (SHA-256 je Datei), `data.json` (`checkup`-Metadaten + vollständiger Report als JSON) und `README.md` (lesbarer Report). Schema: `kitfile/schemas/checkup.v1.json`. Gedacht für Vorher/Nachher-Nachweise im Einsatzbericht (`einsatz.kit`) und später für den Import ins WorkmateOS-Geräteinventar. Logs und Paketlisten nur mit `-logs`/`-packages` – können sensible Daten enthalten.

## 🚀 Installation

### Voraussetzungen
- **OS**: Linux (Arch, Ubuntu, Fedora, etc.)
- **Go**: Version 1.25.5 oder höher
- **Systemd**: Für Service- und Log-Funktionen

### Build from Source

```bash
# Repository klonen oder Sourcecode herunterladen
cd workmare_checkup

# Builden
go build

# Optional: In System-Pfad kopieren
sudo cp checkup.agent /usr/local/bin/
```

## 📖 Verwendung

### Basic Mode (Console-Display)

Zeigt die wichtigsten Systeminformationen direkt in der Console:

```bash
./checkup.agent
```

**Ausgabe:**
```
Workmate Checkup Agent
======================

Hostname: workstation-01
Serial: ABC123456
Machine-ID: 1110782163dd4798a6236e0e2a045578
OS: linux
Arch: amd64
CPU-Kerne: 8
RAM: 16384 MB total / 8192 MB frei (50% genutzt) 💚
Disks:
 - sda2 | [part] | size= 500G | Mountpoint= / | FS= ext4 | Used=67% 💚
```

### Report Mode

Erstellt einen detaillierten Report und speichert ihn als Datei:

#### Minimal-Report (System + Netzwerk + Logs)
```bash
./checkup.agent -report
```

#### Vollständiger Report mit allen Features
```bash
./checkup.agent -report -packages -services -cronjobs
```

#### Custom Output-Pfad
```bash
./checkup.agent -report -output /path/to/report.txt
```

#### Report mit spezifischen Features
```bash
# Nur Services und Netzwerk
./checkup.agent -report -services -packages=false

# Packages ohne Logs
./checkup.agent -report -packages -logs=false
```

## 🎛️ CLI-Flags

| Flag | Default | Beschreibung |
|------|---------|--------------|
| `-report` | `false` | Erstellt einen vollständigen Report |
| `-output` | `~/workmate-checkups` | Pfad für Report-Datei |
| `-logs` | `true` | Systemd Logs einbeziehen (letzte 30 Min) |
| `-packages` | `false` | Installierte Pakete einbeziehen |
| `-services` | `false` | Systemd Services einbeziehen |
| `-cronjobs` | `false` | Cron Jobs einbeziehen |
| `-network` | `true` | Netzwerk-Informationen einbeziehen |

## 📄 Report-Format

Ein generierter Report enthält folgende Sections:

```
================================================================================
WORKMATE SYSTEM CHECKUP REPORT
Erstellt am: 2026-01-13 14:30:00
================================================================================

### SYSTEMINFORMATIONEN ###
Hostname, Machine-ID, OS, Architektur, CPU, RAM, Festplatten

### NETZWERK ###
IP-Adressen (alle Interfaces)
DNS-Server
Default Gateway
Ping-Tests (8.8.8.8, 1.1.1.1, google.com)

### SYSTEMD SERVICES ###
Alle Services mit Status (active/inactive/failed) und enabled/disabled

### INSTALLIERTE PAKETE ###
Package Manager: pacman/apt/dnf/zypper
Vollständige Paketliste mit Versionen

### CRON JOBS ###
Benutzer-Jobs und System-Jobs mit Schedule und Command

### SYSTEMD LOGS ###
Letzte 30 Minuten mit Timestamp, Priority, Unit und Message
================================================================================
```

### Beispiel-Report-Pfad
```
~/workmate-checkups/workmate-checkup_2026-01-13_14-30-00.txt
```

## 🏗️ Architektur

### Package-Struktur

```
system/
├── identity/       # Device identification
├── ram/            # RAM monitoring
├── disk/           # Disk monitoring
├── network/        # Network diagnostics
├── services/       # Systemd services
├── packages/       # Package management
├── cronjobs/       # Cron job listing
├── logs/           # Systemd journal logs
└── report/         # Report generation
```

Jedes Package folgt dem Pattern:
- **[feature].go**: Public API
- **linux.go**: Linux-spezifische Implementierung
- **other.go**: Fallback für andere Plattformen

## 🔧 Unterstützte Package-Manager

| Package Manager | Command | Distros |
|----------------|---------|---------|
| **pacman** | `pacman -Q` | Arch Linux, Manjaro |
| **apt** | `dpkg-query` | Debian, Ubuntu |
| **dnf** | `rpm -qa` | Fedora, RHEL 8+ |
| **zypper** | `zypper packages` | openSUSE |

Der Agent erkennt automatisch den verfügbaren Package-Manager.

## 📊 Status-Schwellwerte

### RAM & Disk Auslastung

| Status | Auslastung | Badge |
|--------|-----------|-------|
| **OK** | 0-79% | 💚 |
| **WARN** | 80-89% | 💛 |
| **CRIT** | 90-100% | ❤️ |

## 🔐 Berechtigungen

### Ohne Root-Rechte verfügbar:
- System-Identifikation
- RAM-Informationen
- Disk-Informationen
- Netzwerk-Informationen
- User-Cronjobs
- Systemd-Logs (eingeschränkt)

### Root-Rechte empfohlen für:
- Vollständige Systemd-Logs
- System-Cronjobs (`/etc/cron.d/*`)
- Alle Service-Details

```bash
# Mit sudo für vollständige Informationen
sudo ./checkup.agent -report -services -cronjobs
```

## 🐛 Troubleshooting

### "systemctl command not found"
Der Agent benötigt systemd. Auf älteren Systemen mit SysV Init sind Service-Funktionen nicht verfügbar.

### "journalctl command not found"
Log-Funktionen erfordern systemd-journald. Logs werden übersprungen, wenn nicht verfügbar.

### Leere Package-Liste
Stelle sicher, dass ein unterstützter Package-Manager installiert ist:
```bash
which pacman dpkg-query rpm zypper
```

### Permission Denied bei /etc/cron.d/
Führe den Agent mit `sudo` aus, um System-Cronjobs zu lesen.

## 📈 Performance

- **Basic Mode**: < 1 Sekunde
- **Report ohne Packages**: 2-5 Sekunden
- **Report mit Packages**: 5-15 Sekunden (je nach Paketanzahl)
- **Report mit Logs**: Abhängig von Log-Volumen

**Tipp**: Bei großen Package-Listen (>2000 Pakete) kann die Generierung länger dauern.

## 🔮 Zukünftige Integration

Der Agent wurde als Datensammlungs-Schicht für das zukünftige **WorkmateOS Ticketsystem** entwickelt:

1. User führt `checkup.agent -report` aus
2. Report-Datei wird generiert
3. Report kann ans Ticketsystem übermittelt werden (API kommt)
4. Support-Team erhält alle relevanten System-Infos

## 📝 Entwicklung

### Eigene Features hinzufügen

1. Neues Package unter `system/[feature]/` erstellen
2. Pattern folgen: `[feature].go`, `linux.go`, `other.go`
3. In `system/report/report.go` integrieren
4. CLI-Flag in `main.go` hinzufügen

Siehe `IMPLEMENTATION_PLAN.md` für Details zur Architektur.

### Build-Tags

```go
//go:build linux
// +build linux
```

Ermöglicht platform-spezifische Implementierungen.

## 📜 Lizenz

Dieses Projekt ist Teil von **K.I.T. WorkmateOS**.

## 👥 Autor

Entwickelt für K.I.T. WorkmateOS Support-Infrastruktur.

---

**Version**: 1.0.0
**Build**: Go 1.25.5
**Platform**: Linux (primary), other platforms: limited support
