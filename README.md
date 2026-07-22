# TempCleaner

A minimal Windows command-line utility written in Go that clears the current user's temporary directory.

No installer, no service, no GUI. A single self-contained `.exe`.

## Why

Clearing a temp folder is not a hard problem. The code is short, and doing it by hand
takes a minute at most. That is precisely why it is worth automating: it is a small,
repetitive chore that is easy to postpone and even easier to forget, while the folder
quietly grows in the background.

Handing it to a scheduler removes it from your attention entirely. You get the disk
space back without thinking about it, and you never spend time on a task that a
machine can do on its own. Small savings, but they cost nothing once set up.

## Design

Cleanup and scheduling are deliberately kept separate. Running the executable does exactly one thing: clean up and exit. It does not stay resident, and it does not install anything unless you explicitly ask it to.

Autostart is therefore offered as an optional command rather than being wired in at build time. Registering the `Run` key is just one convenient way to trigger the tool. You are free to invoke it however you like. From the Task Scheduler, a logon script, a shortcut, a batch file, or another program. Nothing about the cleanup logic depends on how it was started.

## Requirements

- Windows
- Go 1.16 or newer (for building)

## Build

```bash
go build
```

## Usage

```
tempcleaner.exe              Clean the temp directory and exit
tempcleaner.exe autostart    Register for automatic start at login
tempcleaner.exe remove       Unregister from automatic start
```

Running the executable without arguments performs the cleanup immediately.

## How it works

The temp directory is resolved via `os.TempDir()`, which reads the `%TMP%` / `%TEMP%` environment variables. Its entries are enumerated and removed one by one.

Autostart is handled through the registry package from `golang.org/x/sys/windows/registry`. A single string value named `TempCleaner`, containing the path to the executable, is written to the per-user `Run` key. Because this lives under `HKEY_CURRENT_USER`, no elevation is needed.

## Notes

- **Windows only.** The registry package has no counterpart on other platforms.
- **Autostart runs at login**, not on a schedule. It is entirely optional. For a fixed daily run, skip it and use the Windows Task Scheduler instead:

  ```cmd
  schtasks /create /tn "TempCleaner" /tr "C:\path\to\tempcleaner.exe" /sc daily /st 03:00
  ```

- **The registry entry stores the path** of the executable at registration time. Moving the `.exe` afterwards breaks the entry. Re-run `autostart` from the new location.

## License

MIT
