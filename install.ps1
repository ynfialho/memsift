$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Set-StrictMode -Version Latest

$Repo = 'ynfialho/memsift'

function Stop-Memsift([string]$Mensagem) {
    throw "memsift: $Mensagem"
}

function Write-Info([string]$Mensagem) {
    Write-Host "memsift: $Mensagem"
}

function Get-Arquitetura {
    $arch = $env:PROCESSOR_ARCHITEW6432
    if (-not $arch) { $arch = $env:PROCESSOR_ARCHITECTURE }
    switch ($arch) {
        'AMD64' { return 'amd64' }
        'ARM64' { return 'arm64' }
        default { Stop-Memsift "unsupported architecture: $arch" }
    }
}

function Get-UltimaVersao {
    try {
        $release = Invoke-RestMethod -UseBasicParsing -Uri "https://api.github.com/repos/$Repo/releases/latest"
    } catch {
        Stop-Memsift "could not find the latest version; set MEMSIFT_VERSION ($($_.Exception.Message))"
    }
    if (-not $release.tag_name) { Stop-Memsift 'could not find the latest version; set MEMSIFT_VERSION' }
    return [string]$release.tag_name
}

function Test-NoPath([string]$Lista, [string]$Pasta) {
    if (-not $Lista) { return $false }
    $alvo = $Pasta.TrimEnd('\')
    foreach ($item in $Lista.Split(';')) {
        if ($item -and ($item.TrimEnd('\') -ieq $alvo)) { return $true }
    }
    return $false
}

[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$arch = Get-Arquitetura

$tag = $env:MEMSIFT_VERSION
if (-not $tag) { $tag = Get-UltimaVersao }
$versao = $tag -replace '^v', ''
$tag = "v$versao"

$base = $env:MEMSIFT_BASE_URL
if (-not $base) { $base = "https://github.com/$Repo/releases/download/$tag" }
$base = $base.TrimEnd('/')
$arquivo = "curador_${versao}_windows_${arch}.zip"

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("memsift-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    Write-Info "downloading $arquivo ($tag)"
    $zip = Join-Path $tmp $arquivo
    $somas = Join-Path $tmp 'checksums.txt'
    try {
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$arquivo" -OutFile $zip
        Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile $somas
    } catch {
        Stop-Memsift "download from ${base} failed: $($_.Exception.Message)"
    }

    $esperado = $null
    foreach ($linha in Get-Content -Path $somas) {
        $partes = $linha.Trim() -split '\s+'
        if ($partes.Count -ge 2 -and ($partes[1] -eq $arquivo -or $partes[1] -eq "*$arquivo")) {
            $esperado = $partes[0].ToLowerInvariant()
            break
        }
    }
    if (-not $esperado) { Stop-Memsift "$arquivo is not listed in checksums.txt; installation aborted" }

    $obtido = (Get-FileHash -Algorithm SHA256 -Path $zip).Hash.ToLowerInvariant()
    if ($esperado -ne $obtido) {
        Stop-Memsift "checksum mismatch for $arquivo (expected $esperado, got $obtido); installation aborted"
    }
    Write-Info 'checksum verified'

    $extraido = Join-Path $tmp 'extraido'
    Expand-Archive -Path $zip -DestinationPath $extraido -Force
    $exe = Join-Path $extraido 'curador.exe'
    if (-not (Test-Path $exe)) { Stop-Memsift "curador.exe not found in $arquivo" }

    $binDir = $env:MEMSIFT_BIN_DIR
    if (-not $binDir) { $binDir = Join-Path $env:LOCALAPPDATA 'memsift\bin' }
    $binDir = $binDir.TrimEnd('\', '/')
    New-Item -ItemType Directory -Path $binDir -Force | Out-Null
    $destino = Join-Path $binDir 'curador.exe'
    Copy-Item -Path $exe -Destination $destino -Force
    Write-Info "curador installed in $destino"

    $pathUsuario = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not (Test-NoPath $pathUsuario $binDir)) {
        if ($pathUsuario) { $novo = "$pathUsuario;$binDir" } else { $novo = $binDir }
        [Environment]::SetEnvironmentVariable('Path', $novo, 'User')
        Write-Info "$binDir added to the user PATH (applies to new terminals)"
    }
    if (-not (Test-NoPath $env:Path $binDir)) { $env:Path = "$env:Path;$binDir" }

    if (Get-Command claude -ErrorAction SilentlyContinue) {
        Write-Info 'installing the plugin in Claude Code'
        $ok = $true
        $lista = (& claude plugin marketplace list 2>$null) -join "`n"
        if ($lista -notmatch 'memsift') {
            & claude plugin marketplace add $Repo
            if ($LASTEXITCODE -ne 0) { $ok = $false }
        }
        if ($ok) {
            & claude plugin marketplace update memsift *> $null
            & claude plugin install memsift@memsift --scope user -y
            if ($LASTEXITCODE -ne 0) { $ok = $false }
        }
        if (-not $ok) {
            Write-Info 'warning: could not install the plugin; run manually:'
            Write-Host "    claude plugin marketplace add $Repo"
            Write-Host '    claude plugin install memsift@memsift --scope user -y'
        }
    } else {
        Write-Info 'Claude Code not found; after installing it, run:'
        Write-Host "    claude plugin marketplace add $Repo"
        Write-Host '    claude plugin install memsift@memsift --scope user -y'
    }

    & $destino versao
    Write-Host 'In your next Claude Code session, run /memsift:curate'
} finally {
    Remove-Item -Recurse -Force -Path $tmp -ErrorAction SilentlyContinue
}
