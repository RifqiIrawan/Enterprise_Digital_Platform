<#
.SYNOPSIS
    Mendaftarkan backup-postgres.ps1 sebagai tugas terjadwal harian Windows.

.DESCRIPTION
    Tugas berjalan sebagai pengguna saat ini, hanya ketika pengguna itu masuk
    (tanpa menyimpan password Windows). Password Postgres TIDAK ditulis di tugas:
    simpan di %APPDATA%\postgresql\pgpass.conf (host:port:db:user:password) yang
    dibaca psql/pg_dump sendiri. Tugas dijalankan ulang setelah dilewatkan
    (komputer mati pada jam jadwal), karena backup yang terlewat diam-diam adalah
    kegagalan yang tidak terlihat.

.PARAMETER At        Jam jalan harian. Default 02:00.
.PARAMETER OffsiteDir  Diteruskan ke backup-postgres.ps1.
.PARAMETER Unregister Hapus tugasnya.

.EXAMPLE
    ./register-backup-task.ps1 -OffsiteDir "E:\edp-backups"
#>
[CmdletBinding()]
param(
    [string]$At = "02:00",
    [string]$OffsiteDir = "",
    [string]$TaskName = "EDP Postgres Backup",
    [switch]$Unregister
)

$ErrorActionPreference = "Stop"

if ($Unregister) {
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false
    Write-Host "Tugas '$TaskName' dihapus."
    exit 0
}

$script = Join-Path $PSScriptRoot "backup-postgres.ps1"
$arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$script`""
if ($OffsiteDir -ne "") { $arguments += " -OffsiteDir `"$OffsiteDir`"" }

$action = New-ScheduledTaskAction -Execute "powershell.exe" -Argument $arguments
$trigger = New-ScheduledTaskTrigger -Daily -At $At
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -ExecutionTimeLimit (New-TimeSpan -Hours 2)
Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Write-Host "Tugas '$TaskName' terdaftar: setiap hari $At."
