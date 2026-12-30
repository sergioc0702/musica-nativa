param([Parameter(Mandatory=$true)][string]$Version)
$ErrorActionPreference='Stop'
if($Version -notmatch '^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$'){throw 'Usa una version estable x.y.z'}
$root=Split-Path -Parent $PSScriptRoot
$path=Join-Path $root 'internal/contract/version.go'
$text=[IO.File]::ReadAllText($path)
$pattern='(appVersion\s*=\s*")[^"]+(")'
if(@([regex]::Matches($text,$pattern)).Count -ne 1){throw 'No se encontro una version unica'}
# MatchEvaluator avoids PowerShell interpolation of regex group names.
$updated=[regex]::Replace($text,$pattern,{param($m) $m.Groups[1].Value+$Version+$m.Groups[2].Value})
[IO.File]::WriteAllText($path,$updated,[Text.UTF8Encoding]::new($false))
Write-Output "internal/contract/version.go: $Version"
