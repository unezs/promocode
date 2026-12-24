$ErrorActionPreference = 'Stop'

foreach ($service in 'promo-service', 'activation-service') {
    Push-Location (Join-Path $PSScriptRoot "../$service")
    $report = [IO.Path]::GetTempFileName()
    try {
        # Exclude generated protobuf and gRPC files only.
        $packages = go list ./... | Where-Object { $_ -notmatch '/internal/pb/' }
        if ($LASTEXITCODE -ne 0 -or !$packages) { throw "go list failed for $service" }

        go test -count=1 "-coverpkg=$($packages -join ',')" "-coverprofile=$report" @packages |
            ForEach-Object { $_ -replace '\s+coverage:.*$', '' }
        if ($LASTEXITCODE -ne 0) { throw "Tests failed for $service" }

        $summary = go tool cover "-func=$report" | Select-Object -Last 1
        if ($LASTEXITCODE -ne 0) { throw "Coverage failed for $service" }
        Write-Host "$service  $($summary -replace '\s+', ' ')" -ForegroundColor Cyan
    }
    finally {
        Pop-Location
        Remove-Item -LiteralPath $report
    }
}
