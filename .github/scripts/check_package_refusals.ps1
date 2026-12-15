# Ask the package renderer to render one published release, then to refuse
# what looks fine and is wrong (DEC-377).
#
#   pwsh -File .github/scripts/check_package_refusals.ps1 -Tag v0.3.0 -Sums <that release's verify-SHA256SUMS.txt>
#
# Each refusal has to be one sentence that names the input, exit code 1, never
# a traceback, and nothing left behind: neither the destination nor the
# working folder a run makes beside it. A check that only looked at the exit
# code would pass a renderer that crashed.
#
# A script rather than lines in the workflow, so the same check runs by hand
# before a submission and in CI alike.
#
# Exit codes:
#   0  the release renders and every refusal is what it should be
#   1  something did not, and the lines above the summary say what
param(
    [Parameter(Mandatory = $true)][string] $Tag,
    [Parameter(Mandatory = $true)][string] $Sums
)

$ErrorActionPreference = 'Continue'
$root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$renderer = Join-Path $root '.github\scripts\build_packages.py'
$base = Join-Path ([IO.Path]::GetTempPath()) ('qadg-package-refusals-' + [guid]::NewGuid().ToString('N').Substring(0, 8))
New-Item -ItemType Directory -Force -Path $base | Out-Null
$out = Join-Path $base 'refused'

$script:failed = 0
function Check($ok, [string]$what) {
    if ($ok) { Write-Host "ok      $what" } else { Write-Host "FAILED  $what"; $script:failed++ }
}
function Render([string[]]$argv) {
    $said = (& python $renderer @argv 2>&1 | ForEach-Object { "$_" } | Out-String).Trim()
    return @{ Code = $LASTEXITCODE; Said = $said }
}
function Working {
    return @(Get-ChildItem -LiteralPath $base -Filter '.packages-*' -Force).Count
}
function Refuses([string]$what, [string[]]$argv, [string]$want) {
    $r = Render $argv
    $left = Working
    $ok = $r.Code -eq 1 -and $r.Said.StartsWith('build_packages: ') -and $r.Said.Contains($want) -and
        -not $r.Said.Contains('Traceback') -and -not (Test-Path -LiteralPath $out) -and $left -eq 0
    if ($ok) { Write-Host "ok      refuses $what" } else {
        Write-Host "FAILED  refuses $what - exit $($r.Code), $left working folder(s) left, said: $($r.Said)"
        $script:failed++
    }
    # A run that rendered when it should have refused leaves the destination
    # full, and every refusal after it would then fail for that reason instead
    # of its own. Cleared, so one failure is reported as one.
    Remove-Item -LiteralPath $out -Recurse -Force -ErrorAction SilentlyContinue
}

try {
    # The release itself renders, all four packages, and nothing is left
    # beside them.
    $good = Join-Path $base 'rendered'
    $r = Render @('--tag', $Tag, '--sums', $Sums, '--out', $good)
    $files = @(Get-ChildItem -LiteralPath $good -Recurse -File -ErrorAction SilentlyContinue)
    Check ($r.Code -eq 0 -and $files.Count -eq 12) "$Tag renders into twelve files ($($r.Code), $($files.Count))"
    Check ((Working) -eq 0) 'and leaves no working folder'

    $occupied = Join-Path $base 'occupied'
    New-Item -ItemType Directory -Force -Path $occupied | Out-Null
    Set-Content -LiteralPath (Join-Path $occupied 'somebody-elses.txt') -Value 'not ours'
    $big = Join-Path $base 'big.txt'
    [IO.File]::WriteAllBytes($big, (New-Object byte[] (1024 * 1024 + 1)))
    $binary = Join-Path $base 'binary.txt'
    [IO.File]::WriteAllBytes($binary, [byte[]](0xFF, 0xFE, 0x00, 0xD8))

    Refuses 'a release candidate' @('--tag', "$Tag-rc.1", '--sums', $Sums, '--out', $out) 'release candidate'
    Refuses 'a version that is not a tag' @('--tag', $Tag.TrimStart('v'), '--sums', $Sums, '--out', $out) 'not a release tag'
    Refuses 'the checksums of another release' @('--tag', 'v9.9.9', '--sums', $Sums, '--out', $out) 'checksum file of another release'
    Refuses 'a checksum file that is not there' @('--tag', $Tag, '--sums', (Join-Path $base 'none.txt'), '--out', $out) 'cannot read the checksum file'
    Refuses 'a file that is not a checksum file' @('--tag', $Tag, '--sums', (Join-Path $root 'README.md'), '--out', $out) "is not '<sha256>  <file>'"
    Refuses 'a checksum file over a megabyte' @('--tag', $Tag, '--sums', $big, '--out', $out) 'is larger than'
    Refuses 'a checksum file that is not UTF-8' @('--tag', $Tag, '--sums', $binary, '--out', $out) 'is not UTF-8 text'
    Refuses 'a destination inside the repository' @('--tag', $Tag, '--sums', $Sums, '--out', (Join-Path $root 'rendered')) 'inside the repository'
    # The destination of this refusal is a folder that exists, so the general
    # "the destination is not there" check would pass whatever happened. What
    # matters is that its file is still the only thing in it.
    $r = Render @('--tag', $Tag, '--sums', $Sums, '--out', $occupied)
    $held = @(Get-ChildItem -LiteralPath $occupied -Force | ForEach-Object { $_.Name }) -join ','
    Check ($r.Code -eq 1 -and $r.Said.Contains('already holds something') -and -not $r.Said.Contains('Traceback') -and
        $held -eq 'somebody-elses.txt' -and (Working) -eq 0) "refuses a destination that holds something, and leaves it as it was ($($r.Code), $held)"
    Check (-not (Test-Path -LiteralPath (Join-Path $root 'rendered'))) 'nothing was written inside the repository'
    Check (@(Get-ChildItem -LiteralPath (Join-Path $root '.github') -Recurse -Force -Directory -Filter '__pycache__').Count -eq 0) 'and no bytecode folder was left in .github'
} finally {
    Remove-Item -LiteralPath $base -Recurse -Force -ErrorAction SilentlyContinue
}

if ($script:failed -ne 0) {
    Write-Host "$($script:failed) check(s) of the package renderer failed"
    exit 1
}
Write-Host 'the package renderer renders the release and refuses what it should'
exit 0
