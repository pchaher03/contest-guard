# Project Vision: contest-guard

## 1. Problem Statement
University computer labs typically run standardized Windows 10/11 environments managed by institutional IT policies. Hosting local competitive programming contests (ICPC training, Codeforces rounds, internal hackathons) in these labs presents a major integrity challenge: students have unrestricted access to generative AI chatbots (ChatGPT, Claude, Gemini), Q&A forums (StackOverflow), and unauthorized communication channels.

Existing competitive programming OS or solutions require wiping machines, booting from drive, configuring dual-boot partitions, or deploying custom ISOs—processes that are poorly documented, hardware-dependent, and rarely approved by university IT administrators.

## 2. Solution Overview
**contest-guard** is a lightweight, single-binary Windows Command-Line Interface (CLI) tool designed for professors, lab administrators, and contest organizers. It transforms any standard Windows 10/11 lab machine into a locked-down competitive programming environment in seconds, and automatically restores normal network access once the contest ends.

## 3. Core Objectives
- **Zero OS Modification:** Operate natively on Windows 10 and Windows 11 without requiring Linux installations, virtual machines, or browser extensions.
- **Time-Bound Enforcement:** Lock down the network until a specific timestamp (`--until 17:30`) or duration (`--duration 5h`), automatically reverting all changes via Windows Task Scheduler so lab machines are never left broken for the next class.
- **Two Isolation Modes:**
  - **Strict Mode (Recommended / ICPC Standard):** Blocks all outbound internet traffic via Windows Defender Firewall and explicitly allowlists only the target Online Judge (e.g., Codeforces, VJudge, local BOCA/DOMjudge IP) and essential DNS services.
  - **Blocklist Mode:** Keeps general internet open while blocking known AI assistants, code-sharing platforms, and social messaging domains via `hosts` file injection, DNS flushing, and IP blocking.
- **Tamper Resistance & Auditability:** Requires Administrator privileges to modify or stop, disables DNS-over-HTTPS (DoH) bypasses where possible, and generates a local verification status screen so proctors can visually confirm a machine is locked.

## 4. Target Audience
- **Primary Users:** University professors, ICPC coaches, and lab administrators setting up machines prior to a contest.
- **Secondary Users:** Students participating in mock contests who want a self-imposed distraction-free practice environment.

## 5. Functional Requirements (FR)

### 5.1 Lock Management (`contest-guard lock`)
- **FR-01 (Strict Allowlist Mode):** When `--mode strict` is passed, the CLI must set the default Windows Defender Firewall outbound action to `Block` and create outbound allow rules (`contest_guard_rule_*`) solely for resolved IPv4/IPv6 addresses of allowed domains and DNS (UDP/TCP port 53).
- **FR-02 (Blocklist Mode):** When `--mode blocklist` is passed, the CLI must keep general outbound traffic open while blocking resolved IPv4/IPv6 addresses of specified domains in Windows Defender Firewall and mapping those domains to `0.0.0.0` in the Windows `hosts` file.
- **FR-03 (Time Specification):** The CLI must accept either an absolute 24-hour clock time (`--until HH:MM`) or a relative duration (`--duration 3h`) and validate that the unlock time is in the future.
- **FR-04 (Profile Loading):** When `--profile <name>` is passed, the CLI must parse `profiles.json` and apply the configured `mode`, `allow_domains`, or `block_domains` without requiring manual CLI flags.
- **FR-05 (DNS Cache Flush):** Immediately after modifying firewall rules or the `hosts` file, the CLI must execute `ipconfig /flushdns` so cached DNS resolutions do not bypass the lock.

### 5.2 Unlock & Rollback (`contest-guard unlock`)
- **FR-06 (Automated Scheduled Unlock):** Upon locking, the CLI must register a one-time Windows Scheduled Task (`contest-guard-auto-unlock`) running with `SYSTEM` or highest privileges to invoke `contest-guard unlock` at the exact target time.
- **FR-07 (Clean State Restoration):** Running `contest-guard unlock` (manually or via Task Scheduler) must remove all firewall rules prefixed with `contest_guard_`, restore `C:\Windows\System32\drivers\etc\hosts` from `%ProgramData%\contest-guard\hosts.bak`, restore the pre-contest default firewall outbound policy, flush the DNS cache, and delete the `contest-guard-auto-unlock` scheduled task.

### 5.3 Inspection & Auditing (`contest-guard status`)
- **FR-08 (Live Lock Status):** Running `contest-guard status` must display whether a lock is currently active, the active mode (`strict` or `blocklist`), the scheduled unlock timestamp, and a summary of active `contest_guard_*` rules.

## 6. Non-Functional Requirements (NFR)

### 6.1 Security & Integrity
- **NFR-01 (Privilege Enforcement):** All state-mutating commands (`lock`, `unlock`) must verify Administrator elevation at startup and exit cleanly with a descriptive error message if run in a standard user shell.
- **NFR-02 (Atomic Backups):** Before modifying the `hosts` file or firewall defaults, the CLI must verify that `%ProgramData%\contest-guard\hosts.bak` is safely written; if backup fails, the lock operation must abort without altering network state.
- **NFR-03 (Re-entrancy Protection):** Running `contest-guard lock` while a lock is already active must reject the command (unless a `--force` flag is explicitly provided) so the original `hosts.bak` is never overwritten by an already-modified `hosts` file.

### 6.2 Reliability & Portability
- **NFR-04 (Reboot Survival):** Because the unlock trigger relies on Windows Task Scheduler (`contest-guard-auto-unlock`), scheduled unlocks must survive terminal closure, user logoff, and system reboots.
- **NFR-05 (Zero External Dependencies):** The application must compile to a single standalone `.exe` binary targeting `windows/amd64` with no external runtime dependencies (.NET, Python, or Node.js).
- **NFR-06 (Execution Speed):** Full lock and unlock sequences (excluding external DNS lookup latency) must complete in under 3 seconds per machine so proctors can configure a 30-PC lab quickly.
- **NFR-07 (OS Compatibility):** Supported and tested on Windows 10 (1809+) and Windows 11.

## 7. Technical Architecture & Design Principles
- **Language Choice:** Go compiled into a single standalone `contest-guard.exe` binary.
- **Native Windows APIs / Tools:**
  - Windows Defender Firewall (`netsh advfirewall` / PowerShell `NetSecurity` cmdlets) for packet-level outbound filtering.
  - `C:\Windows\System32\drivers\etc\hosts` atomic backup and restoration for domain-level sinkholing.
  - Windows Task Scheduler (`schtasks.exe`) for persistent, reboot-safe auto-unlocking.
- **Idempotency & Safety:** Every lock operation backs up existing firewall states and the original `hosts` file. Running `unlock` (manually or via timer) guarantees a clean rollback to the exact pre-contest state.

## 8. Future Roadmap (Post-MVP)
- **LAN / Classroom Sync:** A lightweight `--server` / `--client` flag allowing the professor's machine to lock/unlock all lab PCs on the local subnet simultaneously.
- **DoH Policy Toggle:** Automated Group Policy / registry enforcement to temporarily disable browser DNS-over-HTTPS during contests.
- **USB Storage Lock:** Optional flag to temporarily disable external USB mass storage devices during high-stakes exams.