# contest-guard

A lightweight Windows 10/11 CLI tool that locks down university lab computers for competitive programming contests (ICPC, Codeforces, VJudge) and automatically restores internet access when the timer expires.

Built as a practical, zero-OS-install alternative to custom contest Linux distributions for Windows-based computer labs.

---

## Features

- **Instant Network Isolation:** Configure Windows Defender Firewall and local DNS rules with a single command.
- **Automatic Scheduled Unlock:** Uses Windows Task Scheduler to revert all rules at an exact time, even if the terminal is closed or the PC reboots.
- **Strict (Allowlist) & Blocklist Modes:** Block everything except the contest judge, or selectively block AI chatbots (ChatGPT, Claude, Gemini, Copilot) and forums.
- **Safe Rollback:** Automatically backs up your `hosts` file and tags all firewall rules (`contest_guard_*`) for clean, guaranteed removal.
- **Single Executable:** No external runtimes or dependencies needed on lab machines.

---

## Documentation

- **[Installation Guide](docs/installation_guide.md):** Step-by-step lab PC setup: download the binary, add it to `PATH`, and run the pre-contest check.
- **[User Guide](docs/user_guide.md):** For professors and proctors: locking, checking status, and unlocking machines during a contest.

---

## Requirements

- **OS:** Windows 10 or Windows 11
- **Privileges:** Administrator (Run as Administrator)

---

## Installation

> For the full step-by-step lab setup, see the **[Installation Guide](docs/installation_guide.md)**.

### Option 1: Download Binary

Download the latest `contest-guard.exe` from the [Releases](https://github.com/pchaher03/contest-guard/releases) page and place it in a directory included in your system `PATH` (e.g., `C:\Tools`).

### Option 2: Build from Source

```bash
git clone https://github.com/pchaher03/contest-guard.git
cd contest-guard
go build -o contest-guard.exe ./cmd/contest-guard
```

---

## Usage

> **Note:** Open PowerShell or Command Prompt as Administrator. For proctor-oriented instructions and lab notes, see the **[User Guide](docs/user_guide.md)**.

### 1. Start a Contest Lock (Strict Mode, Recommended)

Blocks all internet access except `codeforces.com` until 14:00 today:

```powershell
contest-guard lock --mode strict --allow "codeforces.com,cdn.codeforces.com" --until 14:00
```

### 2. Start a Contest Lock (Blocklist Mode)

Blocks curated AI chatbots, forums, and messaging apps for 3 hours:

```powershell
contest-guard lock --mode blocklist --duration 3h
```

### 3. Check Current Status

Shows whether the lock is active, which rules are enforced, and the scheduled unlock time (useful for proctors walking around the lab):

```powershell
contest-guard status
```

### 4. Manually Unlock Early

Immediately removes all `contest-guard` firewall rules, restores the original `hosts` file, flushes DNS, and deletes the scheduled task:

```powershell
contest-guard unlock
```

---

## Configuration (`profiles.json`)

You can define custom presets for recurring training sessions:

```json
{
  "profiles": {
    "codeforces": {
      "mode": "strict",
      "allow_domains": [
        "codeforces.com",
        "espresso.codeforces.com",
        "codeforces.org"
      ]
    },
    "no-ai": {
      "mode": "blocklist",
      "block_domains": [
        "chatgpt.com",
        "openai.com",
        "claude.ai",
        "gemini.google.com",
        "copilot.microsoft.com",
        "perplexity.ai",
        "stackoverflow.com",
        "geeksforgeeks.org"
      ]
    }
  }
}
```

Run with a profile:

```powershell
contest-guard lock --profile codeforces --until 18:30
```

---

## How It Works Under the Hood

1. **Backup:** Copies `C:\Windows\System32\drivers\etc\hosts` to `%ProgramData%\contest-guard\hosts.bak`.
2. **DNS & Hosts Sinkhole:** Appends `0.0.0.0 <domain>` entries for blocked domains and runs `ipconfig /flushdns`.
3. **Firewall Enforcement:** Resolves target domains to IPv4/IPv6 addresses and creates tagged outbound rules in Windows Defender Firewall (`contest_guard_rule_*`).
4. **Persistence:** Registers a Windows Scheduled Task (`contest-guard-auto-unlock`) that runs `contest-guard unlock` at the specified time.

---

## Known Limitations

- Windows Firewall filters by IP address, not domain name. Sites behind CDNs may change IPs during a contest, so keep allowlists broad enough (e.g., include CDN hostnames).
- Browser DNS-over-HTTPS, VPNs, and proxies can bypass `hosts` file blocking. Disable DoH in lab browser policies.

## Disclaimer

This tool modifies system firewall rules and the Windows `hosts` file. Always test `contest-guard lock` and `contest-guard unlock` on a single lab machine before deploying across an entire computer lab.

## License

MIT License