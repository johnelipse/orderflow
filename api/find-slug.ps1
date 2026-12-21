$content = Get-Content "docs/swagger.json" -Raw
# Find all lines containing "slug" and print line number + surrounding context
$pattern = [regex]::Escape('"slug"')
$matches = [regex]::Matches($content, '(?m)^.*"slug".*$')
Write-Host "Found $($matches.Count) matches of `"slug`" in swagger.json`n"
for ($i = 0; $i -lt $matches.Count; $i++) {
    $match = $matches[$i]
    $start = $match.Index
    # Find line number
    $lineNum = 1
    for ($j = 0; $j -lt $start; $j++) {
        if ($content[$j] -eq "`n") { $lineNum++ }
    }
    # Print the matching line and next 3 lines
    $lines = $content.Substring($start).Split("`n")
    Write-Host "=== Match $i, starting at line $lineNum ==="
    for ($j = 0; $j -min 4; $j++) {
        if ($j -lt $lines.Length) {
            Write-Host "Line $($lineNum+$j): $($lines[$j])"
        }
    }
    Write-Host "`n"
}
