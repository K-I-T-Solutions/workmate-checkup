# WorkmateOS Checkup Agent - Support Features Implementierungsplan

## Ziel
Erweiterung des Checkup-Agents zu einem vollwertigen Support-Tool mit Report-Generierung für das zukünftige Ticketsystem.

## Neue Features

- **Logs**: Systemd Journal der letzten 30 Minuten
- **Packages**: Alle installierten Pakete (Package-Manager Detection)
- **Services**: Alle systemd Services mit Status
- **Cronjobs**: User + System Cron Jobs
- **Network**: IP-Adressen, DNS, Ping-Tests
- **Report**: Lesbare Textdatei mit Timestamp zum Speichern

## Architektur-Ansatz

### Package-Struktur (folgt bestehendem Pattern)

```
system/
├── logs/           # Systemd journal logs
│   ├── logs.go     # Public API
│   ├── linux.go    # journalctl integration
│   └── other.go    # Fallback
├── packages/       # Package manager detection
│   ├── packages.go
│   ├── managers.go # Detection logic (apt, pacman, dnf, zypper)
│   ├── linux.go
│   └── other.go
├── services/       # Systemd services
│   ├── services.go
│   ├── status.go   # Service status types
│   ├── linux.go
│   └── other.go
├── cronjobs/       # Cron job listing
│   ├── cronjobs.go
│   ├── linux.go
│   └── other.go
├── network/        # Network diagnostics
│   ├── network.go
│   ├── linux.go    # ip, ping commands
│   └── other.go
└── report/         # Report generation (cross-cutting)
    ├── report.go   # Main report logic
    ├── format.go   # Text formatting
    └── writer.go   # File I/O
```

## Implementierungs-Details

### 1. system/logs/ - Systemd Logs

**Datenstruktur:**
```go
type Entry struct {
    Timestamp string
    Priority  string  // INFO, WARNING, ERROR, CRITICAL
    Unit      string
    Message   string
}

type Info struct {
    Entries []Entry
    Since   time.Time
    Count   int
}
```

**Linux Implementation:**
- `journalctl --output=json --since="30 minutes ago" --no-pager`
- JSON parsing (line-by-line)
- Zeitraum konfigurierbar

### 2. system/packages/ - Package Manager

**Datenstruktur:**
```go
type PackageInfo struct {
    Name    string
    Version string
}

type Info struct {
    Manager  string  // apt, pacman, dnf, zypper
    Packages []PackageInfo
    Count    int
}
```

**Detection Logic:**
- `exec.LookPath()` für Package-Manager erkennen
- Support für: apt (dpkg-query), pacman, dnf (rpm), zypper
- Graceful fallback bei unknown manager

### 3. system/services/ - Systemd Services

**Datenstruktur:**
```go
type ServiceInfo struct {
    Name    string
    Status  Status  // active, inactive, failed
    Enabled bool
}

type Info struct {
    Services []ServiceInfo
    Count    int
}
```

**Linux Implementation:**
- `systemctl list-units --type=service --all --no-pager --plain`
- Parsing der Tabellen-Ausgabe
- Enabled-Status separat abfragen

### 4. system/cronjobs/ - Cron Jobs

**Datenstruktur:**
```go
type CronJob struct {
    User     string
    Schedule string
    Command  string
}

type Info struct {
    UserJobs   []CronJob
    SystemJobs []CronJob
    Count      int
}
```

**Linux Implementation:**
- User: `crontab -l`
- System: `/etc/crontab`, `/etc/cron.d/*`
- Parsing von Cron-Syntax

### 5. system/network/ - Network Diagnostics

**Datenstruktur:**
```go
type IPInfo struct {
    Interface string
    Address   string
    Type      string  // IPv4/IPv6
}

type PingResult struct {
    Host    string
    Success bool
    Latency string
}

type Info struct {
    IPs       []IPInfo
    DNS       []DNSServer
    PingTests []PingResult
    Gateway   string
}
```

**Linux Implementation:**
- IPs: `ip -o addr show`
- DNS: `/etc/resolv.conf`
- Ping: `ping -c 1 -W 2` zu 8.8.8.8, 1.1.1.1, google.com
- Gateway: `ip route show default`

### 6. system/report/ - Report Generation

**Datenstruktur:**
```go
type Report struct {
    Timestamp  time.Time
    SystemInfo system.SystemInfo
    Logs       logs.Info
    Packages   packages.Info
    Services   services.Info
    CronJobs   cronjobs.Info
    Network    network.Info
}

type Options struct {
    IncludeLogs      bool
    IncludePackages  bool
    IncludeServices  bool
    IncludeCronJobs  bool
    IncludeNetwork   bool
    LogDuration      time.Duration
}
```

**Funktionen:**
- `Generate(opts Options) (Report, error)` - Sammelt alle Daten
- `FormatText() string` - Formatiert als lesbaren Text
- `SaveToFile(path string) error` - Speichert Report

**Text-Format:**
```
================================================================================
WORKMATE SYSTEM CHECKUP REPORT
Erstellt am: 2026-01-13 14:30:00
================================================================================

### SYSTEMINFORMATIONEN ###
Hostname:    workstation-01
Machine-ID:  abc123...
OS:          linux
...

### NETZWERK ###
IP-Adressen:
  - eth0: 192.168.1.100 (IPv4)

DNS-Server:
  - 8.8.8.8

Ping-Tests:
  ✓ 8.8.8.8: 12ms
  ✓ google.com: 15ms

### SYSTEMD SERVICES ###
Gesamt: 150 Services

  - ssh.service: active (enabled)
  - nginx.service: failed (enabled)
  ...

### INSTALLIERTE PAKETE ###
Package Manager: pacman
Gesamt: 1234 Pakete

  - linux (6.18.2-1)
  - systemd (256-1)
  ...

### CRON JOBS ###
Gesamt: 5 Jobs

Benutzer-Jobs:
  - [user] 0 * * * *: /home/user/backup.sh

System-Jobs:
  - [root] @daily: /usr/bin/cleanup.sh

### SYSTEMD LOGS (letzte 30 Minuten) ###
Einträge: 42 (seit 14:00:00)

[14:05:12] [WARNING] systemd: Service failed
[14:10:33] [INFO] nginx: Started
...

================================================================================
```

## Main.go Integration

### Command-Line Flags

```bash
# Basic display (existing behavior)
./checkup.agent

# Full report generation
./checkup.agent -report

# Mit allen Features
./checkup.agent -report -packages -services -cronjobs

# Custom output path
./checkup.agent -report -output /path/to/report.txt

# Minimal report (nur System + Network)
./checkup.agent -report -packages=false -services=false -cronjobs=false
```

### Flag-Definitionen

```go
var (
    generateReport = flag.Bool("report", false, "Erstelle einen vollständigen Report")
    outputPath     = flag.String("output", "", "Pfad für Report-Datei")
    includeLogs    = flag.Bool("logs", true, "Systemd Logs einbeziehen")
    includePackages = flag.Bool("packages", false, "Pakete einbeziehen")
    includeServices = flag.Bool("services", false, "Services einbeziehen")
    includeCronJobs = flag.Bool("cronjobs", false, "Cron Jobs einbeziehen")
    includeNetwork  = flag.Bool("network", true, "Netzwerk einbeziehen")
)
```

### Default Report Location

- `~/workmate-checkups/workmate-checkup_2026-01-13_14-30-00.txt`
- Automatisch Verzeichnis erstellen falls nicht vorhanden

## Implementierungs-Reihenfolge

### Phase 1: Einfache Features (Start)
1. ✅ `system/network/` - Keine Dependencies, schnell zu testen
2. Test-Integration mit main.go

### Phase 2: Mittlere Komplexität
3. `system/services/` - systemctl parsing
4. `system/cronjobs/` - File reading + parsing

### Phase 3: Komplexe Features
5. `system/logs/` - JSON parsing
6. `system/packages/` - Multi-Manager Support

### Phase 4: Report Engine
7. `system/report/` - Aggregation
8. Formatierung und File-Writing

### Phase 5: CLI + Polish
9. main.go Flags
10. Deutsche Fehlermeldungen
11. Edge Cases behandeln

## Kritische Files

1. **system/info.go** - SystemInfo struct erweitern
2. **main.go** - Flags + Report-Modus
3. **system/ram/linux.go** - Pattern für exec.Command
4. **system/disk/lsblk.go** - Pattern für JSON parsing

## Error Handling

- **Graceful Degradation**: Report wird erstellt auch wenn einzelne Sections fehlschlagen
- **Permission Issues**: Warnung wenn sudo benötigt wird
- **Missing Commands**: Fallback bei fehlenden Tools (journalctl, systemctl)
- **Platform Detection**: Check ob Linux, sonst error

## Trade-offs

### Vorteile
- Folgt bestehende Architektur exakt
- Modular und testbar
- Backward compatible
- Flexibel konfigurierbar

### Herausforderungen
- Package-Listen können sehr groß sein → Optional machen
- Performance: mehrere Sekunden → Parallelisierung möglich
- Permissions: Manche Infos brauchen root → Graceful degradation
- Localization: Command output kann lokalisiert sein → `LC_ALL=C` verwenden

## Next Steps nach Approval

1. Phase 1 starten mit network package
2. Schritt für Schritt implementieren
3. Nach jeder Phase testen
4. README.md mit Usage Examples aktualisieren
