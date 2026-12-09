# Merge kit/mcp-core.json plus core UI MCPs into host JSON and Codex TOML configs.
# Keeps an existing server's env block. Never prints secret values.
# Does not remove servers unless -Remove is passed.
param(
  [switch]$Remove
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$corePath = Join-Path $Root "kit\mcp-core.json"
$core = Get-Content $corePath -Raw | ConvertFrom-Json
$vault = if ($env:ORCHESTRA_VAULT) { $env:ORCHESTRA_VAULT } else { $env:ORCHESTRA_HOME }
if (-not $vault) { throw "Set ORCHESTRA_VAULT or ORCHESTRA_HOME to the private notes folder before syncing." }
$vaultId = "orchestra-" + "brain"

$uiDefaults = @{
  shadcn = @{ command = "npx"; args = @("shadcn@latest", "mcp") }
  "magic-ui" = @{ command = "npx"; args = @("-y", "@magicuidesign/mcp@latest") }
}

$files = @(
  (Join-Path $env:USERPROFILE ".cursor\mcp.json"),
  (Join-Path $env:USERPROFILE ".gemini\config\mcp_config.json"),
  (Join-Path $env:USERPROFILE ".claude\settings.json"),
  (Join-Path $env:USERPROFILE ".claude.json"),
  (Join-Path $env:LOCALAPPDATA "Claude-3p\claude_desktop_config.json")
)

$aliases = @{ stitch = @("stitch", "StitchMCP"); vault = @("vault", $vaultId) }

# Read existing local Stitch API key quietly (never echoed) so new hosts match working key without storing in repo.
$existingStitchKey = ""
foreach ($candidate in $files) {
  if (-not (Test-Path $candidate)) { continue }
  try {
    $cj = Get-Content $candidate -Raw | ConvertFrom-Json
    if ($cj.mcpServers.stitch.env.STITCH_API_KEY) {
      $existingStitchKey = [string]$cj.mcpServers.stitch.env.STITCH_API_KEY
      break
    }
  } catch {}
}

foreach ($file in $files) {
  if (-not (Test-Path $file)) { Write-Host "missing $file"; continue }
  $json = Get-Content $file -Raw | ConvertFrom-Json
  if (-not $json.mcpServers) {
    $json | Add-Member -NotePropertyName mcpServers -NotePropertyValue ([pscustomobject]@{})
  }
  $servers = $json.mcpServers
  foreach ($prop in $core.mcpServers.PSObject.Properties) {
    $id = $prop.Name
    $names = if ($aliases.ContainsKey($id)) { $aliases[$id] } else { @($id) }
    $existing = $names | Where-Object { $servers.PSObject.Properties.Name -contains $_ } | Select-Object -First 1
    if ($existing) {
      Write-Host "$file already has $existing"
      continue
    }
    $add = $prop.Value | ConvertTo-Json -Depth 8 | ConvertFrom-Json
    if ($id -eq "vault") {
      $add.args[$add.args.Count - 1] = $vault
      $id = $vaultId
    }
    if ($id -eq "stitch" -and $existingStitchKey -and $add.env) {
      $add.env.STITCH_API_KEY = $existingStitchKey
    }
    $servers | Add-Member -NotePropertyName $id -NotePropertyValue $add
    Write-Host "$file added $id"
  }
  foreach ($uiName in $uiDefaults.Keys) {
    if ($servers.PSObject.Properties.Name -contains $uiName) { continue }
    $servers | Add-Member -NotePropertyName $uiName -NotePropertyValue ($uiDefaults[$uiName] | ConvertTo-Json -Depth 6 | ConvertFrom-Json)
    Write-Host "$file added $uiName"
  }
  if ($Remove) {
    foreach ($id in @("shadcn", "magicuidesign-mcp", "github", "firebase-mcp-server")) {
      if ($servers.PSObject.Properties.Name -contains $id) {
        $servers.PSObject.Properties.Remove($id)
        Write-Host "$file removed $id"
      }
    }
  }
  $outJson = ($json | ConvertTo-Json -Depth 12) -replace "`r`n", "`n"
  [System.IO.File]::WriteAllText($file, $outJson + "`n", [System.Text.UTF8Encoding]::new($false))
}

# Sync Codex TOML (~/.codex/config.toml) non-destructively.
$codexToml = Join-Path $env:USERPROFILE ".codex\config.toml"
if (Test-Path $codexToml) {
  $tomlText = Get-Content $codexToml -Raw
  $appendBlocks = @()
  $codexServers = [ordered]@{}
  foreach ($prop in $core.mcpServers.PSObject.Properties) {
    $id = if ($prop.Name -eq "vault") { $vaultId } else { $prop.Name }
    $val = $prop.Value | ConvertTo-Json -Depth 8 | ConvertFrom-Json
    if ($prop.Name -eq "vault") { $val.args[$val.args.Count - 1] = $vault }
    $codexServers[$id] = $val
  }
  foreach ($uiName in @("shadcn", "magic-ui")) {
    $codexServers[$uiName] = ($uiDefaults[$uiName] | ConvertTo-Json -Depth 6 | ConvertFrom-Json)
  }
  foreach ($id in $codexServers.Keys) {
    $pattern = "(?m)^\s*\[mcp_servers\." + [regex]::Escape($id) + "\]\s*$"
    if ($tomlText -match $pattern) {
      Write-Host "$codexToml already has $id"
      continue
    }
    $srv = $codexServers[$id]
    $argsToml = ($srv.args | ForEach-Object { "'" + ($_ -replace "'", "''") + "'" }) -join ", "
    $lines = @(
      "",
      "[mcp_servers.$id]",
      ("command = '{0}'" -f ($srv.command -replace "'", "''")),
      "args = [$argsToml]"
    )
    if ($id -eq "stitch" -and $existingStitchKey) {
      $lines += ""
      $lines += "[mcp_servers.$id.env]"
      $lines += ("STITCH_API_KEY = '{0}'" -f ($existingStitchKey -replace "'", "''"))
    }
    $appendBlocks += ($lines -join "`r`n")
    Write-Host "$codexToml added $id"
  }
  if ($appendBlocks.Count -gt 0) {
    $updated = $tomlText.TrimEnd() + "`r`n" + ($appendBlocks -join "`r`n") + "`r`n"
    [System.IO.File]::WriteAllText($codexToml, $updated, [System.Text.UTF8Encoding]::new($false))
  }
} else {
  Write-Host "missing $codexToml"
}
Write-Host "done"

