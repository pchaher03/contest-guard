# User Guide: contest-guard (For Professors & Proctors)

Run all commands in a **PowerShell** or **Command Prompt** window opened with **Run as Administrator**.

## 1. Lock a Machine for a Contest

### Option A: Strict Mode (Recommended for ICPC / Codeforces)

Blocks all outbound internet traffic except allowed domains/IPs and DNS until the end time:

```powershell
contest-guard lock --mode strict --allow "codeforces.com,cdn.codeforces.com" --until 14:00
```

### Option B: Blocklist Mode

Keeps general internet access open while blocking listed domains via the `hosts` file and firewall rules for a set duration:

```powershell
contest-guard lock --mode blocklist --block "chatgpt.com,claude.ai,gemini.google.com,stackoverflow.com" --duration 3h
```

### Option C: Use a Saved Profile (`profiles.json`)

```powershell
contest-guard lock --profile codeforces --until 18:30
```

## 2. Check Lock Status During the Contest

Proctors can check whether a machine is locked, see the active mode, and view the scheduled unlock time:

```powershell
contest-guard status
```

## 3. Unlock Early or Rely on Auto-Unlock

- **Automatic unlock:** A Windows Scheduled Task (`contest-guard-auto-unlock`) runs automatically at the scheduled `--until` or `--duration` time, even if the terminal closes or the PC reboots.
- **Manual early unlock:** End the lock immediately and restore the original `hosts` file, firewall policy, and DNS cache:

  ```powershell
  contest-guard unlock
  ```

## Important Lab Notes

- Test on one lab machine before locking a full room.
- Browser DNS-over-HTTPS (DoH), VPNs, or external proxies can bypass `hosts` entries. Disable DoH in lab browser policies when using blocklist mode.