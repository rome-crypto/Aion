$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
function Invoke-Checked([string]$Program, [string[]]$Arguments) {
  & $Program @Arguments
  if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}
if (!(Test-Path '.git') -or (git branch --show-current) -ne 'main') { throw 'Expected main in repository root.' }
$urls = @(git remote get-url --push --all origin)
if ($urls.Count -ne 1 -or $urls[0] -ne 'https://github.com/rome-crypto/Aion.git') { throw 'Unexpected origin.' }
$visibility = gh repo view https://github.com/rome-crypto/Aion --json visibility --jq .visibility
if ($LASTEXITCODE -ne 0 -or $visibility -ne 'PRIVATE') { throw 'Expected private Aion.' }
$changes = git status --porcelain
if ($LASTEXITCODE -ne 0 -or $changes) { throw 'Expected clean working tree.' }
Invoke-Checked 'python' @('scripts/check-foundation.py')
Invoke-Checked 'git' @('push','origin','HEAD:refs/heads/main')
