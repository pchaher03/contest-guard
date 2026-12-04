# Installation Guide: contest-guard

## Requirements

- Windows 10 or Windows 11 on target lab machines.
- Local Administrator privileges (`Run as Administrator`) to configure Windows Defender Firewall, the `hosts` file, and Windows Task Scheduler.

## 1. Download Binary and Profiles

1. Open **PowerShell** or **Command Prompt** as Administrator on the lab PC.
2. Create `C:\Tools` and download `contest-guard.exe` and `profiles.example.json` from the release page:

   ```powershell
   New-Item -ItemType Directory -Path "C:\Tools" -Force | Out-Null
   curl.exe -L -o "C:\Tools\contest-guard.exe" "https://github.com/pchaher03/contest-guard/releases/download/v0.1.0/contest-guard.exe"
   curl.exe -L -o "C:\Tools\profiles.json" "https://github.com/pchaher03/contest-guard/releases/download/v0.1.0/profiles.example.json"
   ```

3. Verify the files exist in `C:\Tools`:

   ```powershell
   Get-ChildItem C:\Tools
   ```

## 2. Add `C:\Tools` to System PATH

Run this once per lab PC so `contest-guard` runs from any directory:

```powershell
$currentPath = [Environment]::GetEnvironmentVariable("Path", "Machine")
if ($currentPath -notlike "*C:\Tools*") {
    [Environment]::SetEnvironmentVariable("Path", "$currentPath;C:\Tools", "Machine")
}
$env:Path = [Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [Environment]::GetEnvironmentVariable("Path", "User")
```

Verify with:

```powershell
contest-guard --version
```

## 3. Pre-Contest Lab Check

Before locking a lab machine, confirm no prior lock or leftover state exists:

```powershell
contest-guard status
Get-ChildItem "$env:ProgramData\contest-guard" -ErrorAction SilentlyContinue
Get-NetFirewallRule -DisplayName "contest_guard_rule_*" -ErrorAction SilentlyContinue
Get-ScheduledTask -TaskName "contest-guard-auto-unlock*" -ErrorAction SilentlyContinue
```

`contest-guard status` should report an unlocked state with no leftover rules or tasks.