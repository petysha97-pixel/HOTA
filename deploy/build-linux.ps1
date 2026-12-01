#requires -Version 7.0
param([ValidatePattern('^[A-Za-z0-9._-]+$')][string]$Version='2026.11.19-test')
$ErrorActionPreference='Stop'
$repoRoot=Split-Path -Parent $PSScriptRoot
$packagePath=Join-Path $repoRoot 'dist/nota-linux-amd64'
[System.IO.Directory]::CreateDirectory($packagePath) | Out-Null
$previous=@{}
foreach($name in @('GOOS','GOARCH','CGO_ENABLED')){$previous[$name]=[Environment]::GetEnvironmentVariable($name,'Process')}
Push-Location $repoRoot
try {
 $env:GOOS='linux'
 $env:GOARCH='amd64'
 $env:CGO_ENABLED='0'
 $builtAt=(Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
 & go build -trimpath -buildvcs=false -ldflags "-s -w -X main.buildVersion=$Version -X main.buildTime=$builtAt" -o (Join-Path $packagePath 'nota') ./main
 if($LASTEXITCODE -ne 0){throw 'Linux build failed'}
 $files=@('nota','README_DEPLOY.md','nota.service','nota.env.example','nginx.http.conf','nginx.https.conf','TEXT_LIMITS.md','PROJECT_PARTICIPANTS.md','CHAT_PEER.md','PROJECTS_ALL.md','PROJECT_CHAT_REVIEW.md','PUBLIC_PROJECTS.md','clean.sql','BUILD_INFO.json')
 foreach($name in @('README_DEPLOY.md','nota.service','nota.env.example','nginx.http.conf','nginx.https.conf','TEXT_LIMITS.md','PROJECT_PARTICIPANTS.md','CHAT_PEER.md','PROJECTS_ALL.md','PROJECT_CHAT_REVIEW.md','PUBLIC_PROJECTS.md')){Copy-Item -LiteralPath (Join-Path $repoRoot "deploy/ubuntu24/$name") -Destination (Join-Path $packagePath $name)}
 Copy-Item -LiteralPath (Join-Path $repoRoot 'internal/repositories/schema/clean.sql') -Destination (Join-Path $packagePath 'clean.sql')
 $info=@{version=$Version;builtAt=$builtAt;target='linux/amd64';cgoEnabled=$false;goVersion=(& go version);source='go_demo';privateDataIncluded=$false}
 $info | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $packagePath 'BUILD_INFO.json') -Encoding utf8NoBOM
 $checksums=foreach($name in $files){$hash=(Get-FileHash -LiteralPath (Join-Path $packagePath $name) -Algorithm SHA256).Hash.ToLowerInvariant();"$hash  $name"}
 [System.IO.File]::WriteAllText((Join-Path $packagePath 'SHA256SUMS'),($checksums -join "`n")+"`n",[System.Text.UTF8Encoding]::new($false))
 $archive=Join-Path $repoRoot 'dist/nota-linux-amd64.tar.gz'
 # Архивируем только явный список, чтобы случайный .env или SQLite не попал в релиз.
 $entries=@($files+@('SHA256SUMS') | ForEach-Object {"nota-linux-amd64/$_"})
 & tar -czf $archive -C (Join-Path $repoRoot 'dist') @entries
 if($LASTEXITCODE -ne 0){throw 'Archive creation failed'}
 $archiveHash=(Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
 [System.IO.File]::WriteAllText(($archive+'.sha256'),"$archiveHash  nota-linux-amd64.tar.gz`n",[System.Text.UTF8Encoding]::new($false))
 Write-Output $archive
} finally {
 Pop-Location
 foreach($name in @('GOOS','GOARCH','CGO_ENABLED')){[Environment]::SetEnvironmentVariable($name,$previous[$name],'Process')}
}
