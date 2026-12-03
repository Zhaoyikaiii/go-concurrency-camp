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
        $key = Get-Item -LiteralPath 'Registry::HKEY_CLASSES_ROOT\zed\shell\open\command' -ErrorAction SilentlyContinue
        if ($key -and $key.GetValue('') -match '^\s*(?:"([^"]+)"|(\S+))') {
            $app = if ($Matches[1]) { $Matches[1] } else { $Matches[2] }
            if ([IO.Path]::IsPathRooted($app)) {
                $bin = Join-Path ([IO.Path]::GetDirectoryName($app)) 'bin'
                $installed = Join-Path $bin ([IO.Path]::GetFileName($app))
                if (Test-Path -LiteralPath $installed -PathType Leaf) { return $installed }
            }
        }
        throw 'Install the Zed CLI to open an Agent draft.'
    }

    function Open-AgentDraft([string]$Uri) {
        if ($Uri.Length -gt 16000 -or
            $Uri -cnotmatch '\Azed://agent\?prompt=(?:[-A-Za-z0-9._~+]|%[0-9A-Fa-f]{2})+\z') {
            throw 'Invalid Zed Agent draft URI.'
        }
        $launcher = Find-ZedCLI
        & $launcher $Uri
        if ($LASTEXITCODE -ne 0) { throw 'The Zed CLI could not accept the Agent draft request.' }
    }
}

process {
    try {
        if ($Request.StartsWith('CAMP_AGENT ')) {
            Open-AgentDraft $Request.Substring('CAMP_AGENT '.Length)
        } elseif ($Request.Length -le 4MB -and $Request -cmatch '\ACAMP_OPEN (/[^\s?#]+)\z') {
            Start-Process ("zed://ssh/" + $Peer + $Matches[1]) -ErrorAction Stop
        }
    } catch {
        Write-Warning $_.Exception.Message
    }
}
