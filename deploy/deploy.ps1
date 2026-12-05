param(
    [string]$Server = '103.93.162.64',
    [string]$User = 'deploy',
    [string]$Key = "$HOME/.ssh/mibers_vps"
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$out = Join-Path $env:TEMP 'fintrack-api-linux'

Push-Location $root
$env:CGO_ENABLED = '0'; $env:GOOS = 'linux'; $env:GOARCH = 'amd64'
go build -ldflags='-s -w' -o $out .
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
Pop-Location

$target = "$User@$Server"
scp -i $Key -q $out "${target}:/tmp/fintrack-api"
scp -i $Key -q (Join-Path $PSScriptRoot 'fintrack-api.service') (Join-Path $PSScriptRoot 'nginx.conf') "${target}:/tmp/"
ssh -i $Key $target @'
set -e
sudo install -o root -g root -m 755 /tmp/fintrack-api /opt/fintrack-api/fintrack-api
sudo install -m 644 /tmp/fintrack-api.service /etc/systemd/system/fintrack-api.service
sudo systemctl daemon-reload
sudo systemctl restart fintrack-api
sleep 3
curl -fsS http://127.0.0.1:8090/ping && echo
rm -f /tmp/fintrack-api /tmp/fintrack-api.service /tmp/nginx.conf
'@
