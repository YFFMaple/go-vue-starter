#Requires -Version 7.3
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = Split-Path $PSScriptRoot

Push-Location "$root\server"
try {
    $unformatted = gofmt -l .
    if ($unformatted) { throw "以下文件需要 gofmt`n$($unformatted -join "`n")" }
    go vet ./...
    go run ./cmd/openapi -check
    if (!$env:STARTER_TEST_MYSQL) {
        Write-Warning '未设置 STARTER_TEST_MYSQL，跳过真实 MySQL 集成测试。'
    }
    go test -count=1 ./...
    go build ./...

    Set-Location "$root\web"
    npm run format:check
    npm run typecheck
    npm test
    npm run build
} finally {
    Pop-Location
}
