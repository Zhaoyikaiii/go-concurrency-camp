# Pipe the SSH helper's stdout into this script; -Peer is the Zed SSH host alias.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidatePattern('^[a-zA-Z0-9_.@-]+$')][string]$Peer,
    [Parameter(ValueFromPipeline)][string]$Request
)

begin {
    function Find-ZedCLI {
        $cli = Get-Command zed.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($cli) { return $cli.Source }
        $installed = Join-Path $env:LOCALAPPDATA 'Programs\Zed\bin\Zed.exe'
        if (Test-Path -LiteralPath $installed -PathType Leaf) { return $installed }
        throw 'Install the Zed CLI to open a study workspace.'
    }

    function Read-StudyMaterials($Files) {
        $materials = @{}
        foreach ($file in $Files.PSObject.Properties) {
            $name = $file.Name
            if ($name -notmatch '\A[A-Za-z0-9_-]{1,96}\.(?:md|go|txt|yaml|yml|json)\z' -or
                $name -match '\A(?:CON|PRN|AUX|NUL|COM[0-9]|LPT[0-9])\.' -or $materials.ContainsKey($name)) {
                throw "Invalid study material name: $name"
            }
            if ($file.Value -isnot [string]) { throw "Invalid study material: $name" }
            $material = [Convert]::FromBase64String($file.Value)
            if ($material.Length -gt 512KB) { throw "Study material exceeds 512 KiB: $name" }
            $materials.Add($name, $material)
        }
        if ($materials.Count -ne 3) { throw 'Expected three study materials.' }
        return $materials
    }

    function Open-StudyDraft([string]$Packet) {
        $json = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($Packet))
        $study = ConvertFrom-Json -InputObject $json -ErrorAction Stop
        if ($study.uri -isnot [string] -or $study.uri.Length -gt 16384 -or
            $study.uri -cnotmatch '\Azed://agent\?prompt=(?:[-A-Za-z0-9._~+]|%[0-9A-Fa-f]{2})+\z') {
            throw 'Invalid Zed Agent draft URI.'
        }
        $materials = Read-StudyMaterials $study.files
        $launcher = Find-ZedCLI
        if ($study.folder -isnot [string] -or $study.folder -cnotmatch '\Acamp-study-[A-Za-z0-9_-]{1,96}-[0-9]{1,20}\z') {
            throw 'Invalid study workspace name.'
        }
        $folder = Join-Path ([IO.Path]::GetTempPath()) $study.folder
        # Refuse an existing directory. A prior session may still be using it.
        [void](New-Item -ItemType Directory -Path $folder -ErrorAction Stop)
        foreach ($name in $materials.Keys) {
            [IO.File]::WriteAllBytes((Join-Path $folder $name), $materials[$name])
        }
        & $launcher --classic $folder
        if ($LASTEXITCODE -ne 0) { throw 'Could not open the Zed study workspace.' }
        & $launcher $study.uri
        if ($LASTEXITCODE -ne 0) { throw 'Could not open the Zed Agent draft.' }
    }
}

process {
    try {
        if ($Request.Length -le 4MB -and $Request.StartsWith('CAMP_STUDY ')) {
            Open-StudyDraft $Request.Substring('CAMP_STUDY '.Length)
        } elseif ($Request -cmatch '\ACAMP_OPEN (/[^\s?#]+)\z') {
            Start-Process ("zed://ssh/" + $Peer + $Matches[1]) -ErrorAction Stop
        }
    } catch {
        Write-Warning $_.Exception.Message
    }
}
