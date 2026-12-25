param([switch]$SkipTests,[switch]$MemoryProbe,[string]$Output = "bin/musica-nativa-gio.exe")
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
Push-Location $root
$resource=Join-Path $root 'native_gio_windows_amd64.syso'
if(Test-Path -LiteralPath $resource){Pop-Location;throw "Un recurso de compilacion ya existe: $resource"}
try {
    $env:GOOS='windows'
    $env:GOARCH='amd64'
    $env:CGO_ENABLED='1'
    $tags = if ($MemoryProbe) { 'gio,gio_memprobe' } else { 'gio' }
    if(!$SkipTests){
        go test -tags $tags ./...
        if($LASTEXITCODE -ne 0){throw 'Fallaron las pruebas nativas'}
        go vet -tags $tags ./...
        if($LASTEXITCODE -ne 0){throw 'Fallo go vet'}
    }
    $deps = go list -tags $tags -deps .
    if($LASTEXITCODE -ne 0){throw 'No se pudo verificar el grafo de dependencias'}
    if($deps -match '^github\.com/wailsapp/wails'){throw 'Gio no debe depender de Wails'}
    go run ./cmd/resourcegen -arch amd64 -icon build/windows/icon.ico -info build/windows/info.json -version internal/core/version.go -out $resource
    if($LASTEXITCODE -ne 0){throw 'No se pudieron generar los recursos de Windows'}
    if([IO.Path]::IsPathRooted($Output)){ $outputPath = [IO.Path]::GetFullPath($Output) }
    else { $outputPath = [IO.Path]::GetFullPath((Join-Path (Get-Location) $Output)) }
    New-Item -ItemType Directory -Path (Split-Path -Parent $outputPath) -Force | Out-Null
    go build -tags $tags -trimpath -ldflags '-s -w -H windowsgui' -o $outputPath .
    if($LASTEXITCODE -ne 0){throw 'No se pudo compilar Gio'}
    Get-FileHash -LiteralPath $outputPath -Algorithm SHA256
} finally {
    if(Test-Path -LiteralPath $resource){Remove-Item -LiteralPath $resource}
    Pop-Location
}
