@echo off
rem Zed Delve adapter override: runs Delve inside WSL instead of on Windows.
rem Why: Sophos Intercept X (HollowProcessGuard) kills native dlv.exe on this machine.
rem Zed calls this as: dlv-wsl.cmd dap --listen 127.0.0.1:<port> --headless
wsl.exe -d Ubuntu-24.04 --cd "%~dp0." -e bash ./dlv-wsl.sh %*
