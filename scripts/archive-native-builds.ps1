[CmdletBinding(SupportsShouldProcess)]
param(
    [ValidatePattern('^musica-nativa-gio(?:-[A-Za-z0-9-]+)?\.exe$')]
    [string]$KeepFile='musica-nativa-gio.exe'
)
$ErrorActionPreference='Stop'
$root=(Resolve-Path -LiteralPath (Split-Path -Parent $PSScriptRoot)).Path
$binPath=Join-Path $root 'bin'
if(!(Test-Path -LiteralPath $binPath -PathType Container)){Write-Output 'Sin binarios locales.';return}
$bin=(Resolve-Path -LiteralPath $binPath).Path
if($bin -ne $binPath -or ((Get-Item -LiteralPath $bin).Attributes -band [IO.FileAttributes]::ReparsePoint)){throw 'bin no es un directorio ordinario del repositorio.'}
$running=@(Get-Process 'musica-nativa-gio*' -ErrorAction SilentlyContinue | ForEach-Object {$_.Path} | Where-Object {$_})
$files=@(Get-ChildItem -LiteralPath $bin -File | Where-Object {
    $_.Name -match '^musica-nativa-gio(?:-[A-Za-z0-9-]+)?\.exe$' -and $_.Name -ne $KeepFile -and $_.FullName -notin $running -and !($_.Attributes -band [IO.FileAttributes]::ReparsePoint)
})
if($files.Count -eq 0){Write-Output 'No hay candidatos antiguos para archivar.';return}
$archiveRoot=Join-Path $bin 'archive'
if(Test-Path -LiteralPath $archiveRoot){
    if((Get-Item -LiteralPath $archiveRoot).Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'archive no puede ser un enlace.'}
}
$archive=Join-Path $archiveRoot (Get-Date -Format 'yyyyMMdd-HHmmss-fff')
$prefix=$bin+[IO.Path]::DirectorySeparatorChar
if(!([IO.Path]::GetFullPath($archive)).StartsWith($prefix,[StringComparison]::OrdinalIgnoreCase)){throw 'Destino fuera de bin.'}
$records=@()
foreach($f in $files){
    $actual=(Resolve-Path -LiteralPath $f.FullName).Path
    if((Split-Path -Parent $actual) -ne $bin){throw "Candidato fuera de bin: $actual"}
    if($PSCmdlet.ShouldProcess($actual,"Archivar en $archive")){
        New-Item -ItemType Directory -Path $archive -Force | Out-Null
        $length=$f.Length
        $hash=(Get-FileHash -LiteralPath $actual -Algorithm SHA256).Hash
        $dest=Join-Path $archive $f.Name
        if(Test-Path -LiteralPath $dest){throw "El destino ya existe: $dest"}
        Move-Item -LiteralPath $actual -Destination $dest
        $records += [pscustomobject]@{Name=$f.Name;Bytes=$length;SHA256=$hash}
    }
}
if($records.Count){
    $records | Export-Csv -LiteralPath (Join-Path $archive 'manifest.csv') -Encoding UTF8 -NoTypeInformation
    [pscustomobject]@{Count=$records.Count;MiB=[math]::Round(($records|Measure-Object Bytes -Sum).Sum/1MB,2);Archive=$archive;Kept=$KeepFile}
}
