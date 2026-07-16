<#
.SYNOPSIS
    Orquestra o teste de carga ponta a ponta com Bombardier (gerador de carga
    nativo em Go — sem overhead de runtime/GIL, latências mais fiéis):
      1. garante o Bombardier instalado (go install, se necessário)
      2. compila e sobe a API (porta 8080 por padrão)
      3. aguarda a API ficar pronta
      4. dispara a carga contra POST /v1/inferences
      5. imprime a distribuição de latência e valida o P95 contra o alvo (30ms)
      6. derruba a API ao final (mesmo em caso de erro)

.EXAMPLE
    .\run_load_test.ps1
    .\run_load_test.ps1 -Connections 50 -Rate 50 -Duration 1m -Port 9090
#>
[CmdletBinding()]
param(
    # Conexões concorrentes.
    [int]$Connections = 50,
    # Vazão alvo em requisições por segundo (NFR: 50 RPS).
    [int]$Rate = 50,
    # Duração do teste (formato do Bombardier: 30s, 1m, ...).
    [string]$Duration = "30s",
    # Porta em que a API escuta.
    [string]$Port = "8080"
)

$ErrorActionPreference = "Stop"

# --- Limite do NFR (docs/nfr.md) --------------------------------------------
$TargetP95Ms = 30.0

# --- Caminhos ---------------------------------------------------------------
$LoadDir = $PSScriptRoot
$RootDir = Split-Path $LoadDir -Parent
$SrcDir = Join-Path $RootDir "src"
$ServerExe = Join-Path $LoadDir "server.exe"
$PayloadFile = Join-Path $LoadDir "payload.json"

# --- Resolve o executável do Go (pode não estar no PATH) --------------------
function Resolve-Go {
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $fallback = "C:\Program Files\Go\bin\go.exe"
    if (Test-Path $fallback) { return $fallback }
    throw "Go não encontrado no PATH nem em '$fallback'."
}

# --- Resolve/instala o Bombardier -------------------------------------------
function Resolve-Bombardier {
    param([string]$GoExe)

    $cmd = Get-Command bombardier -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }

    # Diretório onde `go install` deposita binários (GOBIN ou GOPATH\bin).
    $gobin = (& $GoExe env GOBIN)
    if ([string]::IsNullOrWhiteSpace($gobin)) {
        $gobin = Join-Path (& $GoExe env GOPATH) "bin"
    }
    $exe = Join-Path $gobin "bombardier.exe"
    if (Test-Path $exe) { return $exe }

    Write-Host "==> Instalando Bombardier (go install)"
    & $GoExe install "github.com/codesenberg/bombardier@latest"
    if ($LASTEXITCODE -ne 0) { throw "Falha ao instalar o Bombardier." }
    if (-not (Test-Path $exe)) { throw "Bombardier não encontrado em '$exe' após a instalação." }
    return $exe
}

# --- Aguarda a API responder na porta ---------------------------------------
function Wait-ApiReady {
    param([string]$HostName = "127.0.0.1", [string]$TcpPort, [int]$TimeoutSec = 30)

    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $client = New-Object System.Net.Sockets.TcpClient
            $client.Connect($HostName, [int]$TcpPort)
            $client.Close()
            return $true
        }
        catch {
            Start-Sleep -Milliseconds 300
        }
    }
    return $false
}

# --- Extrai o P95 (em ms) da saída textual do Bombardier --------------------
# A distribuição de latência lista linhas como "  95%   4.56ms"; o valor pode
# vir em us, ms ou s. Devolve o P95 em milissegundos, ou $null se não achar.
function Get-P95Ms {
    param([string]$Output)

    $m = [regex]::Match($Output, "(?im)^\s*95(?:\.00)?%\s+([\d.]+)\s*(us|µs|ms|s)\b")
    if (-not $m.Success) { return $null }

    $value = [double]$m.Groups[1].Value
    switch ($m.Groups[2].Value.ToLower()) {
        "s" { return $value * 1000.0 }
        "ms" { return $value }
        default { return $value / 1000.0 } # us / µs
    }
}

$goExe = Resolve-Go
Write-Host "==> Go: $goExe"
$bombardier = Resolve-Bombardier -GoExe $goExe
Write-Host "==> Bombardier: $bombardier"

# --- Compila e sobe a API ---------------------------------------------------
Write-Host "==> Compilando a API"
& $goExe -C $SrcDir build -o $ServerExe ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "Falha ao compilar a API." }

$server = $null
$exitCode = 0
try {
    Write-Host "==> Subindo a API na porta $Port"
    $env:PORT = $Port
    $server = Start-Process -FilePath $ServerExe -PassThru -WindowStyle Hidden

    if (-not (Wait-ApiReady -TcpPort $Port)) {
        throw "A API não ficou pronta na porta $Port dentro do tempo limite."
    }
    Write-Host "==> API pronta (PID $($server.Id))"

    # --- Dispara a carga ----------------------------------------------------
    $url = "http://127.0.0.1:$Port/v1/inferences"
    Write-Host "==> Bombardier (c=$Connections, rate=$Rate rps, d=$Duration) -> $url"
    $output = & $bombardier `
        -c $Connections `
        "--rate=$Rate" `
        -d $Duration `
        -l `
        -p r `
        -m POST `
        -H "Content-Type: application/json" `
        -f $PayloadFile `
        $url 2>&1 | Out-String

    Write-Host $output

    # --- Valida o P95 contra o alvo do NFR ---------------------------------
    $p95 = Get-P95Ms -Output $output
    Write-Host "=== Resumo NFR ==="
    if ($null -eq $p95) {
        Write-Host "Não foi possível extrair o P95 da saída; verifique o relatório acima."
    }
    elseif ($p95 -lt $TargetP95Ms) {
        Write-Host ("OK: P95 = {0:N2} ms (alvo < {1:N0} ms)" -f $p95, $TargetP95Ms)
    }
    else {
        Write-Host ("FALHOU: P95 = {0:N2} ms (alvo < {1:N0} ms)" -f $p95, $TargetP95Ms)
        $exitCode = 1
    }
}
finally {
    if ($server -and -not $server.HasExited) {
        Write-Host "==> Encerrando a API (PID $($server.Id))"
        Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -ErrorAction SilentlyContinue $ServerExe
}

exit $exitCode
